package utils

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"
)

func GenerateEventHash(ctx context.Context, payload []byte, sk string, t time.Time) (string, error) {
	mac := hmac.New(sha256.New, []byte(sk))

	_, err := mac.Write([]byte(fmt.Sprintf("%d", t.Unix())))
	if err != nil {
		return "", err
	}

	_, err = mac.Write([]byte("."))
	if err != nil {
		return "", err
	}

	_, err = mac.Write(payload)
	if err != nil {
		return "", err
	}

	return hex.EncodeToString(mac.Sum(nil)), nil
}
