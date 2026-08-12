package auth

import (
	"errors"
	"testing"
)

func TestExtractBearerToken(t *testing.T) {
	tests := []struct {
		name      string
		value     string
		wantToken string
		wantErr   error
	}{
		{
			name:      "standard bearer scheme",
			value:     "Bearer token",
			wantToken: "token",
		},
		{
			name:      "lowercase bearer scheme",
			value:     "bearer token",
			wantToken: "token",
		},
		{
			name:      "uppercase bearer scheme",
			value:     "BEARER token",
			wantToken: "token",
		},
		{
			name:      "multiple whitespace separators",
			value:     "Bearer\t  token",
			wantToken: "token",
		},
		{
			name:    "empty value",
			wantErr: ErrAuthorizationHeaderRequired,
		},
		{
			name:    "scheme without token",
			value:   "Bearer",
			wantErr: ErrInvalidAuthorizationHeader,
		},
		{
			name:    "scheme with whitespace only",
			value:   "Bearer ",
			wantErr: ErrInvalidAuthorizationHeader,
		},
		{
			name:    "wrong scheme",
			value:   "Basic abc",
			wantErr: ErrInvalidAuthorizationHeader,
		},
		{
			name:    "legacy jwt scheme",
			value:   "jwt abc",
			wantErr: ErrInvalidAuthorizationHeader,
		},
		{
			name:    "single arbitrary value",
			value:   "random",
			wantErr: ErrInvalidAuthorizationHeader,
		},
		{
			name:    "extra token field",
			value:   "Bearer token extra",
			wantErr: ErrInvalidAuthorizationHeader,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := ExtractBearerToken(tt.value)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}

			if token != tt.wantToken {
				t.Fatalf("expected token %q, got %q", tt.wantToken, token)
			}
		})
	}
}
