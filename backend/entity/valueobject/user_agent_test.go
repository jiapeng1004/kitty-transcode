package valueobject

import (
	"testing"
)

func TestNewUserAgent(t *testing.T) {
	tests := []struct {
		name        string
		userAgent   string
		expectedStr string
	}{
		{
			name:        "valid user agent string",
			userAgent:   "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/119.0.0.0 Safari/537.36",
			expectedStr: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/119.0.0.0 Safari/537.36",
		},
		{
			name:        "short user agent string",
			userAgent:   "curl/7.68.0",
			expectedStr: "curl/7.68.0",
		},
		{
			name:        "empty user agent string",
			userAgent:   "",
			expectedStr: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userAgent := NewUserAgent(tt.userAgent)
			if userAgent == nil {
				t.Errorf("NewUserAgent(%q) returned nil, want non-nil", tt.userAgent)
				return
			}

			if userAgent.Value() != tt.expectedStr {
				t.Errorf("UserAgent.Value() returned %q, want %q", userAgent.Value(), tt.expectedStr)
			}

			if userAgent.String() != tt.expectedStr {
				t.Errorf("UserAgent.String() returned %q, want %q", userAgent.String(), tt.expectedStr)
			}
		})
	}
}
