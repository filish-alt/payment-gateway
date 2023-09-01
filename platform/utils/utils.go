package utils

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"strconv"
	"strings"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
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
			return errors.New("faild to parse value to uuid")
		}
		nuuid := uuid.NullUUID{}
		if s == nuuid.UUID {
			return errors.New(errorMessage)
		}
		return nil
	}
}

func CheckForNullUUIDString(errorMessage string) validation.RuleFunc {
	return func(value interface{}) error {
		s, ok := value.(string)
		if !ok {
			return errors.New("faild to parse value to uuid string")
		}
		id, err := uuid.Parse(s)
		if err != nil {
			return errors.New("faild to parse value to uuid string")
		}
		nuuid := uuid.NullUUID{}
		if id == nuuid.UUID {
			return errors.New(errorMessage)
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

	// Take the first 12 characters from the hash string
	if len(hashString) > length {
		hashString = hashString[:length]
	}

	return hashString, nil
}
func ConvertTimeFormatToInterval(input string) string {
	// Split the input by spaces
	parts := strings.Split(input, " ")
	// Initialize variables to hold the components
	var days, hours, minutes, seconds string

	// Iterate through the parts and extract the components
	for i := 0; i < len(parts); i += 2 {
		value := parts[i]
		unit := parts[i+1]

		switch unit {
		case "day", "days":
			days = value
		case "hour", "hours":
			hours = value
		case "minute", "minutes":
			minutes = value
		case "second", "seconds":
			seconds = value
		}
	}
	if days == "" {
		days = "0"
	}
	if hours == "" {
		hours = "0"
	}
	if minutes == "" {
		minutes = "0"
	}
	if seconds == "" {
		seconds = "0"
	}
	// Construct the formatted time string
	formattedTime := fmt.Sprintf("%s day %s:%s:%s", days, hours, minutes, seconds)
	return formattedTime
}
func ParseMixedDuration(input string) (time.Duration, error) {
	// timein, err := convertTimeFormatToInterval(input)
	// if err != nil {
	// 	return 0, err
	// }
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
