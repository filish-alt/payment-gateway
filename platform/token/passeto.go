package token

import (
	"context"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/state"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/aead/chacha20poly1305"
	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
	"github.com/o1egl/paseto"
	"go.uber.org/zap"
)

type Maker interface {
	CreatePasetoToken(MerchantID, thirdPartyID uuid.UUID,
		expireAt time.Duration) (string, uuid.UUID, error)
	VerifyPasetoToken(token string) (*Payload, error)
	GenerateRandomKey() string
	VerifyJwtToken(signingMethod jwt.SigningMethod, token string) (bool, *jwt.RegisteredClaims)
}
type tokenMaker struct {
	Logger       logit.Logger
	paseto       *paseto.V2
	symmetricKey []byte
	Issuer       string
	Footer       string
	KeyLength    int
	publicKey    *rsa.PublicKey
}
type Payload struct {
	Issuer       string
	Audience     string
	TokenID      uuid.UUID `json:"token_id"`
	MerchantID   uuid.UUID `json:"merchant_id"`
	ThirdPartyID uuid.UUID `json:"third_party_id"`
	IssuedAt     time.Time `json:"issued_at"`
	ExpiresAt    time.Time `json:"expires_at"`
}

func PasetoInit(tokenconfig state.TokenKey,
	logger logit.Logger,
	publicKey *rsa.PublicKey) Maker {
	if len(tokenconfig.SymmetricKey) != chacha20poly1305.KeySize {
		err := errors.ErrInvalidUserInput.New(fmt.Sprintf("invalid key size: must be exactly %d characters",
			chacha20poly1305.KeySize))
		logger.Fatal(context.Background(), "Invalid key size", zap.Error(err))
	}

	maker := &tokenMaker{
		Logger:       logger,
		paseto:       paseto.NewV2(),
		symmetricKey: []byte(tokenconfig.SymmetricKey),
		Issuer:       tokenconfig.Issuer,
		Footer:       tokenconfig.Footer,
		KeyLength:    tokenconfig.KeyLength,
		publicKey:    publicKey,
	}

	return maker
}
func (maker *tokenMaker) CreatePasetoToken(MerchantID, thirdPartyID uuid.UUID,
	expireAt time.Duration) (string, uuid.UUID, error) {
	tokenID, err := uuid.NewRandom()
	if err != nil {
		return "", uuid.Nil, errors.ErrInvalidUserInput.Wrap(err, "error generating random token-id")
	}

	payload := Payload{
		Audience:     "2f-pg-test",
		Issuer:       maker.Issuer,
		TokenID:      tokenID,
		MerchantID:   MerchantID,
		ThirdPartyID: thirdPartyID,
		IssuedAt:     time.Now(),
		ExpiresAt:    time.Now().Add(expireAt),
	}

	pay, err := maker.paseto.Encrypt(maker.symmetricKey, payload, maker.Footer)
	if err != nil {
		return "", uuid.Nil, errors.ErrUnableToCreate.Wrap(err, "failed to create token")
	}

	return pay, payload.TokenID, nil
}
func (maker *tokenMaker) VerifyPasetoToken(token string) (*Payload, error) {
	payload := &Payload{}

	// Validate token is not empty
	if token == "" {
		return nil, errors.ErrAuthError.New("token is required")
	}

	// Decrypt token
	err := maker.paseto.Decrypt(token, maker.symmetricKey, payload, nil)
	if err != nil {
		return nil, errors.ErrAuthError.Wrap(err, "token is invalid")
	}

	// Validate payload structure
	if payload.TokenID == (uuid.UUID{}) {
		return nil, errors.ErrAuthError.New("invalid token: missing token ID")
	}

	if payload.MerchantID == (uuid.UUID{}) {
		return nil, errors.ErrAuthError.New("invalid token: missing merchant ID")
	}

	// Check if token is expired
	if payload.ExpiresAt.IsZero() || payload.ExpiresAt.Before(time.Now()) {
		return nil, errors.ErrAuthError.New("token is expired")
	}

	// Check if token is issued in the future
	if payload.IssuedAt.After(time.Now().Add(5 * time.Minute)) {
		return nil, errors.ErrAuthError.New("token issued in the future")
	}

	// Check if token has valid issuer
	if payload.Issuer != maker.Issuer {
		return nil, errors.ErrAuthError.New("invalid token issuer")
	}

	return payload, nil
}
func (maker *tokenMaker) GenerateRandomKey() string {
	uuidkey := uuid.New().String()
	key := maker.Issuer + "-" + uuidkey + "-" + maker.Footer

	// Calculate the SHA-256 hash of the concatenated string
	hash := sha256.Sum256([]byte(key))

	// Truncate the hash to the desired length
	truncatedHash := hash[:maker.KeyLength]

	return base64.URLEncoding.EncodeToString(truncatedHash)
}
