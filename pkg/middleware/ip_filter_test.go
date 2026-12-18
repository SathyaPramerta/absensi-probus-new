package middleware

import "testing"

func TestIsIPAllowed(t *testing.T) {
	allowed := []string{"192.168.192.*", "127.0.0.1"}

	if !IsIPAllowed("192.168.192.25", allowed) {
		t.Fatal("expected wildcard 192.168.192.* to match 192.168.192.25")
	}
	if !IsIPAllowed("::1", allowed) {
		t.Fatal("expected IPv6 loopback ::1 to match 127.0.0.1")
	}
	if IsIPAllowed("10.0.0.5", allowed) {
		t.Fatal("expected 10.0.0.5 to be denied")
	}
}
