package auth

import (
	"errors"
	"testing"
)

func TestAuthErrors(t *testing.T) {
	tests := []struct {
		name  string
		err   error
		check func(error) bool
	}{
		{
			name:  "ErrProviderNotFound is error",
			err:   ErrProviderNotFound,
			check: func(e error) bool { return e != nil && errors.Is(e, ErrProviderNotFound) },
		},
		{
			name:  "ErrInvalidToken is error",
			err:   ErrInvalidToken,
			check: func(e error) bool { return e != nil && errors.Is(e, ErrInvalidToken) },
		},
		{
			name:  "ErrTokenExpired is error",
			err:   ErrTokenExpired,
			check: func(e error) bool { return e != nil && errors.Is(e, ErrTokenExpired) },
		},
		{
			name:  "ErrCodeExchange is error",
			err:   ErrCodeExchange,
			check: func(e error) bool { return e != nil && errors.Is(e, ErrCodeExchange) },
		},
		{
			name:  "ErrUnauthorized is error",
			err:   ErrUnauthorized,
			check: func(e error) bool { return e != nil && errors.Is(e, ErrUnauthorized) },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !tt.check(tt.err) {
				t.Errorf("error check failed for %v", tt.err)
			}
		})
	}
}
