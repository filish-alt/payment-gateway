package telebirr

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"io/ioutil"
	"log"
	"math/big"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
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

func (c *TeleBirr) encrypt(v interface{}) (string, error) {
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

		cache, err = rsa.EncryptPKCS1v15(rnd, c.paymentConfig.TradeWeb.PublicKey, data)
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

func (c *TeleBirr) Decrypt(s []byte, v interface{}) error {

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

		cache, err = pubKeyDecrypt(c.paymentConfig.TradeWeb.PublicKey, data)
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

	if v == nil {
		return nil
	}

	log.Println("------ DECRYPTED DATA ------")
	log.Println("resp", string(out))
	log.Println("---------------------------")

	return json.Unmarshal(out, v)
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

func RightUnPad(d []byte) ([]byte, error) {
	var i = len(d) - 1
	for ; i >= 0; i-- {
		if d[i] != 0 {
			break
		}
	}
	i++
	if i == 0 {
		return nil, nil
	}
	return d[:i], nil
}

/*公钥加密或解密Reader*/
func pubKeyIO(pub *rsa.PublicKey, in io.Reader, out io.Writer, isEncrytp bool) error {
	k := (pub.N.BitLen() + 7) / 8
	//	log.Println("pubKeyIO k =", k)
	if isEncrytp {
		k = k - 11
	}
	buf := make([]byte, k)
	var b []byte
	var err error
	size := 0
	for {
		size, err = in.Read(buf)
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
		if size < k {
			b = buf[:size]
		} else {
			b = buf
		}
		if isEncrytp {
			b, err = rsa.EncryptPKCS1v15(rand.Reader, pub, b)
		} else {
			b, err = pubKeyDecrypt(pub, b)
		}
		if err != nil {
			return err
		}
		if _, err = out.Write(b); err != nil {
			return err
		}
	}
}

// pubKeyByte 公钥加密或解密byte
func PubKeyByte(pub *rsa.PublicKey, in []byte, isEncrytp bool) ([]byte, error) {
	k := (pub.N.BitLen() + 7) / 8
	if isEncrytp {
		k = k - 11
	}
	if len(in) <= k {
		if isEncrytp {
			return rsa.EncryptPKCS1v15(rand.Reader, pub, in)
		}
		return pubKeyDecrypt(pub, in)
	}
	iv := make([]byte, 0, k)
	out := bytes.NewBuffer(iv)
	if err := pubKeyIO(pub, bytes.NewReader(in), out, isEncrytp); err != nil {
		return nil, err
	}
	return ioutil.ReadAll(out)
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
