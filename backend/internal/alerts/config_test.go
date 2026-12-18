package alerts

import (
	"strings"
	"testing"
)

func TestValidateMQTTBrokerURL(t *testing.T) {
	cases := []struct {
		name    string
		broker  string
		wantErr string // substring; empty means the URL must be accepted
	}{
		{"plain tcp", "tcp://broker.example:1883", ""},
		{"tls", "ssl://broker.example:8883", ""},
		{"mqtt scheme", "mqtt://broker.example:1883", ""},
		{"username and password", "tcp://user:secret@broker.example:1883", "Username and Password fields"},
		{"username only", "tcp://user@broker.example:1883", "Username and Password fields"},
		{"empty password", "tcp://user:@broker.example:1883", "Username and Password fields"},
		{"no host", "tcp://", "broker URL must look like"},
		{"bad scheme", "http://broker.example:1883", "isn't supported"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := Destination{Type: "mqtt", Settings: map[string]string{"broker": c.broker}}
			err := validateDestination(d)
			if c.wantErr == "" {
				if err != nil {
					t.Fatalf("expected %q to be accepted, got: %v", c.broker, err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), c.wantErr) {
				t.Fatalf("expected error containing %q for %q, got: %v", c.wantErr, c.broker, err)
			}
			// The rejection must not echo the credentials back.
			if err != nil && strings.Contains(err.Error(), "secret") {
				t.Fatalf("error message leaks the password: %v", err)
			}
		})
	}
}
