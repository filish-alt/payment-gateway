package telebirr

import (
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"paymentgateway/internal/constant/state"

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

func (c *TeleBirr) Decrypt(s []byte,
	_ *state.TLConfig) (*telebirr.CallbackNotificationData, error) {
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
