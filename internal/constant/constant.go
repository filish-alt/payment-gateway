package constant

import (
	"fmt"
	"time"
)

type ContextKey any

type Domain string

const (
	Client   Domain = "client"
	Merchant Domain = "merchant"
	User     Domain = "user"
	System   Domain = "system"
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
	StatusPending                      Status = "PENDING"
	StatusActive                       Status = "ACTIVE"
	StatusInactive                     Status = "INACTIVE"
	StatusFailed                       Status = "FAILED"
	StatusSucceeded                    Status = "SUCCEEDED"
	StatusProcessing                   Status = "PROCESSING"
	StatusExpired                      Status = "EXPIRED"
	StatusCancelled                    Status = "CANCELED"
	StatusCancelling                   Status = "CANCELLING"
	StatusPassDue                      Status = "PASSDUE"
	StatusAccountingTransactionPending Status = "ACC_TX_PENDING"
	StatusWebHookPending               Status = "WEBHOOK_PENDING"
)

type Frequency string

const (
	FrequencyYearly  Frequency = "YEAR"
	FrequencyMonthly Frequency = "MONTH"
	FrequencyWeekly  Frequency = "WEEK"
	FrequencyDaily   Frequency = "DAY"
)
const (
	AuthorizationHeaderkey       = "Authorization"
	AuthorizationTypeBearer      = "Bearer"
	AuthorizationPayloadKey      = "authorization_payload"
	REQUESTTIME                  = "2006-01-02 15:04:05"
	ENATBANKCONVERSATIONIDFORMAT = "20060102150405.999"
)

type CallBackAction string

const (
	AddSubscriptionConfirmed          CallBackAction = "ADD_SUBSCRIPTION_CONFIRMED"
	AddSubscriptionFailed             CallBackAction = "ADD_SUBSCRIPTION_FAILED"
	SubscriptionRenewed               CallBackAction = "SUBSCRIPTION_RENEWED"
	FailedToRenewSubscription         CallBackAction = "FAILED_TO_RENEW_SUBSCRIPTION"
	UserSubscriptionPaymentExpired    CallBackAction = "USER_SUBSCRIPTION_PAYMENT_EXPIRED"
	UserSubscriptionPaymentInProgress CallBackAction = "USER_SUBSCRIPTION_PAYMENT_IN_PROGRESS"
	UserSubscriptionCancelled         CallBackAction = "USER_SUBSCRIPTION_CANCELLED"
	PaymentCompleted                  CallBackAction = "PAYMENT_FULFILLED"
	PaymentIncomplete                 CallBackAction = "PAYMENT_FAILED"
)

type CallBackSource string

const (
	ChargeSuccess         CallBackSource = "charge.success"
	ChargeFailed          CallBackSource = "charge.failed"
	SubscriptionCancelled CallBackSource = "subscription.cancelled"
	SubscriptionActive    CallBackSource = "subscription.active"
	SubscriptionSuspended CallBackSource = "subscription.suspended"
)

type UpgradePolicy string

const (
	UpgradePolicyOverwrite UpgradePolicy = "OVERWRITE"
	UpgradePolicyAdded     UpgradePolicy = "ADDED"
	UpgradePolicyCanceled  UpgradePolicy = "CANCELED"
)

type PaymentProvider string

const (
	Telebirr   PaymentProvider = "TELEBIRR"
	EnatBank   PaymentProvider = "ENAT_BANK"
	Zemen      PaymentProvider = "ZEMEN"
	MPesa      PaymentProvider = "MPESA"
	AmharaBank PaymentProvider = "AMHARA_BANK"
	EtSwitch   PaymentProvider = "ETSWITCH"
	Airtime    PaymentProvider = "AIRTIME"
)

type SMS string

const (
	AIRTIMERecurringPaymentSMSNotification SMS = "recurring_payment_sms_notification"
	AIRTIMEFirstPaymentSMSNotification     SMS = "first_time_payment_sms_notification"
	AIRTIMEGracePeriodSMS                  SMS = "grace_period_sms"
	AIRTIMEAlreadyActiveSubscriptionSMS    SMS = "already_active_subscription_sms"
	AIRTIMEUnsubscriptionSMS               SMS = "unsubscription_sms"
	AIRTIMEFailedPaymentSMS                SMS = "failed_payment_sms"
)

type IDType string

const (
	IDTypeSubscriptionID IDType = "subscription_id"
	IDTypeThirdPartyID   IDType = "third_party_id"
)

type PaymentType string

const (
	PaymentTypeRecurring PaymentType = "RECURRING"
	PaymentTypeOneTime   PaymentType = "ONETIME"
)

type TransactionType string

const (
	Payout                  TransactionType = "PAYOUT"
	TransactionTypeTransfer TransactionType = "TRANSFER"
)

type Duration string

const (
	DurationEnumForever   Duration = "FOREVER"
	DurationEnumOnce      Duration = "ONCE"
	DurationEnumRepeating Duration = "REPEATING"
)

type DiscountType string

const (
	DiscountTypePERCENT DiscountType = "PERCENT"
	DiscountTypeFLAT    DiscountType = "FLAT"
)

type PaymentPlatform string

const (
	PaymentPlatformWEB PaymentPlatform = "WEB"
	PaymentPlatformSDK PaymentPlatform = "SDK"
)

type TransferSource string

const (
	TransferSourceInternal TransferSource = "INTERNAL"
	TransferSourceExternal TransferSource = "EXTERNAL"
)

const (
	ZemenBankTypeAuthenticate = "Authenticate"
	ZemenBankTypePayment      = "payement"
	ZemenBankSuccess          = "success"
)
