package token

import (
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

func (maker *tokenMaker) VerifyJwtToken(signingMethod jwt.SigningMethod, token string) (bool, *jwt.RegisteredClaims) {
	claims := &jwt.RegisteredClaims{}

	// Validate token format before processing
	if token == "" {
		return false, claims
	}

	segments := strings.Split(token, ".")
	if len(segments) != 3 {
		return false, claims
	}

	// Parse token with strict validation
	parsedToken, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (interface{}, error) {
		// Validate algorithm matches expected
		if t.Method != signingMethod {
			return nil, fmt.Errorf("unexpected signing method %v, expected %v", t.Header["alg"], signingMethod.Alg())
		}

		// Only accept specific algorithms
		switch t.Method.(type) {
		case *jwt.SigningMethodRSAPSS, *jwt.SigningMethodRSA:
			return maker.publicKey, nil
		default:
			return nil, fmt.Errorf("unsupported signing method: %v", t.Header["alg"])
		}
	})

	if err != nil {
		return false, claims
	}

	// Verify token is valid and not expired
	if !parsedToken.Valid {
		return false, claims
	}

	// Additional claims validation
	if claims.ExpiresAt != nil && claims.ExpiresAt.Before(time.Now()) {
		return false, claims
	}

	return true, claims
}
