package token

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestValidate(t *testing.T) {
	const secret = "test-secret"

	sign := func(change func(jwt.MapClaims)) string {
		claims := jwt.MapClaims{
			"sub": "5", "role": "user", "iss": issuer,
			"exp": time.Now().Add(time.Minute).Unix(),
		}
		change(claims)

		signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
		if err != nil {
			t.Fatal(err)
		}
		return signed
	}

	tests := []struct {
		name    string
		change  func(jwt.MapClaims)
		secret  string
		wantErr bool
	}{
		{name: "valid", change: func(jwt.MapClaims) {}, secret: secret},
		{name: "wrong secret", change: func(jwt.MapClaims) {}, secret: "other", wantErr: true},
		{name: "expired", change: func(c jwt.MapClaims) { c["exp"] = time.Now().Add(-time.Minute).Unix() }, secret: secret, wantErr: true},
		{name: "no expiry", change: func(c jwt.MapClaims) { delete(c, "exp") }, secret: secret, wantErr: true},
		{name: "wrong issuer", change: func(c jwt.MapClaims) { c["iss"] = "someone" }, secret: secret, wantErr: true},
		{name: "subject not a number", change: func(c jwt.MapClaims) { c["sub"] = "abc" }, secret: secret, wantErr: true},
		{name: "subject zero", change: func(c jwt.MapClaims) { c["sub"] = "0" }, secret: secret, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims, err := Validate(sign(tt.change), tt.secret)

			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}

			if !tt.wantErr && claims.UserID != 5 {
				t.Errorf("user id = %d, want 5", claims.UserID)
			}
		})
	}
}
