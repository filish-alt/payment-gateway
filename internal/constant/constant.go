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

const (
	Merchant        Domain = "merchant"
	User            Domain = "user"
	System          Domain = "system"
	PaymentProvider Domain = "payment_provider"
)

// Subscription constant
const (
	//Specific for enat bank
	NEWSUBSCRIPTION     = "NEW"
	UPGRADESUBSCRIPTION = "UPGRADE"
)

func DateString(t time.Time) string {
	return fmt.Sprintf("%d%02d%02d%02d%02d%02d", t.Year(), int(t.Month()), t.Day(), t.Hour(), t.Minute(), t.Second())
}
