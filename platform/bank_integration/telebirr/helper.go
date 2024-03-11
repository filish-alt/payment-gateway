package telebirr

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform/utils"
	"strings"
)

const (
	ErrDataToLarge     = "message too long for RSA public key size"
	ErrDataLen         = "data length error"
	ErrDataBroken      = "data broken, first byte is not zero"
	ErrKeyPairDismatch = "data is not encrypted by the private key"
	ErrDecryption      = "decryption error"
	ErrPublicKey       = "get public key error"
)

func (c *TeleBirr) sign(opt telebirr.ToTradeWebData) (string, error) {
	stringA := opt.String()
	var hs string
	h := sha256.New()
	_, err := h.Write([]byte(stringA))
	if err != nil {
		return "", errors.ErrTelebirrInvalidRequest.Wrap(err,
			"failed to write signature")
	}
	hs = fmt.Sprintf("%x", h.Sum(nil))
	hs = strings.ToUpper(hs)
	return hs, nil
}

func (c *TeleBirr) Encrypt(v interface{}, providerConfig *state.TLConfig) (string, error) {
	if providerConfig == nil {
		providerConfig = &c.paymentConfig
	}
	ussdjson, err := json.Marshal(v)
	if err != nil {
		return "", errors.ErrTelebirrInvalidRequest.Wrap(err, "encrypt:")
	}

	maxEncryptBlock := 245
	inputLen := len(ussdjson)
	offset := 0
	i := 0
	out := []byte{}

	rnd := rand.Reader

	for inputLen-offset > 0 {
		var cache, data []byte

		if inputLen-offset > maxEncryptBlock {
			data = ussdjson[offset : offset+maxEncryptBlock]
		} else {
			data = ussdjson[offset:inputLen]
		}
		key, err := utils.PublicKey(providerConfig.TradeWeb.PublicKey)
		if err != nil {
			return "", err
		}
		cache, err = rsa.EncryptPKCS1v15(rnd,
			key, data)
		if err != nil {
			return "", errors.ErrTelebirrInvalidRequest.Wrap(err, "encrypt:")
		}
		out = append(out, cache...)
		i++
		offset = i * maxEncryptBlock
	}

	s := base64.URLEncoding.EncodeToString(out)

	return s, nil
}

func (c *TeleBirr) Decrypt(s []byte,
	providerConfig *state.TLConfig) (*telebirr.CallbackNotificationData, error) {
	if providerConfig == nil {
		providerConfig = &c.paymentConfig
	}
	s = bytes.TrimRight(s, "=")
	byt := make([]byte, len(s))
	_, err := base64.RawStdEncoding.Decode(byt, s)
	if err != nil {
		log.Println("------ ERROR DECODING BASE 64 ------")
		log.Println(err)
		log.Println("---------------------------")
	}

	maxEncryptBlock := 256
	inputLen := len(byt)
	offset := 0
	i := 0
	out := []byte{}

	for inputLen-offset > 0 {
		var cache, data []byte

		if inputLen-offset > maxEncryptBlock {
			data = byt[offset : offset+maxEncryptBlock]
		} else {
			data = byt[offset:inputLen]
		}
		key, err := utils.PublicKey(providerConfig.TradeWeb.PublicKey)
		if err != nil {
			return nil, err
		}
		cache, err = pubKeyDecrypt(key, data)
		if err != nil {
			log.Println("------ ERROR PUB KEY DECRYPT ------")
			log.Println("errr", err)
			log.Println("---------------------------")
			// return "", err
		}
		out = append(out, cache...)
		i++
		offset = i * maxEncryptBlock
	}
	res := &telebirr.CallbackNotificationData{}
	err = json.Unmarshal(out, res)
	if err != nil {
		return nil, errors.ErrTelebirrError.Wrap(err,
			"error unmarshaling notification data")
	}
	return res, nil
}

// pubKeyDecrypt 公钥解密
func pubKeyDecrypt(pub *rsa.PublicKey, data []byte) ([]byte, error) {

	k := (pub.N.BitLen() + 7) / 8
	if k != len(data) {
		return nil, errors.ErrTelebirrError.New(ErrDataLen)
	}
	m := new(big.Int).SetBytes(data)
	if m.Cmp(pub.N) > 0 {
		return nil, errors.ErrTelebirrError.New(ErrDataToLarge)
	}
	m.Exp(m, big.NewInt(int64(pub.E)), pub.N)

	d := leftPad(m.Bytes(), k)

	return LeftUnPad(d)
}
func LeftUnPad(d []byte) ([]byte, error) {
	if d[0] != 0 {
		return nil, errors.ErrTelebirrError.New(ErrDataBroken)
	}
	if d[1] != 0 && d[1] != 1 {
		return nil, errors.ErrTelebirrError.New(ErrKeyPairDismatch)
	}
	var i = 2
	for ; i < len(d); i++ {
		if d[i] == 0 {
			break
		}
	}
	i++
	if i == len(d) {
		return nil, nil
	}
	return d[i:], nil
}

// leftPad copy from crypto/rsa
func leftPad(input []byte, size int) (out []byte) {
	n := len(input)
	if n > size {
		n = size
	}
	out = make([]byte, size)
	copy(out[len(out)-n:], input)
	return
}
