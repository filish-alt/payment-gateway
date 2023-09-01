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

type StatusBool string

const (
	StatusBoolYes StatusBool = "YES"
	StatusBoolNO  StatusBool = "NO"
)

type Status string

const (
	StatusPending    Status = "PENDING"
	StatusActive     Status = "ACTIVE"
	StatusInactive   Status = "INACTIVE"
	StatusFailed     Status = "FAILED"
	StatusSucceeded  Status = "SUCCEEDED"
	StatusProcessing Status = "PROCESSING"
	StatusExpired    Status = "EXPIRED"
	StatusCancelled  Status = "CANCELED"
	StatusCancelling Status = "CANCELLING"
	StatusPassDue    Status = "PASSDUE"
)

type Frequency string

const (
	FrequencyYearly  Frequency = "YEAR"
	FrequencyMonthly Frequency = "MONTH"
	FrequencyWeekly  Frequency = "WEEK"
	FrequencyDaily   Frequency = "DAY"
)
const (
	AuthorizationHeaderkey  = "authorization"
	AuthorizationTypeBearer = "bearer"
	AuthorizationPayloadKey = "authorization_payload"
)
