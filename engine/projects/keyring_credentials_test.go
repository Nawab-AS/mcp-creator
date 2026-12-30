package projects

import (
	"crypto/rand"
	"encoding/base64"
	"strings"
	"testing"
)

func TestLANCredentialManagerEncryptsWithProjectBoundAuthentication(t *testing.T) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatalf("generate test master key: %v", err)
	}
	manager, err := newLANCredentialManager(base64.RawStdEncoding.EncodeToString(key))
	if err != nil {
		t.Fatalf("create credential manager: %v", err)
	}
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
