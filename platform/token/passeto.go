package token

import (
	"crypto"
	"errors"
	"fmt"
	"time"

	"github.com/aead/chacha20poly1305"
	"github.com/google/uuid"
	"github.com/o1egl/paseto"
)

var (
	ErrInvalidToken = errors.New("token is invalid")
	ErrExpiredToken = errors.New("token has expired")
)

type PassetoMaker interface {
	CreatepassetoToken(MerchantID string) (string, error)
	VerifyPassetoToken(token string) (*Payload, error)
	CreateSignToken(payload interface{}) (string, error)
	VerifyToken(token string, publicKey crypto.PublicKey, payload interface{}) error
}

type pasetoMaker struct {
	paseto       *paseto.V2
	symmetricKey []byte
	Issuer       string
	Footer       string
	PrivateKey   crypto.PrivateKey
}
type Payload struct {
	Issuer     string
	Audience   string
	TokenID    string    `json:"id"`
	MerchantID string    `json:"username"`
	IssuedAt   time.Time `json:"issued_at"`
	ExpiredAt  time.Time `json:"expired_at"`
}

func NewPasetoMaker(symmetricKey string) (PassetoMaker, error) {
	if len(symmetricKey) != chacha20poly1305.KeySize {
		return nil, fmt.Errorf("invalid key size: must be exactly %d characters", chacha20poly1305.KeySize)
	}

	maker := &pasetoMaker{
		paseto:       paseto.NewV2(),
		symmetricKey: []byte(symmetricKey),
	}

	return maker, nil
}
func (maker *pasetoMaker) CreatepassetoToken(MerchantID string) (string, error) {
	tokenID, err := uuid.NewRandom()
	if err != nil {
		return "", err
	}
	payload := Payload{
		Audience:   "2f-pg-test",
		Issuer:     maker.Issuer,
		TokenID:    tokenID.String(),
		MerchantID: MerchantID,
		IssuedAt:   time.Now(),
	}
	return maker.paseto.Encrypt(maker.symmetricKey, payload, maker.Footer)
}
func (maker *pasetoMaker) VerifyPassetoToken(token string) (*Payload, error) {
	payload := &Payload{}

	err := maker.paseto.Decrypt(token, maker.symmetricKey, payload, nil)
	if err != nil {
		return nil, ErrInvalidToken
	}
	return payload, nil
}
func (maker *pasetoMaker) CreateSignToken(payload interface{}) (string, error) {
	return maker.paseto.Sign(maker.PrivateKey, payload, maker.Footer)
}

// or create a new keypair
// publicKey, privateKey, err := ed25519.GenerateKey(nil)
// just example to verify but not needed for our implemantation
func (maker *pasetoMaker) VerifyToken(token string, publicKey crypto.PublicKey, payload interface{}) error {
	return maker.paseto.Verify(token, publicKey, payload, maker.Footer)
}
