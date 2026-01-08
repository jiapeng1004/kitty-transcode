package infrastructure

import (
	"net/http"
	"testing"
)

func TestHttpGet(t *testing.T) {
	tests := []struct {
		name              string
		url               string
		expectedException error
	}{
		{
			name:              "valid URL",
			url:               "https://example.com",
			expectedException: nil,
		},
		{
			name:              "baido main",
			url:               "http://www.baidu.com",
			expectedException: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := http.Get(tt.url)
			if err != tt.expectedException {
				t.Errorf("HttpGet(%q) returned error: %v, want %v", tt.url, err, tt.expectedException)
			}
		})
	}
}
