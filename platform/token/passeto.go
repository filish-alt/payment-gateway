package token

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/state"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/aead/chacha20poly1305"
	"github.com/google/uuid"
	"github.com/o1egl/paseto"
	"go.uber.org/zap"
)

type PassetoMaker interface {
	CreatePasetoToken(MerchantID string) (string, error)
	VerifyPasetoToken(token string) (*Payload, error)
}

type pasetoMaker struct {
	Logger       logit.Logger
	paseto       *paseto.V2
	symmetricKey []byte
	Issuer       string
	Footer       string
}
type Payload struct {
	Issuer     string
	Audience   string
	TokenID    string    `json:"id"`
	MerchantID string    `json:"username"`
	IssuedAt   time.Time `json:"issued_at"`
	ExpiredAt  time.Time `json:"expired_at"`
}

func PasetoInit(tokenconfig state.TokenKey, logger logit.Logger) PassetoMaker {
	if len(tokenconfig.SymmetricKey) != chacha20poly1305.KeySize {
		err := errors.ErrInvalidUserInput.New(fmt.Sprintf("invalid key size: must be exactly %d characters", chacha20poly1305.KeySize))
		logger.Error(context.Background(), "Invalid key size", zap.Error(err))
		return nil
	}
	maker := &pasetoMaker{
		Logger:       logger,
		paseto:       paseto.NewV2(),
		symmetricKey: []byte(tokenconfig.SymmetricKey),
		Issuer:       tokenconfig.Issuer,
		Footer:       tokenconfig.Footer,
	}

	return maker
}
func (maker *pasetoMaker) CreatePasetoToken(MerchantID string) (string, error) {
	tokenID, err := uuid.NewRandom()
	if err != nil {
		return "", errors.ErrParsingError.Wrap(err, "error generating random token-id")
	}
	payload := Payload{
		Audience:   "2f-pg-test",
		Issuer:     maker.Issuer,
		TokenID:    tokenID.String(),
		MerchantID: MerchantID,
		IssuedAt:   time.Now(),
	}
	pay, err := maker.paseto.Encrypt(maker.symmetricKey, payload, maker.Footer)
	if err != nil {
		errors.ErrUnableToCreate.Wrap(err, "failed to create token")
	}
	return pay, nil
}
func (maker *pasetoMaker) VerifyPasetoToken(token string) (*Payload, error) {
	payload := &Payload{}

	err := maker.paseto.Decrypt(token, maker.symmetricKey, payload, nil)
	if err != nil {
		return nil, errors.ErrAuthError.Wrap(err, "token is invalid")
	}
	return payload, nil
}
