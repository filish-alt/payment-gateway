package constant

import (
	"fmt"
	"time"
)

type AmountType string

const (
	AmountTypePercentage AmountType = "PERCENT"
	AmountTypeFlat       AmountType = "FLAT"
)
const NoBalance = "NO_BALANCE"

type ContextKey any

type Domain string

const (
	Client   Domain = "client"
	Merchant Domain = "merchant"
	User     Domain = "user"
	System   Domain = "system"
	CheckOut Domain = "checkout"
	Internal Domain = "internal"
	Provider Domain = "provider"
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
	StatusCanceled                     Status = "CANCELED"
	StatusCancelling                   Status = "CANCELLING"
	StatusPassDue                      Status = "PASSDUE"
	StatusAccountingTransactionPending Status = "ACC_TX_PENDING"
	StatusWebHookPending               Status = "WEBHOOK_PENDING"
	StatusArchieved                    Status = "ARCHIVED"
	StatusDeclined                     Status = "DECLINED"
	StatusCompleted                    Status = "COMPLETED"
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
	CBEMobile  PaymentProvider = "CBE_MOBILE"
	Wallet     PaymentProvider = "WALLET"
	Awash      PaymentProvider = "AWASH"
	USSDPush   PaymentProvider = "USSD_PUSH"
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
	PaymentTypeBiller    PaymentType = "BILLER"
	PaymentTypeCancel    PaymentType = "CANCEL"
	PaymentTypeTopUp     PaymentType = "TOPUP"
	PaymentTypeP2P       PaymentType = "P2P"
)

type ProductType string

const (
	ProductTypeRecurring ProductType = "RECURRING"
	ProductTypeOneTime   ProductType = "ONETIME"
)

type Channel string

const (
	QRPayment     Channel = "QR"
	LinkPayment   Channel = "LINK"
	DirectPayment Channel = "DIRECT"
)

type TransactionType string

const (
	TransactionTypeWithdraw TransactionType = "WITHDRAW"
	TransactionTypeTransfer TransactionType = "TRANSFER"
)

type Duration string

const (
	DurationEnumForever   Duration = "FOREVER"
	DurationEnumOnce      Duration = "ONCE"
	DurationEnumRepeating Duration = "REPEATING"
)

type InvitationType string

const (
	InvitationTypeUser     InvitationType = "InviteUser"
	InvitationTypeMerchant InvitationType = "InviteMerchant"
)

type TransferSource string

const (
	TransferSourceInternal TransferSource = "INTERNAL"
	TransferSourceExternal TransferSource = "EXTERNAL"
)

const (
	ZemenBankTypeAuthenticate = "Authenticate"
	ZemenBankTypePayment      = "payment"
	ZemenBankSuccess          = "success"
)

type CurrencyCode string

const (
	USD CurrencyCode = "USD"
	ETB CurrencyCode = "ETB"
	EUR CurrencyCode = "EUR"
	GBP CurrencyCode = "GBP"
)

type CbeMobileAdditionalField string

const (
	Amount          CbeMobileAdditionalField = "amount"
	Mark            CbeMobileAdditionalField = "mark"
	PaymentIntentID CbeMobileAdditionalField = "payment_intent_id"
)

type Method string

const (
	MethodPost  Method = "POST"
	MethodPut   Method = "PUT"
	MethodPatch Method = "PATCH"
)

// type PgEvent string

// const (
// 	CallbackInsert PgEvent = "call_backs_insert"
// )

type PubSub string

const (
	PubSubPaymentConfirmation PubSub = "payment_confirmation"
	PubSubCallbackNotify      PubSub = "callback_insert"
	PubSubRedisKeyExpired     PubSub = "__keyevent@0__:expired"
)

type AccountStatus string

const (
	AccountStatusActive   AccountStatus = "ACTIVE"
	AccountStatusPending  AccountStatus = "PENDING"
	AccountStatusInactive AccountStatus = "INACTIVE"
	AccountStatusNoCredit AccountStatus = "NO_CREDIT"
	AccountStatusNoDebit  AccountStatus = "NO_DEBIT"
)

type AccountType string

const (
	AccountTypeHead AccountType = "HEAD"
	AccountTypeLeaf AccountType = "LEAF"
)

type WalletType string

const (
	WalletTypeMain WalletType = "MAIN"
	WalletTypeGig  WalletType = "GIG"
)

type QrCodeType string

const (
	QrCodeTypeDynamic QrCodeType = "DYNAMIC"
	QrCodeTypeStatic  QrCodeType = "STATIC"
)

type Splitter string

const (
	SplitterColon Splitter = ":"
)

type EventType string

const (
	EventCallbackExpired EventType = "callback_key_expired"
)

// Redis key patterns
const (
	UserSessionKeyPattern    = "user:%s:session:%s"      // user:ssoID:session:token
	UserCurrentSessionKey    = "user:%s:current_session" // user:ssoID:current_session
	UserAttemptsKeyPattern   = "user:%s:attempts:%s"     // user:ssoID:attempts:type
	UserLockKeyPattern       = "user:%s:lock:%s"         // user:ssoID:lock:type
	UserSessionSearchPattern = "user:%s:session:*"       // user:ssoID:session:*
	AllSessionsPattern       = "user:*:session:*"        // user:*:session:*
	AllLocksPattern          = "user:*:lock:*"           // user:*:lock:*
	AllAttemptsPattern       = "user:*:attempts:*"       // user:*:attempts:*
	ResetPinOtpCacheKey      = "user:%s:reset_pin_otp"   // user:ssoID:reset_pin_otp
	ResetPinOtpCachePattern  = "user:*:reset_pin_otp"    // user:*:reset_pin_otp

	// Security constants
	SessionCleanupBatch = 100

	// Biometric constants
	UserBiometricChallenge            = "user:%s:challenge"                // user:ssoID:challenge
	UserEnrollBiometricChallenge      = "user:%s:challenge:%s"             // user:ssoID:challenge:enroll
	UserLoginBiometricChallenge       = "user:%s:challenge:%s"             // user:ssoID:challenge:login
	UserWebAuthnRegistrationSession   = "user:%s:webauthn:register:%s"     // user:ssoID:webauthn:register:deviceID
	UserWebAuthnAuthenticationSession = "user:%s:webauthn:authenticate:%s" // user:ssoID:webauthn:authenticate:deviceID

	EphemeralQRKeyPrefix     = "ephemeral_qr:%v"
	UserEphemeralQRKeyPrefix = "user_ephemeral_qr:%v"
)

type LockType string

const (
	LockTypeLogin LockType = "login"
	LockTypePin   LockType = "pin"
)

type ChallengeType string

const (
	ChallengeTypeEnroll ChallengeType = "enroll"
	ChallengeTypeLogin  ChallengeType = "login"
)

// PaymentResponseType defines how the frontend should handle the payment response
type PaymentResponseType string

const (
	// PaymentResponseTypeRedirect - Frontend should redirect user to the provided URL
	PaymentResponseTypeRedirect PaymentResponseType = "redirect"
	// PaymentResponseTypeConfirmation - Payment was processed immediately, show confirmation
	PaymentResponseTypeConfirmation PaymentResponseType = "confirmation"
	// PaymentResponseTypePending - Payment initiated, waiting for async confirmation
	PaymentResponseTypePending PaymentResponseType = "pending"
)

// SubscriptionResponseType defines how the frontend should handle the subscription response
type SubscriptionResponseType string

const (
	// SubscriptionResponseTypeRedirect - Frontend should redirect user to the provided URL
	SubscriptionResponseTypeRedirect SubscriptionResponseType = "redirect"
	// SubscriptionResponseTypeConfirmation - Subscription was processed immediately
	SubscriptionResponseTypeConfirmation SubscriptionResponseType = "confirmation"
	// SubscriptionResponseTypePending - Subscription initiated, waiting for async confirmation
	SubscriptionResponseTypePending SubscriptionResponseType = "pending"
)
