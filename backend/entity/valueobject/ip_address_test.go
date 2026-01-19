package valueobject

import (
	"testing"
)

func TestNewIPAddress(t *testing.T) {
	tests := []struct {
		name     string
		ip       string
		expected bool
	}{
		{
			name:     "valid IPv4 address",
			ip:       "192.168.1.1",
			expected: true,
		},
		{
			name:     "valid IPv6 address",
			ip:       "2001:0db8:85a3:0000:0000:8a2e:0370:7334",
			expected: true,
		},
		{
			name:     "invalid IP address",
			ip:       "invalid_ip",
			expected: false,
		},
		{
			name:     "empty string",
			ip:       "",
			expected: false,
		},
		{
			name:     "partial IP address",
			ip:       "192.168.1",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ipAddress, err := NewIPAddress(tt.ip)
			if tt.expected {
				if err != nil {
					t.Errorf("NewIPAddress(%q) returned error: %v, want nil", tt.ip, err)
				}
				if ipAddress == nil {
					t.Errorf("NewIPAddress(%q) returned nil, want non-nil", tt.ip)
				}
				if ipAddress.String() != tt.ip {
					t.Errorf("IPAddress.String() returned %q, want %q", ipAddress.String(), tt.ip)
				}
			} else {
				if err == nil {
					t.Errorf("NewIPAddress(%q) returned nil error, want error", tt.ip)
				}
				if ipAddress != nil {
					t.Errorf("NewIPAddress(%q) returned %v, want nil", tt.ip, ipAddress)
				}
			}
		})
	}
}

func TestIPAddress_String(t *testing.T) {
	ip := "192.168.1.1"
	ipAddress, _ := NewIPAddress(ip)
	if ipAddress.String() != ip {
		t.Errorf("IPAddress.String() returned %q, want %q", ipAddress.String(), ip)
	}
}
