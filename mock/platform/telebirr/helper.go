package telebirr

import (
	"crypto/sha256"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"strings"

	"github.com/google/uuid"
)

const (
	ErrDataToLarge     = "message too long for RSA public key size"
	ErrDataLen         = "data length error"
	ErrDataBroken      = "data broken, first byte is not zero"
	ErrKeyPairDismatch = "data is not encrypted by the private key"
	ErrDecryption      = "decryption error"
	ErrPublicKey       = "get public key error"
)

func (c *TeleBirr) sign(opt interface{}) (string, error) {
	stringA := ""

	switch v := opt.(type) {
	case telebirr.ToTradeMobileData:
		stringA = v.String()

	case telebirr.ToTradeWebData:
		stringA = v.String()
	default:
		return "", errors.ErrTelebirrInvalidRequest.New("Invalid data to be signed")
	}
	var hs string

	h := sha256.New()
	_, err := h.Write([]byte(stringA))
	if err != nil {
		return "", errors.ErrTelebirrInvalidRequest.Wrap(err, "failed to write signature")
	}
	hs = strings.ToUpper(hs)
	return hs, nil
}

func (c *TeleBirr) Decrypt(s []byte) (*telebirr.CallbackNotificationData, error) {
	if s == nil {
		return nil, errors.ErrTelebirrInvalidRequest.New("missing signature")
	}

	return &telebirr.CallbackNotificationData{
		MSISDN:        "0955555555",
		OutTradeNo:    "",
		TotalAmount:   "100",
		TradeDate:     0,
		TradeStatus:   2,
		TransactionNo: uuid.NewString(),
	}, nil
}
