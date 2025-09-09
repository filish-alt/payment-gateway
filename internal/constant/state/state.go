package state

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

// type Domain string
type AuthDomains struct {
	Merchant Domain
	System   Domain
	User     Domain
	CheckOut Domain
	Internal Domain
	Provider Domain
}

// OpaConfigs represents the configuration structure for an Open Policy Agent (OPA) service.
type OpaConfigs struct {
	// ServiceID is the unique identifier for the OPA service.
	ServiceID string
	// Password is the authentication password for accessing the OPA service.
	Password string
	// Host is the host address where the OPA service is running.
	Host string
	// Admin is the username or identifier for the administrative account of the OPA service.
	// This is only used for the mock
	Admin string
}

func (o OpaConfigs) Validate() error {
	return validation.ValidateStruct(&o,
		validation.Field(&o.ServiceID, validation.Required),
		validation.Field(&o.Password, validation.Required),
		validation.Field(&o.Host, validation.Required),
		validation.Field(&o.Admin, validation.Required),
	)
}

type Domain struct {
	Name string
	ID   string
}

func (a AuthDomains) Validate() error {
	return validation.Validate([]string{
		a.Merchant.ID, a.System.ID, a.Merchant.Name,
		a.System.Name, a.User.Name, a.Provider.Name,
	}, validation.Each(validation.Required))
}

type EnatBankConfig struct {
	CashoutAuthorization       string `json:"cashout_authorization,omitempty"`
	PaymentRequestURL          string `json:"payment_request_url,omitempty"`
	SignKey                    string `json:"sign_key,omitempty"`
	MerchantCode               string `json:"merchant_code,omitempty"`
	SubscriptionPath           string `json:"subscription_path,omitempty"`
	BaseURL                    string `json:"base_url,omitempty"`
	ReturnURL                  string `json:"return_url,omitempty"`
	ServiceCode                string `json:"service_code,omitempty"`
	TransactionAuthorization   string `json:"transaction_authorization,omitempty"`
	CallBackNotificationHour   int    `json:"call_back_notification_hour"`
	CallBackNotificationMinute int    `json:"call_back_notification_minute"`
	CancellationPath           string `json:"cancellation_path"`
	WebPath                    string `json:"web_path"`
	FacilitationFee            string `json:"facilitation_fee"`
	SourceAccount              string `json:"source_account"`
	RecurringCut               int64  `json:"recurring_cut"`
}

func (c EnatBankConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.BaseURL, validation.Required),
		validation.Field(&c.ReturnURL, validation.Required),
		validation.Field(&c.ServiceCode, validation.Required),
		validation.Field(&c.MerchantCode, validation.Required),
		validation.Field(&c.TransactionAuthorization, validation.Required),
		validation.Field(&c.SubscriptionPath, validation.Required),
		validation.Field(&c.PaymentRequestURL, validation.Required),
		validation.Field(&c.CallBackNotificationHour, validation.Required),
		validation.Field(&c.CallBackNotificationMinute, validation.Required),
		validation.Field(&c.CancellationPath, validation.Required),
		validation.Field(&c.WebPath, validation.Required),
		validation.Field(&c.SourceAccount, validation.Required),
	)
}

type AccountingParams struct {
	// Asset 1000
	TelebirrCashInAccount   string
	TelebirrCashOutAccount  string
	AirtimeCashInAccount    string
	AirtimeCashOutAccount   string
	EnatBankCashInAccount   string
	EnatBankCashOutAccount  string
	CBEBirrCashInAccount    string
	CBEMobileCashInAccount  string
	MpesaCashInAccount      string
	AmharaBankCashInAccount string
	ZemenBankCashInAccount  string
	EtSwitchCashInAccount   string
	AwashCashInAccount      string

	// Liability 2000
	MerchantsAccountParentID string
	VatAccount               string
	//User Parent Accounts
	// this is liability account
	UserWalletParentAccount string
	// this is asset account
	UserPgReceivableAccount string

	// Equity 3000
	RetainedBalance string

	//Revenue 4000
	ServiceCharge       string
	ServiceChargeCustom string
	// receivable Account
	ReceivableAccount string

	// Expense 5000
	OperationalCost string
	Reimbursement   string
	Gift            string
}

func (a AccountingParams) Validate() error {
	return validation.Validate([]string{
		a.MpesaCashInAccount,
		a.TelebirrCashInAccount,
		a.TelebirrCashOutAccount,
		a.AirtimeCashInAccount,
		a.AirtimeCashOutAccount,
		a.EnatBankCashInAccount,
		a.EnatBankCashOutAccount,
		a.CBEBirrCashInAccount,
		a.CBEMobileCashInAccount,
		a.MerchantsAccountParentID,
		a.RetainedBalance,
		a.ServiceCharge,
		a.OperationalCost,
		a.Reimbursement,
		a.Gift,
		a.AmharaBankCashInAccount,
		a.ZemenBankCashInAccount,
		a.EtSwitchCashInAccount,
		a.AwashCashInAccount,
		a.VatAccount,
		a.ReceivableAccount,
		a.ServiceChargeCustom,
	}, validation.Each(validation.Required))
}

type AmharaBankConfig struct {
	BaseURL                 string
	AuthenticatePath        string
	MakeTransactionPath     string
	ValidateTransactionPath string
	UserName                string
	Password                string
}

func (a AmharaBankConfig) Validate() error {
	return validation.Validate([]string{
		a.BaseURL, a.AuthenticatePath, a.MakeTransactionPath,
		a.ValidateTransactionPath, a.UserName, a.Password,
	}, validation.Each(validation.Required))
}

type RedisConfig struct {
	RedisURL string `json:"redis_url,omitempty"`
}

func (r RedisConfig) Validate() error {
	return validation.ValidateStruct(&r,
		validation.Field(&r.RedisURL, validation.Required.Error("reddis_url is required")),
	)
}

type UploadParams struct {
	FileTypes []FileType
}

type FileType struct {
	Name            string
	Types           []string
	MaxSize         int64
	AllowCustomName bool
}

func (f *FileType) SetValues(values map[string]any) {
	name, ok := values["name"].(string)
	if ok {
		f.Name = name
	}

	types, ok := values["types"].([]any)
	if ok {
		for _, v := range types {
			typeString, ok := v.(string)
			if ok {
				f.Types = append(f.Types, typeString)
			}
		}
	}

	size, ok := values["max_size"].(int)
	if ok {
		f.MaxSize = int64(size)
	}

	allowCustomName, ok := values["allow_custom_name"].(bool)
	if ok {
		f.AllowCustomName = allowCustomName
	}
}

type EtSwitchConfig struct {
	UserName               string
	Password               string
	BaseURL                string
	RegisterOrderPath      string
	GetOrderStatusPath     string
	RecurringRequestPath   string
	RecurrenceType         string
	UpdateRecurringPath    string
	GetRecurringReportPath string
	RecurringCut           int64
	ReturnURL              string
}

func (e EtSwitchConfig) Validate() error {
	return validation.ValidateStruct(&e,
		validation.Field(&e.BaseURL, validation.Required.Error("Base URL is required")),
		validation.Field(&e.GetOrderStatusPath, validation.Required.Error("Get order status path is required")),
		validation.Field(&e.RegisterOrderPath, validation.Required.Error("Register order path is required")),
		validation.Field(&e.Password, validation.Required.Error("Password is required")),
		validation.Field(&e.UserName, validation.Required.Error("Username is required")),
		validation.Field(&e.RecurrenceType, validation.Required.Error("recurrence type is required")),
		validation.Field(&e.RecurringRequestPath, validation.Required.Error("recurring request path is required")),
		validation.Field(&e.UpdateRecurringPath, validation.Required.Error("update recurring path is required")),
		validation.Field(&e.GetRecurringReportPath, validation.Required.Error("get recurring report path is required")),
		validation.Field(&e.ReturnURL, validation.Required.Error("return url is required")),
	)
}

type ActivityLogConfig struct {
	ConfidentialFields, SkipPaths, SkipRegexPaths, SkipMethods []string
	AsyncSave                                                  bool
	MaxRequestBodySize, MaxResponseBodySize                    int64
}

type PartnerMerchantConfigs struct {
	MessageTemplate    string
	AdminInvitationURL string
}

func (pm PartnerMerchantConfigs) Validate() error {
	return validation.ValidateStruct(&pm,
		validation.Field(&pm.MessageTemplate, validation.Required),
		validation.Field(&pm.AdminInvitationURL, validation.Required),
	)
}

type AuthConfig struct {
	MaxLoginAttempts         int32
	TrackedPins              int32
	SessionTimeout           time.Duration // How long a session is valid
	IdleTimeout              time.Duration // How long before session expires due to inactivity
	RequirePinAfterIdle      bool          // Whether to require PIN after idle timeout
	LoginLockDuration        time.Duration
	EnableSessionExtension   bool // Whether to extend session on activity
	EnforceUniqueSession     bool // Whether to enforce single session per user
	EnforceClientConsistency bool // Whether to enforce client consistency checks
	PinOtpDuration           time.Duration
}

func (a AuthConfig) Validate() error {
	return validation.ValidateStruct(&a,
		validation.Field(&a.MaxLoginAttempts, validation.Required, validation.Min(1)),
		validation.Field(&a.TrackedPins, validation.Required, validation.Min(1)),
		validation.Field(&a.SessionTimeout, validation.Required, validation.By(ValidateDuration)),
		validation.Field(&a.LoginLockDuration, validation.Required, validation.By(ValidateDuration)),
		validation.Field(&a.PinOtpDuration, validation.Required, validation.By(ValidateDuration)),
		validation.Field(&a.IdleTimeout, validation.Required, validation.By(ValidateDuration)),
	)
}

type BiometricConfig struct {
	RPID             string
	RPDisplayName    string
	RPOrigins        []string
	ChallengeTimeout time.Duration
}

func (b BiometricConfig) Validate() error {
	return validation.ValidateStruct(&b,
		validation.Field(&b.RPID, validation.Required),
		validation.Field(&b.RPDisplayName, validation.Required),
		validation.Field(&b.RPOrigins, validation.Required),
		validation.Field(&b.ChallengeTimeout, validation.Required, validation.By(ValidateDuration)),
	)
}

func ValidateDuration(t interface{}) error {
	ttl, ok := t.(time.Duration)
	if !ok {
		return validation.ErrDateInvalid
	}

	if ttl.Minutes() == 0 {
		return validation.ErrRequired
	}

	return nil
}
