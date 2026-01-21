package service

import (
	"errors"
	"net/url"
	"strings"
	"testing"
)

func TestVerifySignedQuery(t *testing.T) {
	tests := []struct {
		name string
		ak   string
		sk   string
		ts   string
		sign string
	}{
		{
			name: "valid signature",
			ak:   "dSdFhGlBe3R2jGVb",
			sk:   "lmliZQET7kBsU",
			ts:   "1768800591",
			sign: "c19488659a5190a5ae7fb980541e5779e4aed9af7a98be23571f9b015c967037",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			values := make(url.Values)
			values.Add("ak", tt.ak)
			values.Add("ts", tt.ts)
			values.Add("sign", tt.sign)
			if err := VerifySignedQuery(values, func(ak string) (string, error) {
				if strings.EqualFold(tt.ak, ak) {
					return tt.sk, nil
				}
				return "", errors.New("invalid ak")
			}); err != nil {
				t.Error(err)
			}
		})
	}
}
