package projects

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"github.com/zalando/go-keyring"
)

const (
	KeyringService = "mcp-creator"
	KeyringUser    = "master-password"
	LANPasswordMin = 8
	LANPasswordMax = 64
	SEPERATOR      = "."
)

type CredentialManager struct {
	cipher cipher.AEAD
}

func NewLANCredentialManager() (*CredentialManager, error) {
	encodedKey, err := keyring.Get(KeyringService, KeyringUser)

	if errors.Is(err, keyring.ErrNotFound) { // key not found -> generate secure random key
		key := make([]byte, 32)
		if _, err := rand.Read(key); err != nil {
			return nil, fmt.Errorf("generate master key: %w", err)
		}

		// store key in OS keyring
		encodedKey = base64.RawStdEncoding.EncodeToString(key) // same var as reading from keyring
		if err := keyring.Set(KeyringService, KeyringUser, encodedKey); err != nil {
			return nil, fmt.Errorf("store master key: %w", err)
		}

	} else if err != nil { // anything other than "not found"
		return nil, fmt.Errorf("read master key: %w", err)
	}

	return newLANCredentialManager(encodedKey)
}

// newLANCredentialManager builds a manager from a base64-encoded master key,
// separating cipher construction from OS keyring access.
func newLANCredentialManager(encodedKey string) (*CredentialManager, error) {
	key, err := base64.RawStdEncoding.DecodeString(encodedKey)
	if err != nil || len(key) != 32 {
		return nil, fmt.Errorf("decode master key: %w", err)
	}

	// generate cipher block
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("create AES cipher: %w", err)
	}

	// generate GCM cipher
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create GCM cipher: %w", err)
	}

	return &CredentialManager{cipher: gcm}, nil
}

func (c *CredentialManager) encrypt(objectID, password string) (string, error) {
	// generate secure nonce
	nonce := make([]byte, c.cipher.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", fmt.Errorf("generate encryption nonce: %w", err)
	}

	ciphertext := c.cipher.Seal(nil, nonce, []byte(password), []byte(objectID))
	return strings.Join([]string{ // crude JWT-like implementation
		"v1",
		base64.RawURLEncoding.EncodeToString(nonce),
		base64.RawURLEncoding.EncodeToString(ciphertext),
	}, SEPERATOR), nil
}

func (c *CredentialManager) decrypt(objectID, encrypted string) (string, error) {
	// parse encrypted data
	parts := strings.Split(encrypted, SEPERATOR)
	if len(parts) != 3 || parts[0] != "v1" {
		return "", errors.New("unsupported encrypted format")
	}

	nonce, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", fmt.Errorf("invalid nonce: %w", err)
	}

	ciphertext, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return "", fmt.Errorf("invalid encrypted data: %w", err)
	}

	// validate nonce size
	if len(nonce) != c.cipher.NonceSize() {
		return "", errors.New("invalid encrypted LAN password nonce size")
	}
	plaintext, err := c.cipher.Open(nil, nonce, ciphertext, []byte(objectID)) // decrypt
	if err != nil {
		return "", fmt.Errorf("could not decrypt: %w", err)
	}
	return string(plaintext), nil
}

func validateLANPassword(password string) error {
	if len(password) < LANPasswordMin || len(password) > LANPasswordMax {
		return fmt.Errorf("LAN password must be between %d and %d characters", LANPasswordMin, LANPasswordMax)
	}
	hasUpper, hasLower, hasDigit, hasSymbol := false, false, false, false
	for _, character := range password {
		if character < 33 || character > 126 { // ascii
			return fmt.Errorf("LAN password must use printable non-whitespace ASCII characters")
		}
		switch {
		case character >= 'A' && character <= 'Z':
			hasUpper = true
		case character >= 'a' && character <= 'z':
			hasLower = true
		case character >= '0' && character <= '9':
			hasDigit = true
		default:
			hasSymbol = true
		}
	}
	if !hasUpper || !hasLower || !hasDigit || !hasSymbol {
		return fmt.Errorf("LAN password must include an uppercase letter, lowercase letter, number, and symbol")
	}
	return nil
}
