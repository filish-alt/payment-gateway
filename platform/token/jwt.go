package token

import (
	"fmt"
	"strings"

	"github.com/golang-jwt/jwt/v4"
)

func (maker *tokenMaker) VerifyJwtToken(signingMethod jwt.SigningMethod, token string) (bool, *jwt.RegisteredClaims) {
	claims := &jwt.RegisteredClaims{}
	segments := strings.Split(token, ".")

	if len(segments) < 3 {
		return false, claims
	}

	err := signingMethod.Verify(strings.Join(segments[:2], "."), segments[2], maker.publicKey)
	if err != nil {
		return false, claims
	}

	if _, err = jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodRSAPSS); !ok {
			return nil, fmt.Errorf("unexpected signing method %v", t.Header["alg"])
		}
		return maker.publicKey, nil
	}); err != nil {
		return false, claims
	}

	return true, claims
}
