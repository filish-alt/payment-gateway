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
	"github.com/gin-gonic/gin"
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

func GetMerchantIDFromContext(c *gin.Context, timeout time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)
	defer cancel()

	domain, ok := ctx.Value("x-domain").(string)
	if !ok {
		return uuid.Nil.String(), errors.New("x-domain missing or invalid")
	}

	switch constant.Domain(domain) {
	case constant.Merchant, constant.User:
		if tenant, ok := ctx.Value("x-tenant").(string); ok {
			return tenant, nil
		}

		return uuid.Nil.String(), errors.New("x-tenant missing")
	case constant.CheckOut, constant.System:
		return c.Param("merchant_id"), nil
	default:
		return uuid.Nil.String(), errors.New("invalid domain")
	}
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

func GetTimeRangeForPeriod(periodType constant.Frequency, value string) (time.Time, time.Time, error){
	now := time.Now().UTC()

	switch periodType {
    
	case constant.FrequencyMonthly:
		t, err := time.Parse("2006-01", value)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("invalid month format: %w", err)
		}
		start := time.Date(t.Year(),t.Month(),1,0,0,0,0,time.UTC)

		return start, now, nil
	case constant.FrequencyDaily:
		t, err := time.Parse("2006-01-01", value)

		if err!=nil{
			return time.Time{}, time.Time{}, fmt.Errorf("invalid day format: %w", err)
		}
		start := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
		return start, now, nil
	case constant.FrequencyYearly:
		t,err:=time.Parse("2006",value)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("invalid year format: %w", err)
		}
		start := time.Date(t.Year(), time.January, 1, 0, 0, 0, 0, time.UTC)
		return start, now, nil
	
	default:
		return time.Time{}, time.Time{}, errors.New("unsupported period type")

	}
	
}

func ConvertNumericToDecimal(n interface{}) (decimal.Decimal, error) {
	switch v := n.(type) {
	case decimal.Decimal:
		return v, nil
	case pgtype.Numeric:
		var str string
		if err := v.AssignTo(&str); err != nil {
			return decimal.Decimal{}, err
		}
		return decimal.NewFromString(str)
	default:
		return decimal.Decimal{}, fmt.Errorf("unexpected type: %T", v)
	}
}

