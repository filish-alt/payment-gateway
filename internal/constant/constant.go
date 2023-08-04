package constant

import (
	"fmt"
	"time"
)

type Domain string

var (
	Client Domain = "client"
	ACTIVE        = "ACTIVE"
)

type ContextKey any

func DateString(t time.Time) string {
	return fmt.Sprintf("%d%02d%02d%02d%02d%02d", t.Year(), int(t.Month()), t.Day(), t.Hour(), t.Minute(), t.Second())
}

const (
	ENAT_BANK_CONVERSATION_ID_FORMAT = "20060102150405.999"
)
