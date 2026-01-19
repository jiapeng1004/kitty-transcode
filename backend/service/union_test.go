package service

import (
	"context"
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

func TestNil(t *testing.T) {
	type a interface{}
	type dbProviderTxKey struct {
	}
	ctx := context.Background()
	// 先获取上下文db
	res := ctx.Value(dbProviderTxKey{}).(a)
	println(res)
}
