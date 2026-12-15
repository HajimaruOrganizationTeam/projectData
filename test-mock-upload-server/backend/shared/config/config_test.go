package config

import "testing"

func TestListenAddress(t *testing.T) {
	for _, tt := range []struct {
		name, port, address, want string
	}{
		{"default", "", "", "127.0.0.1:8081"},
		{"custom address", "", "127.0.0.1:9000", "127.0.0.1:9000"},
		{"platform port takes precedence", "39513", "127.0.0.1:9000", ":39513"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("PORT", tt.port)
			t.Setenv("LISTEN_ADDR", tt.address)
			if got := ListenAddress(); got != tt.want {
				t.Fatalf("ListenAddress() = %q, want %q", got, tt.want)
			}
		})
	}
}
