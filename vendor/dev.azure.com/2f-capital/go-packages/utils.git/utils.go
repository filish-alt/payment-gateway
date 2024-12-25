package utils

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"reflect"
	"strings"
	"time"
	"unicode"

	"github.com/leekchan/accounting"
	"github.com/shopspring/decimal"
)

const (
	AddisAbabaTimeLocation = "Africa/Addis_Ababa"
)

var TimeZonestoUtcMap = map[string]string{
	"ETH (LOCAL)": "UTC-3",
	"EAT":         "UTC+3",
	"IDLW":        "UTC-12",
	"SST":         "UTC-11",
	"HST":         "UTC-10",
	"AKST":        "UTC-9",
	"PST":         "UTC-8",
	"MST":         "UTC-7",
	"CST":         "UTC-6",
	"EST":         "UTC-5",
	"AST":         "UTC-4",
	"GMT":         "UTC+0",
	"CET":         "UTC+1",
	"EET":         "UTC+2",
	"MSK":         "UTC+3",
	"GST":         "UTC+4",
	"PKT":         "UTC+5",
	"BST":         "UTC+6",
	"ICT":         "UTC+7",
	"JST":         "UTC+9",
	"AEST":        "UTC+10",
	"NZST":        "UTC+12",
}
var TimeUtcToTimeZonesMap = map[string]string{
	"UTC+3":  "EAT",
	"UTC-12": "IDLW",
	"UTC-11": "SST",
	"UTC-10": "HST",
	"UTC-9":  "AKST",
	"UTC-8":  "PST",
	"UTC-7":  "MST",
	"UTC-6":  "CST",
	"UTC-5":  "EST",
	"UTC-4":  "AST",
	"UTC-3":  "ETH (LOCAL)",
	"UTC+0":  "GMT",
	"UTC+1":  "CET",
	"UTC+2":  "EET",
	"UTC+4":  "GST",
	"UTC+5":  "PKT",
	"UTC+6":  "BST",
	"UTC+7":  "ICT",
	"UTC+9":  "JST",
	"UTC+10": "AEST",
	"UTC+12": "NZST",
}

func Contains[T comparable](value T, array []T) bool {
	for _, v := range array {
		if v == value {
			return true
		}
	}

	return false
}

func ContainsWithMatcher[T comparable, B any](value T, array []B, matcher func(value T, arrayValue B) bool) bool {
	for i := 0; i < len(array); i++ {
		if matcher(value, array[i]) {
			return true
		}
	}

	return false
}

// StructEqual checks if the given matching exported columns of two struct types are equal
func StructEqual(a, b any, fields []string) error {
	if reflect.ValueOf(a).Kind() != reflect.Struct || reflect.ValueOf(b).Kind() != reflect.Struct {
		return fmt.Errorf("a and/or b is/are not struct type/s")
	}

	for _, v := range fields {
		if !unicode.IsUpper(rune(v[0])) {
			return fmt.Errorf("%s is unexported field", v)
		}

		fa := reflect.ValueOf(a).FieldByName(v)
		if !fa.IsValid() {
			return fmt.Errorf("a has no field named %s", v)
		}

		fb := reflect.ValueOf(b).FieldByName(v)
		if !fb.IsValid() {
			return fmt.Errorf("b has no field named %s", v)
		}

		if !reflect.DeepEqual(fa.Interface(), fb.Interface()) {
			return fmt.Errorf("a.%[1]s != b.%[1]s, (a.%[1]s=%[2]v, b.%[1]s=%[3]v)", v, fa.Interface(), fb.Interface())
		}
	}

	return nil
}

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

// IsItDayTime returns true if the time is daytime
// In Ethiopian time location
func IsItDayTime(req time.Time) (bool, error) {

	loc, err := time.LoadLocation(AddisAbabaTimeLocation)
	if err != nil {
		return false, err
	}
	timeLocal := req.In(loc)
	if timeLocal.Hour() > 21 || timeLocal.Hour() < 6 {
		// this is night time
		return false, nil
	}
	return true, nil
}

// GenerateRandomDigits generate Random Digit
func GenerateRandomDigits(length int) string {
	str := Digits

	randDigit := make([]byte, length)
	_, _ = io.ReadAtLeast(rand.Reader, randDigit, length) //nolint:errcheck // since length = len(randString)

	for i := 0; i < len(randDigit); i++ {
		randDigit[i] = str[int(randDigit[i])%len(str)]
	}

	return string(randDigit)
}

// FormatMoney returns a formatted money value with precision 2.
func FormatMoney[T float64 | float32 | decimal.Decimal](value T) string {
	return (&accounting.Accounting{Precision: 2, Symbol: ""}).FormatMoney(value)
}

// ConvertTimeZoneToUtc converts any time zone to utc
func ConvertTimeZoneToUtc(timeZone string) (string, error) {
	var utc string
	var ok bool
	if strings.Contains(strings.ToLower(timeZone), "utc") {
		return timeZone, nil
	}

	if strings.Contains(timeZone, "GM") {
		if strings.Contains(timeZone, "+") {
			tz := strings.Split(timeZone, "+")
			utc = "UTC+" + tz[1]
		} else if strings.Contains(timeZone, "-") {
			tz := strings.Split(timeZone, "-")
			utc = "UTC-" + tz[1]
		}
		return utc, nil
	} else if strings.Contains(timeZone, "UTC") {
		return timeZone, nil
	}
	utc, ok = TimeZonestoUtcMap[timeZone]
	if !ok {
		return "", fmt.Errorf("this time zone is not supported %v", timeZone)
	}
	return utc, nil
}

// ConvertUtcToTimeZone converts utc time zone to corresponding time zone
func ConvertUtcToTimeZone(utcZone string) (string, error) {
	var tz string
	var ok bool

	if strings.ToLower(utcZone) == "utc" {
		return utcZone, nil
	}
	tz, ok = TimeUtcToTimeZonesMap[utcZone]
	if !ok {
		return "", fmt.Errorf("this time zone is not supported %v", utcZone)
	}
	return tz, nil
}

// PercentageChange calculates n percentage of x
func PercentageChange(n, x decimal.Decimal) (percentage decimal.Decimal) {
	if !x.IsZero() && !n.IsZero() {
		percentage = (n.Mul(x)).Div(decimal.NewFromInt(100))
		return percentage
	}
	return decimal.Zero
}
