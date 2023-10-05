package token

import (
	"context"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/state"
	"strings"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/aead/chacha20poly1305"
	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
	"github.com/o1egl/paseto"
	"go.uber.org/zap"
)

type PassetoMaker interface {
	CreatePasetoToken(MerchantID uuid.UUID) (string, uuid.UUID, error)
	VerifyPasetoToken(token string) (*Payload, error)
	GenerateRandomKey() string
	VerifyJwtToken(signingMethod jwt.SigningMethod, token string) (bool, *jwt.RegisteredClaims)
}
type pasetoMaker struct {
	Logger       logit.Logger
	paseto       *paseto.V2
	symmetricKey []byte
	Issuer       string
	Footer       string
	KeyLength    int
	publicKey    *rsa.PublicKey
}
type Payload struct {
	Issuer     string
	Audience   string
	TokenID    uuid.UUID `json:"token_id"`
	MerchantID uuid.UUID `json:"merchant_id"`
	IssuedAt   time.Time `json:"issued_at"`
}

func PasetoInit(tokenconfig state.TokenKey,
	logger logit.Logger,
	publicKey *rsa.PublicKey) PassetoMaker {
	if len(tokenconfig.SymmetricKey) != chacha20poly1305.KeySize {
		err := errors.ErrInvalidUserInput.New(fmt.Sprintf("invalid key size: must be exactly %d characters",
			chacha20poly1305.KeySize))
		logger.Fatal(context.Background(), "Invalid key size", zap.Error(err))
	}
	maker := &pasetoMaker{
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
func (maker *pasetoMaker) CreatePasetoToken(MerchantID uuid.UUID) (string, uuid.UUID, error) {
	tokenID, err := uuid.NewRandom()
	if err != nil {
		return "", uuid.Nil, errors.ErrInvalidUserInput.Wrap(err, "error generating random token-id")
	}
	payload := Payload{
		Audience:   "2f-pg-test",
		Issuer:     maker.Issuer,
		TokenID:    tokenID,
		MerchantID: MerchantID,
		IssuedAt:   time.Now(),
	}
	pay, err := maker.paseto.Encrypt(maker.symmetricKey, payload, maker.Footer)
	if err != nil {
		return "", uuid.Nil, errors.ErrUnableToCreate.Wrap(err, "failed to create token")

	}
	return pay, payload.TokenID, nil
}
func (maker *pasetoMaker) VerifyPasetoToken(token string) (*Payload, error) {
	payload := &Payload{}

	err := maker.paseto.Decrypt(token, maker.symmetricKey, payload, nil)
	if err != nil {
		return nil, errors.ErrAuthError.Wrap(err, "token is invalid")
	}
	return payload, nil
}
func (maker *pasetoMaker) GenerateRandomKey() string {
	uuidkey := uuid.New().String()
	key := maker.Issuer + "-" + uuidkey + "-" + maker.Footer

	// Calculate the SHA-256 hash of the concatenated string
	hash := sha256.Sum256([]byte(key))

	// Truncate the hash to the desired length
	truncatedHash := hash[:maker.KeyLength]

	return base64.URLEncoding.EncodeToString(truncatedHash)
}
func (maker *pasetoMaker) VerifyJwtToken(signingMethod jwt.SigningMethod, token string) (bool, *jwt.RegisteredClaims) {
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
