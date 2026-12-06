package projects

import (
	"errors"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"
)

type memoryLANKeyring struct {
	value string
	err   error
}

func (k *memoryLANKeyring) Get(_, _ string) (string, error) {
	if k.err != nil {
		return "", k.err
	}
	if k.value == "" {
		return "", keyring.ErrNotFound
	}
	return k.value, nil
}

func (k *memoryLANKeyring) Set(_, _, value string) error {
	if k.err != nil {
		return k.err
	}
	k.value = value
	return nil
}

func TestLANCredentialManagerCreatesAndReusesMasterKey(t *testing.T) {
	store := &memoryLANKeyring{}
	first := NewLANCredentialManager(store)
	if len(first.key) != 32 {
		t.Fatalf("generated key length = %d, want 32", len(first.key))
	}
	if store.value == "" {
		t.Fatal("expected generated key to be stored")
	}

	second := NewLANCredentialManager(store)
	if string(second.key) != string(first.key) {
		t.Fatal("reloaded key does not match generated key")
	}
}

func TestLANCredentialManagerEncryptsWithProjectBoundAuthentication(t *testing.T) {
	manager := NewLANCredentialManager(&memoryLANKeyring{})
	password := "Correct1!"
	encrypted, err := manager.encrypt("project-a", password)
	if err != nil {
		t.Fatalf("encrypt password: %v", err)
	}
	decrypted, err := manager.decrypt("project-a", encrypted)
	if err != nil {
		t.Fatalf("decrypt password: %v", err)
	}
	if decrypted != password {
		t.Fatalf("decrypted password = %q, want original", decrypted)
	}
	if _, err := manager.decrypt("project-b", encrypted); err == nil {
		t.Fatal("decrypt with a different project ID unexpectedly succeeded")
	}

	parts := strings.Split(encrypted, ".")
	if parts[2][0] == 'A' {
		parts[2] = "B" + parts[2][1:]
	} else {
		parts[2] = "A" + parts[2][1:]
	}
	if _, err := manager.decrypt("project-a", strings.Join(parts, ".")); err == nil {
		t.Fatal("decrypt of tampered ciphertext unexpectedly succeeded")
	}
}

func TestLANCredentialManagerFailsClosedWhenKeyringUnavailable(t *testing.T) {
	store := &memoryLANKeyring{err: errors.New("keyring locked")}
	manager := NewLANCredentialManager(store)
	if len(manager.key) != 0 {
		t.Fatal("expected no usable key when keyring fails")
	}
	if manager.unavailableReason == "" {
		t.Fatal("expected keyring failure reason")
	}
	if _, err := manager.encrypt("project-a", "Correct1!"); err == nil {
		t.Fatal("encryption unexpectedly succeeded without a key")
	}
}

func TestValidateLANPassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{name: "valid", password: "Correct1!"},
		{name: "too short", password: "Ab1!xyz", wantErr: true},
		{name: "too long", password: strings.Repeat("a", 65) + "A1!", wantErr: true},
		{name: "no uppercase", password: "correct1!", wantErr: true},
		{name: "no lowercase", password: "CORRECT1!", wantErr: true},
		{name: "no digit", password: "Correct!!", wantErr: true},
		{name: "no symbol", password: "Correct12", wantErr: true},
		{name: "whitespace", password: "Correct 1!", wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validateLANPassword(test.password)
			if (err != nil) != test.wantErr {
				t.Fatalf("validateLANPassword() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}
