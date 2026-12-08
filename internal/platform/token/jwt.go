package token

import (
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	issuer = "notes-api"

	// AccessTokenTTL is how long an access token stays valid.
	AccessTokenTTL = 15 * time.Minute
)

type Claims struct {
	Role                 string `json:"role"`
	jwt.RegisteredClaims        // provides sub, iss, iat and exp

	// UserID is the "sub" claim as a number. It is filled in by Validate and
	// is not stored in the token a second time.
	UserID uint `json:"-"`
}

func Generate(
	userID uint,
	role string,
	secret string,
) (string, error) {
	now := time.Now()

	claims := Claims{
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatUint(uint64(userID), 10),
			Issuer:    issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(AccessTokenTTL)),
		},
	}

	jwtToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return jwtToken.SignedString([]byte(secret))
}

func Validate(
	tokenString string,
	secret string,
) (*Claims, error) {
	claims := &Claims{}

	_, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(*jwt.Token) (any, error) {
			return []byte(secret), nil
		},
		// Only accept HS256, whatever the token's own header claims.
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(issuer),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return nil, err
	}

	userID, err := strconv.ParseUint(claims.Subject, 10, 64)
	if err != nil || userID == 0 {
		return nil, fmt.Errorf("invalid subject claim %q", claims.Subject)
	}

	claims.UserID = uint(userID)

	return claims, nil
}
