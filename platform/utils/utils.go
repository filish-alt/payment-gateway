package utils

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/db"
	"strconv"
	"strings"
	"time"
	"unicode"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/utils.git"
	"github.com/dlclark/regexp2"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/golang-jwt/jwt"
	"github.com/google/uuid"
	"github.com/jackc/pgtype"
	"github.com/shopspring/decimal"
)

const (
	SmallLetters   = "abcdefghijklmnopqrstuvwxyz"
	CapitalLetters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	Digits         = "0123456789"
)

func GenerateCustomRandomString(set string, length int) string {
	b := make([]byte, length)
	setLen := len(set)

	if _, err := rand.Read(b); err != nil {
		panic("crypto/rand failed: " + err.Error())
	}

	for i := range b {
		b[i] = set[int(b[i])%setLen]
	}

	return string(b)
}

func PrepareMultipartFormFile(filePath, fieldName string) (*bytes.Buffer, *multipart.Writer, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, nil, err
	}
	defer file.Close()

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	part, err := writer.CreateFormFile(fieldName, file.Name())
	if err != nil {
		return nil, nil, err
	}

	if _, err = io.Copy(part, file); err != nil {
		return nil, nil, err
	}

	return body, writer, nil
}

func CheckForNullUUID(errorMessage string) validation.RuleFunc {
	return func(value interface{}) error {
		id, ok := value.(uuid.UUID)
		if !ok {
			return errors.New("failed to parse value to UUID")
		}

		if id == uuid.Nil {
			return errors.New(errorMessage)
		}

		return nil
	}
}

func CheckForNullUUIDString(errorMessage string) validation.RuleFunc {
	return func(value interface{}) error {
		s, ok := value.(string)
		if !ok {
			return errors.New("failed to parse value to string")
		}

		id, err := uuid.Parse(s)
		if err != nil {
			return errors.New("invalid UUID format")
		}

		if id == uuid.Nil {
			return errors.New(errorMessage)
		}

		return nil
	}
}

func PercentageChange(n, x decimal.Decimal) decimal.Decimal {
	if !x.IsZero() && !n.IsZero() {
		return n.Mul(x).Div(decimal.NewFromInt(100))
	}

	return decimal.Zero
}

func Contains[T comparable](value T, slice []T) bool {
	for _, v := range slice {
		if v == value {
			return true
		}
	}

	return false
}

func GenerateTimestamp(t time.Time) string {
	return t.Format("20060102150405")
}

func GenerateBase64EncodedString(input string) string {
	return base64.StdEncoding.EncodeToString([]byte(input))
}

func GenerateHash(input string, length int) (string, error) {
	hash := sha256.New()
	if _, err := hash.Write([]byte(input)); err != nil {
		return "", err
	}

	hashBytes := hash.Sum(nil)
	hashStr := hex.EncodeToString(hashBytes)

	hasLetter := false
	hasDigit := false

	for _, r := range input {
		if unicode.IsLetter(r) {
			hasLetter = true
		} else if unicode.IsDigit(r) {
			hasDigit = true
		}
	}

	var result string

	switch {
	case hasLetter && !hasDigit:
		result = filterNonAlphabetic(hashStr)
	case !hasLetter && hasDigit:
		result = filterNonNumeric(hashStr)
	default:
		result = hashStr
	}

	if len(result) > length {
		result = result[:length]
	}

	return result, nil
}

func filterNonAlphabetic(s string) string {
	var sb strings.Builder

	for _, r := range s {
		if unicode.IsLetter(r) {
			sb.WriteRune(r)
		}
	}

	return sb.String()
}

func filterNonNumeric(s string) string {
	var sb strings.Builder

	for _, r := range s {
		if unicode.IsDigit(r) {
			sb.WriteRune(r)
		}
	}

	return sb.String()
}

func ParseMixedDuration(input string) (time.Duration, error) {
	parts := strings.Fields(input)

	var days, hours, minutes, seconds int

	for i := 0; i < len(parts); i++ {
		part := parts[i]
		if strings.Contains(part, "day") { //nolint:nestif
			if i == 0 {
				return 0, errors.New("missing number before 'day'")
			}

			val, err := strconv.Atoi(parts[i-1])
			if err != nil {
				return 0, fmt.Errorf("invalid day value: %w", err)
			}

			days = val
		} else if strings.Contains(part, ":") {
			timeParts := strings.Split(part, ":")
			if len(timeParts) < 2 || len(timeParts) > 3 {
				return 0, errors.New("invalid time format")
			}

			h, err := strconv.Atoi(timeParts[0])
			if err != nil {
				return 0, fmt.Errorf("invalid hour: %w", err)
			}

			hours = h

			m, err := strconv.Atoi(timeParts[1])
			if err != nil {
				return 0, fmt.Errorf("invalid minute: %w", err)
			}

			minutes = m

			if len(timeParts) == 3 {
				s, err := strconv.Atoi(timeParts[2])
				if err != nil {
					return 0, fmt.Errorf("invalid second: %w", err)
				}

				seconds = s
			}
		}
	}

	return time.Duration(days*24+hours)*time.Hour +
		time.Duration(minutes)*time.Minute +
		time.Duration(seconds)*time.Second, nil
}

func GenerateConversationID() string {
	timestamp := time.Now().Format(constant.ENATBANKCONVERSATIONIDFORMAT)
	return fmt.Sprintf("RIDE%s%s", timestamp, utils.GenerateRandomDigits(2))
}

func PaymentStatusOrNull(status string) db.NullPaymentStatus {
	if status == "" {
		return db.NullPaymentStatus{Valid: false}
	}

	return db.NullPaymentStatus{
		PaymentStatus: db.PaymentStatus(status),
		Valid:         true,
	}
}

func CalculateDuration(frequency constant.Frequency, interval int64) time.Duration {
	switch frequency {
	case constant.FrequencyDaily:
		return time.Duration(interval) * 24 * time.Hour
	case constant.FrequencyWeekly:
		return time.Duration(interval) * 7 * 24 * time.Hour
	case constant.FrequencyMonthly:
		return time.Duration(interval) * 30 * 24 * time.Hour
	case constant.FrequencyYearly:
		return time.Duration(interval) * 365 * 24 * time.Hour
	default:
		return 0
	}
}

func GetAuthParameters(ctx context.Context) opa.Request {
	req := opa.Request{}

	if user, ok := ctx.Value("x-user-id").(string); ok {
		req.Subject = user
	}

	if tenant, ok := ctx.Value("x-tenant").(string); ok {
		req.Tenant = tenant
	}

	if action, ok := ctx.Value("x-action").(string); ok {
		req.Action = action
	}

	if resource, ok := ctx.Value("x-resource").(string); ok {
		req.Resource = resource
	}

	if fields, ok := ctx.Value("fields").([]string); ok {
		req.Fields = fields
	}

	if len(req.Fields) == 0 {
		req.Fields = []string{"*"}
	}

	return req
}

func GetClientInfo(c *gin.Context) dto.ClientInfo {
	return dto.ClientInfo{
		DeviceFingerprint: c.GetHeader("X-Device-Fingerprint"),
	}
}

func GetUserFromContext(ctx context.Context) (*dto.Users, bool) {
	user, ok := ctx.Value(constant.ContextKey("x-user")).(*dto.Users)
	return user, ok
}

func GenerateTime() string {
	return time.Now().Format("20060102150405")
}

func PublicKey(publicKeyPath string) (*rsa.PublicKey, error) {
	cert, err := os.ReadFile(publicKeyPath)
	if err != nil {
		return nil, err
	}

	return jwt.ParseRSAPublicKeyFromPEM(cert)
}

func PrivateKey(privateKeyPath string) (*rsa.PrivateKey, error) {
	keyFile, err := os.ReadFile(privateKeyPath)
	if err != nil {
		return nil, err
	}

	return jwt.ParseRSAPrivateKeyFromPEM(keyFile)
}

func MapJSONOrNull(t []byte) pgtype.JSON {
	if len(t) == 0 || bytes.Equal(t, []byte("null")) {
		return pgtype.JSON{Status: pgtype.Null}
	}

	return pgtype.JSON{Bytes: t, Status: pgtype.Present}
}

func EATTime() (string, error) {
	loc, err := time.LoadLocation("Africa/Nairobi")
	if err != nil {
		return "", err
	}

	return time.Now().In(loc).Format("2006-01-02 15:04:05"), nil
}
func GenerateHMAC(data, secret string) string {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(data))

	return base64.URLEncoding.EncodeToString(h.Sum(nil))
}

func VerifyHMAC(data, receivedMAC, secret string) bool {
	expectedMAC := GenerateHMAC(data, secret)
	return hmac.Equal([]byte(expectedMAC), []byte(receivedMAC))
}

var ErrWeakPin = fmt.Errorf("PIN is too weak. Avoid sequential numbers, repeated digits, birth years, or dates")

// ValidateStrongPin returns a custom ozzo-validation rule for a strong PIN
func ValidateStrongPin() validation.Rule {
	return validation.By(func(value interface{}) error {
		pin, ok := value.(string)
		if !ok {
			return validation.ErrDateInvalid
		}

		re := regexp2.MustCompile(
			`^(?!(\d)\1{3})`+ // no repeated digits
				`(?!0123|1234|2345|3456|4567|5678|6789|7890|9876|8765|7654|6543|5432|4321|3210|0987|`+
				`9876|8765|7654|6543|5432|4321|3210|2109|1098|0987)`+ // no common sequences
				`(?!0000|1111|2222|3333|4444|5555|6666|7777|8888|9999)`+ // no repeated patterns
				`(?!19\d\d|20\d\d)`+ // no birth years
				`(?!0[1-9]\d[1-9]|1[0-2]\d[1-9])\d{4}$`, // no month-day like 0315
			regexp2.None,
		)

		matched, err := re.MatchString(pin)
		if err != nil {
			return fmt.Errorf("failed to validate PIN: %w", err)
		}

		if !matched {
			return ErrWeakPin
		}

		return nil
	})
}
