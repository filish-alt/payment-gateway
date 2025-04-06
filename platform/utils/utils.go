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
	goerrors "errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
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
	Digits         = "0987654321"
)

func GenerateCustomRandomString(set string, length int) string {
	randString := make([]byte, length)
	_, _ = io.ReadAtLeast(rand.Reader, randString, length) //nolint:errcheck // since length = len(randString)

	for i := 0; i < len(randString); i++ {
		randString[i] = set[int(randString[i])%len(set)]
	}

	return string(randString)
}

// PrepareMultipartFormFile creates a multipart/form-data body.
//
// NOTE: be sure to close the writer before sending the request
func PrepareMultipartFormFile(filePath, fieldName string) (*bytes.Buffer, *multipart.Writer, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, nil, err
	}

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	part, err := writer.CreateFormFile(fieldName, file.Name())
	if err != nil {
		return nil, nil, err
	}

	_, err = io.Copy(part, file)
	if err != nil {
		return nil, nil, err
	}

	err = file.Close()
	if err != nil {
		return nil, nil, err
	}

	return body, writer, nil
}

func CheckForNullUUID(errorMessage string) validation.RuleFunc {
	return func(value interface{}) error {
		s, ok := value.(uuid.UUID)
		if !ok {
			return goerrors.New("faild to parse value to uuid")
		}
		nuuid := uuid.NullUUID{}
		if s == nuuid.UUID {
			return goerrors.New(errorMessage)
		}
		return nil
	}
}

func CheckForNullUUIDString(errorMessage string) validation.RuleFunc {
	return func(value interface{}) error {
		s, ok := value.(string)
		if !ok {
			return goerrors.New("faild to parse value to uuid string")
		}
		id, err := uuid.Parse(s)
		if err != nil {
			return goerrors.New("faild to parse value to uuid string")
		}
		nuuid := uuid.NullUUID{}
		if id == nuuid.UUID {
			return goerrors.New(errorMessage)
		}
		return nil
	}
}

// Calculate n percentage of x
func PercentageChange(n, x decimal.Decimal) (percentage decimal.Decimal) {
	if !x.IsZero() && !n.IsZero() {
		percentage = (n.Mul(x)).Div(decimal.NewFromInt(100))
		return percentage
	}
	return decimal.Zero
}

func Contains[T comparable](value T, array []T) bool {
	for _, v := range array {
		if v == value {
			return true
		}
	}

	return false
}

func GenerateTimestamp(currentTime time.Time) string {
	year := currentTime.Year()
	month := currentTime.Month()
	day := currentTime.Day()
	hour := currentTime.Hour()
	minute := currentTime.Minute()
	second := currentTime.Second()

	return fmt.Sprintf("%04d%02d%02d%02d%02d%02d", year, month, day, hour, minute, second)
}

func GenerateBase64EncodedString(input string) string {
	encoded := base64.StdEncoding.EncodeToString([]byte(input))
	return encoded
}

func GenerateHash(input string, length int) (string, error) {

	// Create a new SHA-256 hash instance
	hash := sha256.New()

	// Write the input string to the hash instance
	_, err := hash.Write([]byte(input))
	if err != nil {
		return "", err
	}

	// Get the raw SHA-256 hash as a byte slice
	hashBytes := hash.Sum(nil)

	// Convert the byte slice to a hexadecimal string
	hashString := hex.EncodeToString(hashBytes)

	// Determine if the input contains alphabets, numbers, or both
	hasAlphabets := false
	hasNumbers := false
	for _, char := range input {
		if unicode.IsLetter(char) {
			hasAlphabets = true
		} else if unicode.IsDigit(char) {
			hasNumbers = true
		}
	}

	// Filter out non-alphabetic characters if input has only alphabets
	// Filter out non-numeric characters if input has only numbers
	if hasAlphabets && !hasNumbers {
		hashString = filterNonAlphabetic(hashString)
	} else if !hasAlphabets && hasNumbers {
		hashString = filterNonNumeric(hashString)
	}

	// Take the first 'length' characters from the hash string
	if len(hashString) > length {
		hashString = hashString[:length]
	}

	return hashString, nil
}

func filterNonAlphabetic(s string) string {
	result := ""
	for _, char := range s {
		if unicode.IsLetter(char) {
			result += string(char)
		}
	}
	return result
}

func filterNonNumeric(s string) string {
	result := ""
	for _, char := range s {
		if unicode.IsDigit(char) {
			result += string(char)
		}
	}
	return result
}

func ParseMixedDuration(input string) (time.Duration, error) {
	parts := strings.Fields(input)
	var days, hours, minutes, seconds int

	for i := 0; i < len(parts); i++ {
		part := parts[i]
		if strings.Contains(part, "day") {
			value, err := strconv.Atoi(parts[i-1])
			if err != nil {
				return 0, err
			}
			days = value
		} else if strings.Contains(part, ":") {
			timeParts := strings.Split(part, ":")
			var timeValues []int
			for _, tp := range timeParts {
				value, err := strconv.Atoi(tp)
				if err != nil {
					return 0, err
				}
				timeValues = append(timeValues, value)
			}

			switch len(timeValues) {
			case 2: // Hours and Minutes
				hours = timeValues[0]
				minutes = timeValues[1]
			case 3: // Hours, Minutes, and Seconds
				hours = timeValues[0]
				minutes = timeValues[1]
				seconds = timeValues[2]
			}
		}
	}

	duration := time.Duration(days*24+hours)*time.Hour + time.Duration(minutes)*time.Minute +
		time.Duration(seconds)*time.Second
	return duration, nil

}

func GenerateConversationID() string {
	timestamp := time.Now().Format(constant.ENATBANKCONVERSATIONIDFORMAT)
	conversationID := fmt.Sprintf("%v%v%v", "RIDE", timestamp, utils.GenerateRandomDigits(2))

	return conversationID
}

// PaymentStatusOrNull returns properly configured sql.NullInt64
func PaymentStatusOrNull(status string) db.NullPaymentStatus {
	ps := db.NullPaymentStatus{
		PaymentStatus: db.PaymentStatus(status),
		Valid:         false,
	}

	if status != "" {
		ps.Valid = true
	}

	return ps
}
func CalculateDurationInHour(frequency constant.Frequency, frequencyinterval int64) time.Duration {
	switch frequency {
	case constant.FrequencyDaily:
		return 1 * time.Duration(frequencyinterval) * 24 * time.Hour
	case constant.FrequencyWeekly:
		return 7 * time.Duration(frequencyinterval) * 24 * time.Hour
	case constant.FrequencyMonthly:
		return 30 * time.Duration(frequencyinterval) * 24 * time.Hour
	case constant.FrequencyYearly:
		return 365 * time.Duration(frequencyinterval) * 24 * time.Hour
	default:
		return 0 * time.Duration(frequencyinterval) * time.Hour
	}

}

func GetAuthParameters(c context.Context) opa.Request {

	var req opa.Request

	if user, ok := c.Value("x-user-id").(string); ok {
		req.Subject = user
	}

	if tenant, ok := c.Value("x-tenant").(string); ok {
		req.Tenant = tenant
	}

	if action, ok := c.Value("x-action").(string); ok {
		req.Action = action
	}

	if resource, ok := c.Value("x-resource").(string); ok {
		req.Resource = resource
	}

	if fields, ok := c.Value("fields").([]string); ok {
		req.Fields = fields
	}

	if len(req.Fields) == 0 {
		req.Fields = append(req.Fields, "*")
	}

	return req
}
func GenerateTime() string {
	t := time.Now()
	return fmt.Sprintf("%4d%02d%02v%02v%02v%02v", t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second())
}

func PublicKey(publicKeyPath string) (*rsa.PublicKey, error) {
	certificate, err := os.ReadFile(publicKeyPath)
	if err != nil {
		return nil, err
	}

	return jwt.ParseRSAPublicKeyFromPEM(certificate)
}

func PrivateKey(privateKeyPath string) (*rsa.PrivateKey, error) {
	keyFile, err := os.ReadFile(privateKeyPath)
	if err != nil {
		return nil, err
	}

	return jwt.ParseRSAPrivateKeyFromPEM(keyFile)
}

func MapJSONOrNull(t []byte) pgtype.JSON {
	if string(t) == "{}" || t == nil || string(t) == "null" || string(t) == "" {
		return pgtype.JSON{
			Status: pgtype.Null,
		}
	}

	return pgtype.JSON{
		Bytes:  t,
		Status: pgtype.Present,
	}
}
func EATTime() (string, error) {
	// Set the location to East Africa Time (EAT), which is UTC+3
	loc, err := time.LoadLocation("Africa/Nairobi") // Nairobi is in East Africa Time Zone
	if err != nil {
		fmt.Println("Error loading location:", err)
		return "", err
	}
	// Get the current time in the specified location
	now := time.Now().In(loc)

	// Format the time to only include year, month, day, hour, minute, and second
	// Layout: 2006-01-02 15:04:05 specifies the format by showing how the reference time should be represented.
	return now.Format("2006-01-02 15:04:05"), nil

}
func GetMerchantIDFromContext(c *gin.Context, timeOut time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), timeOut)
	defer cancel()

	domain, ok := ctx.Value("x-domain").(string)
	if !ok {
		return uuid.Nil.String(),
			errors.ErrInvalidUserInput.New("x-domain is not a string")
	}

	var mID string = uuid.Nil.String() // Default to null UUID

	if domain == string(constant.Merchant) || domain == string(constant.User) {
		tenant, ok := ctx.Value("x-tenant").(string)
		if !ok {
			return uuid.Nil.String(), errors.ErrInvalidUserInput.New(
				"invalid merchant id, expected string")
		}
		mID = tenant
	} else if domain == string(constant.CheckOut) ||
		domain == string(constant.System) {
		if id := c.Param("merchant_id"); id != "" {
			mID = id
		}
	} else {
		return uuid.Nil.String(), errors.ErrInvalidUserInput.New(
			"invalid domain")
	}

	return mID, nil
}

func GenerateHMAC(data, secret string) string {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(data))
	return base64.URLEncoding.EncodeToString(h.Sum(nil))
}

func VerifyHMAC(data, receivedMAC, secret string) bool {
	return hmac.Equal([]byte(receivedMAC), []byte(GenerateHMAC(data, secret)))
}
