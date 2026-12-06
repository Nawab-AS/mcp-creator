package mcpServer

import (
	"net/http/httptest"
	"testing"
)

func TestLANListenerAddress(t *testing.T) {
	tests := []struct {
		name        string
		password    string
		wantAddress string
	}{
		{name: "disabled binds loopback", wantAddress: "127.0.0.1:8080"},
		{name: "password enables LAN", password: "Correct1!", wantAddress: "0.0.0.0:8080"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := LANListenerAddress(8080, test.password); got != test.wantAddress {
				t.Fatalf("LANListenerAddress() = %q, want %q", got, test.wantAddress)
			}
		})
	}
}

func TestAuthorizedLANRequest(t *testing.T) {
	tests := []struct {
		name       string
		password   string
		remoteAddr string
		authority  string
		forwarded  string
		want       bool
	}{
		{name: "loopback IPv4 without password", remoteAddr: "127.0.0.1:1234", want: true},
		{name: "loopback IPv6 without password", remoteAddr: "[::1]:1234", want: true},
		{name: "non-loopback without password", remoteAddr: "192.0.2.10:1234", want: false},
		{name: "matching bearer", password: "Correct1!", remoteAddr: "192.0.2.10:1234", authority: "Bearer Correct1!", want: true},
		{name: "bearer scheme is case insensitive", password: "Correct1!", remoteAddr: "192.0.2.10:1234", authority: "bEaReR Correct1!", want: true},
		{name: "wrong bearer", password: "Correct1!", remoteAddr: "192.0.2.10:1234", authority: "Bearer wrong", want: false},
		{name: "forwarded loopback is not trusted", password: "Correct1!", remoteAddr: "192.0.2.10:1234", forwarded: "127.0.0.1", want: false},
		{name: "malformed peer with valid bearer", password: "Correct1!", remoteAddr: "not-an-address", authority: "Bearer Correct1!", want: true},
		{name: "malformed peer is not loopback", remoteAddr: "not-an-address", want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := &Server{LANPassword: test.password}
			request := httptest.NewRequest("GET", "http://example.test/mcp", nil)
			request.RemoteAddr = test.remoteAddr
			if test.authority != "" {
				request.Header.Set("Authorization", test.authority)
			}
			if test.forwarded != "" {
				request.Header.Set("X-Forwarded-For", test.forwarded)
			}
			if got := server.authorizedLANRequest(request); got != test.want {
				t.Fatalf("authorizedLANRequest() = %v, want %v", got, test.want)
			}
		})
	}
}
