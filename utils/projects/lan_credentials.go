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
	LANKeyringService = "mcp-creator"
	LANKeyringUser    = "master-password"
	LANPasswordMin    = 8
	LANPasswordMax    = 64
)

type LANKeyring interface {
	Get(service, user string) (string, error)
	Set(service, user, password string) error
}

type systemLANKeyring struct{}

func (systemLANKeyring) Get(service, user string) (string, error) {
	return keyring.Get(service, user)
}

func (systemLANKeyring) Set(service, user, password string) error {
	return keyring.Set(service, user, password)
}

type LANCredentialManager struct {
	key               []byte
	unavailableReason string
}

func NewLANCredentialManager(keyringStore LANKeyring) *LANCredentialManager {
	manager := &LANCredentialManager{}
	encodedKey, err := keyringStore.Get(LANKeyringService, LANKeyringUser)
	if errors.Is(err, keyring.ErrNotFound) {
		manager.key = make([]byte, 32)
		if _, err := rand.Read(manager.key); err != nil {
			manager.key = nil
			manager.unavailableReason = fmt.Sprintf("generate master key: %v", err)
			return manager
		}
		if err := keyringStore.Set(LANKeyringService, LANKeyringUser, base64.RawStdEncoding.EncodeToString(manager.key)); err != nil {
			manager.key = nil
			manager.unavailableReason = fmt.Sprintf("store master key: %v", err)
		}
		return manager
	}
	if err != nil {
		manager.unavailableReason = fmt.Sprintf("read master key: %v", err)
		return manager
	}

	manager.key, err = base64.RawStdEncoding.DecodeString(encodedKey)
	if err != nil || len(manager.key) != 32 {
		manager.key = nil
		manager.unavailableReason = "master key is invalid"
	}
	return manager
}

func (m *LANCredentialManager) encrypt(projectID, password string) (string, error) {
	if len(m.key) != 32 {
		return "", errors.New("master key unavailable")
	}
	block, err := aes.NewCipher(m.key)
	if err != nil {
		return "", fmt.Errorf("create AES cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("create GCM cipher: %w", err)
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", fmt.Errorf("generate encryption nonce: %w", err)
	}
	ciphertext := gcm.Seal(nil, nonce, []byte(password), []byte(projectID))
	return strings.Join([]string{
		"v1",
		base64.RawURLEncoding.EncodeToString(nonce),
		base64.RawURLEncoding.EncodeToString(ciphertext),
	}, "."), nil
}

func (m *LANCredentialManager) available() bool {
	return len(m.key) == 32
}

func (m *LANCredentialManager) decrypt(projectID, encrypted string) (string, error) {
	if len(m.key) != 32 {
		return "", errors.New("master key unavailable")
	}
	parts := strings.Split(encrypted, ".")
	if len(parts) != 3 || parts[0] != "v1" {
		return "", errors.New("unsupported encrypted LAN password format")
	}
	nonce, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", errors.New("invalid encrypted LAN password nonce")
	}
	ciphertext, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return "", errors.New("invalid encrypted LAN password data")
	}
	block, err := aes.NewCipher(m.key)
	if err != nil {
		return "", fmt.Errorf("create AES cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("create GCM cipher: %w", err)
	}
	if len(nonce) != gcm.NonceSize() {
		return "", errors.New("invalid encrypted LAN password nonce size")
	}
	plaintext, err := gcm.Open(nil, nonce, ciphertext, []byte(projectID))
	if err != nil {
		return "", errors.New("could not decrypt LAN password")
	}
	return string(plaintext), nil
}

func validateLANPassword(password string) error {
	if len(password) < LANPasswordMin || len(password) > LANPasswordMax {
		return fmt.Errorf("LAN password must be between %d and %d characters", LANPasswordMin, LANPasswordMax)
	}
	hasUpper, hasLower, hasDigit, hasSymbol := false, false, false, false
	for _, character := range password {
		if character < 33 || character > 126 {
			return errors.New("LAN password must use printable non-whitespace ASCII characters")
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
		return errors.New("LAN password must include an uppercase letter, lowercase letter, number, and symbol")
	}
	return nil
}
