package telebirr

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	mrand "math/rand"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"paymentgateway/platform/utils"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"

	"go.uber.org/zap"
)

var excludeFields = []string{"sign", "sign_type", "header", "refund_info", "openType", "raw_request", "biz_content"}

func (t *TeleBirr) signRequestObject(ctx context.Context,
	privateKey string,
	requestObject interface{}) (string, error) {
	var fields []string

	fieldMap := make(map[string]interface{})

	value := reflect.ValueOf(requestObject)
	for i := 0; i < value.NumField(); i++ {
		field := value.Type().Field(i)
		key := field.Tag.Get("json")
		fieldValue := value.Field(i).Interface()

		if key == "biz_content" {
			biz, ok := fieldValue.(telebirr.BizContent)
			if !ok {
				err := errors.ErrTelebirrError.New("unable to cast biz content")
				t.log.Error(ctx, "unable to cast biz content", zap.Error(err))

				return "", err
			}

			bizValue := reflect.ValueOf(biz)
			for i := 0; i < bizValue.NumField(); i++ {
				field := bizValue.Type().Field(i)
				key := field.Tag.Get("json")
				value := bizValue.Field(i).Interface()

				if contains(excludeFields, key) {
					continue
				}

				fields = append(fields, key)
				fieldMap[key] = value
			}

			continue
		}

		if contains(excludeFields, key) {
			continue
		}

		fields = append(fields, key)
		fieldMap[key] = fieldValue
	}

	sort.Strings(fields)

	signStrList := make([]string, 0, len(fields))
	for _, key := range fields {
		signStrList = append(signStrList, fmt.Sprintf("%s=%v", key, fieldMap[key]))
	}

	signOriginStr := strings.Join(signStrList, "&")

	return t.signString(ctx, signOriginStr, privateKey)
}

func (t *TeleBirr) signString(ctx context.Context, data, key string) (string, error) {
	privateKey, err := utils.PrivateKey(key)
	if err != nil {
		err := errors.ErrTelebirrError.Wrap(err, "unable to process private key")
		t.log.Error(ctx, "unable to process private key", zap.Error(err))

		return "", err
	}

	hash := sha256.New()
	hash.Write([]byte(data))
	hashed := hash.Sum(nil)

	signature, err := rsa.SignPSS(rand.Reader, privateKey, crypto.SHA256, hashed, &rsa.PSSOptions{
		SaltLength: rsa.PSSSaltLengthEqualsHash,
	})
	if err != nil {
		err := errors.ErrTelebirrError.Wrap(err, "sign string error")
		t.log.Error(ctx, "sign string error", zap.Error(err))

		return "", err
	}

	return base64.StdEncoding.EncodeToString(signature), nil
}

func createTimeStamp() string {
	return strconv.FormatInt(time.Now().Unix(), 10)
}

func createNonceStr(length int) string {
	chars := []rune("0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ")

	var str strings.Builder

	mrand.New(mrand.NewSource(time.Now().UnixNano())) //nolint:gosec

	for i := 0; i < length; i++ {
		index := mrand.Intn(len(chars)) //nolint:gosec
		str.WriteRune(chars[index])
	}

	return str.String()
}

func contains(s []string, str string) bool {
	for _, v := range s {
		if v == str {
			return true
		}
	}

	return false
}
