package dto

import (
	"fmt"
	"paymentgateway/internal/constant"
	"regexp"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type PartnerMerchant struct {
	ID                   uuid.UUID
	ThirdPartyID         string
	PartnerID            uuid.UUID
	ParentID             uuid.UUID
	Status               constant.Status
	AmountType           constant.AmountType
	Amount               decimal.Decimal
	PaymentDelayInterval string
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

type GetPartnerMerchantByPartnerAndParent struct {
	PartnerID uuid.UUID
	ParentID  uuid.UUID
}
type CreatePartnerMerchant struct {
	ThirdPartyID         string
	PartnerID            uuid.UUID
	ParentID             uuid.UUID
	AmountType           constant.AmountType
	Amount               decimal.Decimal
	PaymentDelayInterval string
}

// CreatePartnerMerchantParams represents the parameters required to create a partner merchant.
// It includes details about the merchant, such as identification, financial information, and contact details.
type CreatePartnerMerchantParams struct {
	// ThirdPartyID is the identifier for the third-party system associated with the merchant.
	ThirdPartyID string `json:"third_party_id,omitempty" example:"1"`
	// ParentID is the unique identifier of the parent merchant, if applicable.
	ParentID uuid.UUID `json:"-"`
	// PartnerID is the unique identifier of the partner associated with the merchant.
	PartnerID uuid.UUID `json:"partner_id,omitempty" example:"550e8400-e29b-41d4-a716-446655440001"`
	// AmountType specifies the type of amount, such as "flat" or "percentage".
	AmountType constant.AmountType `json:"amount_type,omitempty" example:"flat"`
	// Amount represents the monetary value associated with the merchant.
	Amount decimal.Decimal `json:"amount,omitempty" example:"5"`
	// PaymentDelayInterval specifies the delay interval for payments, such as "12h" or "1d".
	PaymentDelayInterval string `json:"payment_delay_interval,omitempty" example:"12h"`
	// MerchantName is the trade name of the merchant.
	MerchantName string `json:"merchant_name,omitempty" example:"Merchant Name"`
	// Name is the official name of the merchant.
	Name string `json:"name,omitempty" example:"Example Merchant"`
	// Email is the email address of the merchant.
	Email string `json:"email,omitempty" example:"merchant@example.com"`
	// PhoneNumber is the contact phone number of the merchant.
	PhoneNumber string `json:"phone_number,omitempty" example:"+1234567890"`
	// AdminPhoneNumber is the admin phone number of the merchant.
	AdminPhoneNumber string `json:"admin_phone_number,omitempty" example:"+1234567890"`
	// Address is the physical address of the merchant.
	Address string `json:"address,omitempty" example:"1234 Merchant St, City, Country"`
	// TINNumber is the tax identification number or license document for the merchant.
	TINNumber string `json:"tin_number,omitempty" example:"license.pdf" swaggerignore:"true"`
}

func (c CreatePartnerMerchantParams) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.AdminPhoneNumber, validation.By(func(value any) error {
			v, ok := value.(string)
			if !ok {
				return fmt.Errorf("invalid admin phone number")
			}
			// admin phone number is required if partner id is not provided
			if c.PartnerID == uuid.Nil {
				if v == "" {
					return fmt.Errorf("admin phone number is required")
				}
			}
			if v != "" {
				if err := ValidatePhone(v); err != nil {
					return fmt.Errorf("invalid admin phone number")
				}
			}
			return nil
		})),
	)
}

func (c CreatePartnerMerchant) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Amount, validation.Required.Error("Amount is required"),
			validation.By(ValidateDecimalMin(decimal.NewFromFloat(1),
				fmt.Sprintf("value must be greater than or equal to %v", 1)))),
		validation.Field(&c.ParentID, validation.Required.Error("parent id is required"),
			is.UUID.Error("parent-id could be valid UUID")),
		validation.Field(&c.PartnerID, validation.Required.Error("partner id is required"),
			is.UUID.Error("partner-id could be valid UUID")),
		validation.Field(&c.AmountType, validation.Required.Error("amount type is required"),
			validation.In(constant.AmountTypeFlat, constant.AmountTypePercentage).Error(
				"amount type must be either FLAT or PERCENTAGE")),
		validation.Field(&c.ThirdPartyID, validation.Required.Error("third-party-id is required")),
		validation.Field(&c.PaymentDelayInterval, validation.Required.Error("payment delay-interval is required"),
			validation.By(ValidateIntervaltime)),
	)
}

// ServiceFee      decimal.NullDecimal
type UpdateMerchantParams struct {
	// Name of the merchant
	Name string `json:"name,omitempty" example:"Updated Merchant"`
	// Status of the merchant
	Status constant.Status `json:"status,omitempty" example:"active"`
	// Email address of the merchant
	Email string `json:"email,omitempty" example:"updated@example.com"`
	// Phone number of the merchant
	PhoneNumber string `json:"phone_number,omitempty" example:"+1234567890"`
	// Address of the merchant
	Address string `json:"address,omitempty" example:"1234 Updated St"`
	// Merchant name
	MerchantName string `json:"merchant_name,omitempty" example:"Updated Merchant Name"`
	// License document for the merchant
	LicenseDocument string `json:"license_document,omitempty" example:"updated_license.pdf"`
	// Logo of the merchant
	Logo string `json:"logo,omitempty" example:"updated_logo.png"`
	// Recurring status for the merchant
	Recurring string `json:"recurring,omitempty" example:"true"`
	// Additional details about the merchant
	Detail string `json:"detail,omitempty" example:"Updated details about the merchant"`
	// Return URL for the merchant
	ReturnURL string `json:"return_url,omitempty" example:"https://updated-merchant.com/return"`
	// Callback URL for the merchant
	CallbackURL string `json:"callback_url,omitempty" example:"https://updated-merchant.com/callback"`
	// ServiceFee is a fee the payment gatewey collects for the service provided
	ServiceFee decimal.Decimal `json:"service_fee,omitempty" example:"5"`
}

func (c UpdateMerchantParams) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Status, validation.When(c.Status != "", validation.In(constant.StatusActive,
			constant.StatusInactive, constant.StatusPending).Error("invalid status"))),
		// Validate the PhoneNumber using the ValidatePhone function if it has a value.
		validation.Field(&c.PhoneNumber, validation.When(c.PhoneNumber != "", validation.By(ValidatePhone))),
		// Validate the Email as an email if it has a value.
		validation.Field(&c.Email, validation.When(c.Email != "", is.Email.Error("invalid email"))),
	)
}

type Merchant struct {
	// Unique identifier for the merchant
	ID uuid.UUID `json:"id,omitempty" example:"550e8400-e29b-41d4-a716-446655440001"`
	// Name of the merchant
	Name string `json:"name,omitempty" example:"Example Merchant"`
	// Email address of the merchant
	Email string `json:"email,omitempty" example:"merchant@example.com"`
	// Phone number of the merchant
	PhoneNumber string `json:"phone_number,omitempty" example:"+1234567890"`
	// Address of the merchant
	Address string `json:"address,omitempty" example:"1234 Merchant St, City, Country"`
	// Merchant name
	MerchantName string `json:"merchant_name,omitempty" example:"Merchant Name"`
	// License document for the merchant
	LicenseDocument string `json:"license_document,omitempty" example:"license.pdf" swaggerignore:"true"`
	// License number for the merchant
	LicenseNumber string `json:"license_number,omitempty" example:"123456" swaggerignore:"true"`
	// TIN (Taxpayer Identification Number) for the merchant
	TINNumber string `json:"tin_number,omitempty" example:"123-456-789" swaggerignore:"true"`
	// Secret information (omitted in Swagger)
	Secret string `json:"secret,omitempty" swaggerignore:"true"`
	// Logo of the merchant
	Logo string `json:"logo,omitempty" example:"logo.png"`
	// Recurring bool indicates if the merchant supports recurring transactions
	Recurring constant.StatusBool `json:"recurring,omitempty" example:"true"`
	// Detail string for additional information about the merchant
	Detail string `json:"detail,omitempty" example:"Additional details about the merchant"`
	// Return URL for the merchant
	ReturnURL string `json:"return_url,omitempty" example:"https://merchant.com/return"`
	// Callback URL for the merchant
	CallbackURL string `json:"callback_url,omitempty" example:"https://merchant.com/callback"`
	// Status of the merchant
	Status constant.Status `json:"status,omitempty" example:"active"`
	// ServiceFee is a fee the payment gateway collects for the service provided
	ServiceFee decimal.Decimal `json:"service_fee,omitempty" example:"5"`
	// CreatedAt when the merchant was created
	CreatedAt time.Time `json:"created_at,omitempty" example:"2023-09-11T14:30:00Z"`
	// UpdatedAt when the merchant was last updated
	UpdatedAt time.Time `json:"updated_at,omitempty" example:"2023-09-11T15:45:00Z"`
	// Secret token (omitted in Swagger)
	SecretToken string `json:"secret_token,omitempty" swaggerignore:"true"`
	// PaymentMethodList is list of payment methods that are allowed to be used by the customers of the merchant
	PaymentMethodList []uuid.UUID `json:"payment_method_list,omitempty" example:"[550e8400-e29b-41d4-a716-446655440001]"`
	// Wallets is a list of wallets that the merchant supports
	Wallets []Wallet `json:"wallets,omitempty"`
	// BankAccounts is a list of bank accounts associated with the merchant
	BankAccounts []MerchantBankAccount `json:"bank_accounts,omitempty"`
}

func (m Merchant) Validate(pm []PaymentMethod) error {
	return validation.ValidateStruct(&m,
		validation.Field(&m.Name,
			validation.Required.Error("name is required"),
		),
		validation.Field(&m.Email,
			validation.Required.Error("email is required"),
			is.Email.Error("invalid email provided")),
		validation.Field(&m.PhoneNumber,
			validation.Required.Error("phone number is required"),
			validation.By(ValidatePhone),
		),
		validation.Field(&m.MerchantName,
			validation.Required.Error("merchant name is required"),
			validation.Length(4, 0).Error("merchant name is too short"),
		),
		validation.Field(&m.Address, validation.Required.Error("address is required")),
		validation.Field(&m.TINNumber,
			validation.Required.Error("TIN is required"),
			validation.Match(regexp.MustCompile(`^\d{10}$`)).Error("TIN must be 10 digits"),
		),
		validation.Field(&m.ReturnURL, validation.When(m.ReturnURL != "", is.URL.Error("invalid return URL"))),
		validation.Field(&m.CallbackURL, validation.When(m.CallbackURL != "", is.URL.Error("invalid callback URL"))),
		validation.Field(&m.PaymentMethodList, validation.By(func(value interface{}) error {
			v, ok := value.([]uuid.UUID)
			if !ok {
				return fmt.Errorf("invalid payment method list")
			}
			if v != nil {
				if !VerifyPaymentMethod(pm, v) {
					return fmt.Errorf("invalid payment method")
				}
			}
			return nil
		})),
	)
}
func VerifyPaymentMethod(pm []PaymentMethod, ids []uuid.UUID) bool {
	pmIDSet := make(map[uuid.UUID]bool, len(pm))
	for _, method := range pm {
		pmIDSet[method.ID] = true
	}
	for _, id := range ids {
		if !pmIDSet[id] {
			return false
		}
	}
	return true
}

type MerchantBankAccount struct {
	//MerchantID is a Unique identifier for the merchant
	MerchantID uuid.UUID `json:"merchant_id,omitempty"`
	//Merchant is Details of the merchant
	Merchant Merchant `json:"merchant,omitempty"`
	//ID is a Unique identifier for the merchant bank account
	ID uuid.UUID `json:"id,omitempty"`
	// AccountNumber is the number of the merchant account
	AccountNumber string `json:"account_number,omitempty"`
	// Status of the account
	// * PENDING
	// * ACTIVE
	// * INACTIVE
	Status constant.Status `json:"status,omitempty"`
	// BankID is the bank identifier
	BankID uuid.UUID `json:"bank_id,omitempty"`
	//DefaultAccount is an indicator for whether the account is a default account
	// * YES
	// * NO
	DefaultAccount constant.StatusBool `json:"default_account,omitempty"`
	//CreatedAt is the Timestamp for when the account was created
	CreatedAt time.Time `json:"created_at,omitempty"`
	//UpdatedAt is the Timestamp for when the account was last updated
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

// CreateBankAccount represents a request to create a new bank account.
type CreateBankAccount struct {
	// AccountNumber is the requested account number for the new account.
	AccountNumber string `json:"account_number,omitempty" example:"123456789"`
	// BankID is the ID of the bank where the account should be created.
	BankID uuid.UUID `json:"bank_id,omitempty" example:"550e8400-e29b-41d4-a716-446655440000"`
}

func (c CreateBankAccount) Validate(paymentMethods []PaymentMethod) error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.BankID, validation.By(func(paymentMethods []PaymentMethod) validation.RuleFunc {
			return func(value interface{}) error {
				id, ok := value.(uuid.UUID)
				if !ok || id == uuid.Nil {
					return fmt.Errorf("invalid bank id")
				}
				exists := false
				for _, p := range paymentMethods {
					if id == p.ID {
						exists = true
					}
				}

				if !exists {
					return fmt.Errorf("unsupported bank")
				}
				return nil
			}
		}(paymentMethods))),
		validation.Field(&c.AccountNumber, validation.Required.Error("account number is required")),
	)
}

type UpdateMerchantBankAccount struct {
	// Status of the account
	// * PENDING
	// * ACTIVE
	// * INACTIVE
	Status constant.Status `json:"status,omitempty"`
	//DefaultAccount is an indicator for whether the account is the merchant's default account
	// * YES
	// * NO
	DefaultAccount constant.StatusBool `json:"default_account,omitempty"`
}

func (u UpdateMerchantBankAccount) Validate() error {
	return validation.ValidateStruct(&u,
		validation.Field(&u.Status,
			validation.When(
				u.Status != constant.Status(""), validation.In(
					constant.StatusActive,
					constant.StatusInactive,
				).Error("invalid value for status"),
			),
		),
		validation.Field(&u.DefaultAccount,
			validation.When(
				u.DefaultAccount != constant.StatusBool(""), validation.In(
					constant.StatusBoolYes,
					constant.StatusBoolNO,
				).Error("invalid value for default account"),
			),
		),
	)
}

type MerchantKey struct {
	ID            uuid.UUID       `json:"id,omitempty"`
	TokenID       uuid.UUID       `json:"token_id,omitempty"`
	WebhookSecret string          `json:"webhook_secret,omitempty"`
	Merchant      Merchant        `json:"merchant,omitempty"`
	Status        constant.Status `json:"status,omitempty"`
	CreatedAt     time.Time       `json:"created_at,omitempty"`
}
type MerchantPaymentKey struct {
	ID              uuid.UUID       `json:"id,omitempty"`
	TokenID         uuid.UUID       `json:"token_id,omitempty"`
	ClientID        string          `json:"client_id,omitempty"`
	Merchant        Merchant        `json:"merchant,omitempty"`
	Status          constant.Status `json:"status,omitempty"`
	PaymentMethodID uuid.UUID       `json:"payment_method_id,omitempty"`
	SecretKey       string          `json:"secret_key,omitempty"`
	CreatedAt       time.Time       `json:"created_at,omitempty"`
}
type UpdateMerchantKey struct {
	Status constant.Status `json:"status,omitempty"`
	ID     uuid.UUID       `json:"id,omitempty"`
}
type DeleteMerchantKeyConfirmation struct {
	Status  string `json:"status,omitempty"`
	Message string `json:"message,omitempty"`
}
type CreateMerchantKeyParams struct {
	TokenID       uuid.UUID `json:"token_id"`
	MerchantID    uuid.UUID `json:"merchant_id"`
	WebhookSecret string    `json:"webhook_secret"`
}
type CreateMerchantPaymentKeyParams struct {
	TokenID         uuid.UUID `json:"token_id"`
	MerchantID      uuid.UUID `json:"merchant_id"`
	ClientID        string    `json:"client_id"`
	PaymentMethodID uuid.UUID `json:"payment_method_id"`
}
type MerchantSelfRegister struct {
	// Name of the merchant
	Name string `json:"name,omitempty" example:"Example Merchant"`
	// Email address of the merchant
	Email string `json:"email,omitempty" example:"merchant@example.com"`
	// Phone number of the merchant
	PhoneNumber string `json:"phone_number,omitempty" example:"+1234567890"`
	// Address of the merchant
	Address string `json:"address,omitempty" example:"1234 Merchant St, City, Country"`
	// Merchant name
	MerchantName string `json:"merchant_name,omitempty" example:"Merchant Name"`
	// Tin number of the merchant
	TINNumber string `json:"tin_number,omitempty" example:"123-456-789"`
}

func (m MerchantSelfRegister) Validate() error {
	return validation.ValidateStruct(&m,
		validation.Field(&m.Name,
			validation.Required.Error("name is required"),
		),
		validation.Field(&m.Email,
			validation.Required.Error("email is required"),
			is.Email.Error("invalid email provided")),
		validation.Field(&m.PhoneNumber,
			validation.Required.Error("phone number is required"),
			validation.By(ValidatePhone),
		),
	)
}

// type ValidateAdminPhone struct {
// 	AdminPhoneNumber string
// }

// func (c ValidateAdminPhone) Validate() error {
// 	return validation.ValidateStruct(&c,
// 		validation.Field(&c.AdminPhoneNumber,
// 			validation.Required.Error("admin phone number is required"),
// 			validation.By(ValidatePhone),
// 		),
// 	)
// }
