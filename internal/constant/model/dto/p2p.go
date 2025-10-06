package dto

import (
	"fmt"
	"paymentgateway/internal/constant"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type BillShareParticipantStatus string

const (
	BillShareParticipantStatusPENDING    BillShareParticipantStatus = "PENDING"
	BillShareParticipantStatusPAID       BillShareParticipantStatus = "PAID"
	BillShareParticipantStatusDECLINED   BillShareParticipantStatus = "DECLINED"
	BillShareParticipantStatusPROCESSING BillShareParticipantStatus = "PROCESSING"
)

// BillShareParticipant represents a friend who will participate in the shared bill
type BillShareParticipant struct {
	ID             uuid.UUID                  `json:"id,omitempty"`
	ShareID        uuid.UUID                  `json:"share_id,omitempty"`
	UserID         string                     `json:"user_id"`
	PhoneNumber    string                     `json:"phone_number,omitempty"`
	Email          string                     `json:"email,omitempty"`
	FirstName      string                     `json:"first_name,omitempty"`
	LastName       string                     `json:"last_name,omitempty"`
	MiddleName     string                     `json:"middle_name,omitempty"`
	Gender         string                     `json:"gender,omitempty"`
	ProfilePicture string                     `json:"profile_picture,omitempty"`
	Amount         decimal.Decimal            `json:"amount"`
	Status         BillShareParticipantStatus `json:"status,omitempty"`
	PaidAt         *time.Time                 `json:"paid_at,omitempty"`
	CreatedAt      time.Time                  `json:"created_at,omitempty"`
	UpdatedAt      time.Time                  `json:"updated_at,omitempty"`
}

// BillShare represents the main shared bill entity
type BillShare struct {
	ID              uuid.UUID              `json:"id,omitempty"`
	PayerID         string                 `json:"payer_id,omitempty"`
	Note            string                 `json:"note,omitempty"`
	PaymentIntentID uuid.UUID              `json:"payment_intent_id,omitempty"`
	ShareType       BillShareType          `json:"share_type"`
	Status          BillShareStatus        `json:"status,omitempty"`
	CreatedAt       time.Time              `json:"created_at,omitempty"`
	UpdatedAt       time.Time              `json:"updated_at,omitempty"`
	Participants    []BillShareParticipant `json:"participants,omitempty"`
}

// BillShareRequest represents a bill share request from participant's perspective
type BillShareRequest struct {
	ID              uuid.UUID       `json:"id"`
	PayerID         string          `json:"payer_id"`
	Note            string          `json:"note,omitempty"`
	PaymentIntentID uuid.UUID       `json:"payment_intent_id,omitempty"`
	ShareType       BillShareType   `json:"share_type"`
	Status          BillShareStatus `json:"status"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
	// Participant's specific details (only their own participation)
	ParticipantAmount decimal.Decimal `json:"participant_amount"` // Amount they need to pay
	ParticipantStatus constant.Status `json:"participant_status"` // Their payment status
	ParticipantPaidAt *time.Time      `json:"participant_paid_at,omitempty"`
	// Payer information for display
	PayerFirstName      string `json:"payer_first_name,omitempty"`
	PayerLastName       string `json:"payer_last_name,omitempty"`
	PayerMiddleName     string `json:"payer_middle_name,omitempty"`
	PayerPhone          string `json:"payer_phone,omitempty"`
	PayerEmail          string `json:"payer_email,omitempty"`
	PayerProfilePicture string `json:"payer_profile_picture,omitempty"`
}

// CreateBillShare request for creating a new shared bill
type CreateBillShare struct {
	Note            string                       `json:"note,omitempty"`
	PaymentIntentID uuid.UUID                    `json:"payment_intent_id,omitempty"`
	ShareType       BillShareType                `json:"share_type"`
	Participants    []CreateBillShareParticipant `json:"participants"`
}

func (c CreateBillShare) Validate(payer UserDetail) error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.ShareType, validation.Required.Error("share type is required"),
			validation.In(BillShareTypeEqual, BillShareTypeCustom).Error("share type must be EQUAL or CUSTOM")),
		validation.Field(&c.Participants, validation.Required.Error("participants are required"),
			validation.Length(1, 20).Error("must have between 1 and 20 participants"),
			validation.Each(validation.By(func(value interface{}) error {
				participant, ok := value.(CreateBillShareParticipant)
				if !ok {
					return fmt.Errorf("invalid participant data")
				}

				if participant.UserID == payer.SsoID {
					return fmt.Errorf("payer cannot be a participant")
				}

				return validation.ValidateStruct(&participant,
					validation.Field(&participant.UserID, validation.Required.Error("user sso id is required")),
					validation.Field(&participant.Amount,
						validation.When(c.ShareType == BillShareTypeCustom,
							validation.By(ValidateDecimalMin(decimal.NewFromFloat(0.01),
								"amount must be greater than 0"),
							),
						),
						validation.When(c.ShareType == BillShareTypeEqual,
							validation.By(func(value interface{}) error {
								val, ok := value.(decimal.Decimal)
								if !ok {
									return fmt.Errorf("value must be a Decimal type: %T", value)
								}

								if !val.Equal(decimal.Zero) {
									return fmt.Errorf("amount should not be set for equal share type")
								}

								return nil
							}),
						),
					),
				)
			})),
		),
		validation.Field(&c.PaymentIntentID, validation.Required.Error("payment intent id is required"),
			validation.By(func(value interface{}) error {
				paymentIntentID, ok := value.(uuid.UUID)
				if !ok {
					return fmt.Errorf("payment intent id must be uuid")
				}

				if paymentIntentID == uuid.Nil {
					return fmt.Errorf("payment intent id must be valid uuid")
				}

				return nil
			})),
	)
}

// CreateBillShareParticipant represents a participant when creating a shared bill
type CreateBillShareParticipant struct {
	UserID string          `json:"user_id,omitempty"`
	Amount decimal.Decimal `json:"amount,omitempty"`
}

// PayBillShare request for a participant to pay their share
type PayBillShare struct {
	Note      string `json:"note,omitempty"`
	ReturnURL string `json:"return_url,omitempty"`
}

func (p PayBillShare) Validate() error {
	return validation.ValidateStruct(&p,
		validation.Field(&p.ReturnURL,
			validation.Required.Error("return url is required"),
			is.URL.Error("invalid return url provided"),
		),
	)
}

// UpdateBillShare request for updating a shared bill
type UpdateBillShareParticipant struct {
	Reason string                     `json:"reason,omitempty"`
	Status BillShareParticipantStatus `json:"status,omitempty"`
}

type UpdateBillShare struct {
	Note   string          `json:"note,omitempty"`
	Status BillShareStatus `json:"status,omitempty"`
}

func (u UpdateBillShare) Validate() error {
	return validation.ValidateStruct(&u,
		validation.Field(&u.Status, validation.When(u.Status != "",
			validation.In(
				BillShareStatusActive, BillShareStatusCompleted, BillShareStatusCanceled).
				Error("status must be ACTIVE, COMPLETED, or CANCELED"))),
	)
}

// BillShareType enum
type BillShareType string

const (
	BillShareTypeEqual  BillShareType = "EQUAL"
	BillShareTypeCustom BillShareType = "CUSTOM"
)

// BillShareStatus enum
type BillShareStatus string

const (
	BillShareStatusActive    BillShareStatus = "ACTIVE"
	BillShareStatusCompleted BillShareStatus = "COMPLETED"
	BillShareStatusCanceled  BillShareStatus = "CANCELED"
)

// CreateMoneyRequest represents a request to create a money request
type CreateMoneyRequest struct {
	FromUserID string          `json:"from_user_id,omitempty"` // User who will pay (recipient of the request)
	Amount     decimal.Decimal `json:"amount,omitempty"`
	Note       string          `json:"note,omitempty"` // Optional personal note
	ReturnURL  string          `json:"return_url,omitempty"`
}

func (c CreateMoneyRequest) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.FromUserID, validation.Required.Error("from user id is required")),
		validation.Field(&c.Amount, validation.Required.Error("amount is required"),
			validation.By(ValidateDecimalMin(decimal.NewFromFloat(0.01),
				"amount must be greater than 0"))),
		validation.Field(&c.ReturnURL,
			validation.Required.Error("return url is required"),
			is.URL.Error("invalid return url provided"),
		),
	)
}

// MoneyRequest represents a money request between users
type MoneyRequest struct {
	ID          uuid.UUID       `json:"id"`
	RequesterID string          `json:"requester_id"` // User requesting the money
	FromUserID  string          `json:"from_user_id"` // User who will pay the money
	Amount      decimal.Decimal `json:"amount"`
	Note        string          `json:"note,omitempty"`
	Status      constant.Status `json:"status"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
	// User details for display purposes
	Requester *UserInfo `json:"requester,omitempty"` // Person requesting money
	FromUser  *UserInfo `json:"from_user,omitempty"` // Person who will pay
}

type MoneyRequestUserType string

const (
	Requester MoneyRequestUserType = "Requester"
	FromUser  MoneyRequestUserType = "FromUser"
)

// ListMoneyRequestsQuery represents query parameters for listing money requests
type ListMoneyRequestsQuery struct {
	Status    constant.Status      `form:"status,omitempty" json:"status,omitempty"`
	UserType  MoneyRequestUserType `form:"user_type,omitempty" json:"user_type,omitempty"`
	Limit     int                  `form:"limit,omitempty" json:"limit,omitempty"`
	Offset    int                  `form:"offset,omitempty" json:"offset,omitempty"`
	StartDate time.Time            `form:"start_date,omitempty" json:"start_date,omitempty"`
	EndDate   time.Time            `form:"end_date,omitempty" json:"end_date,omitempty"`
}

// DeclineMoneyRequest represents declining a money request
type DeclineMoneyRequest struct {
	Reason string `json:"reason,omitempty"` // Reason for declining
}

// InitUserP2PPayment represents a direct payment from one user to another
type InitUserP2PPayment struct {
	RecipientUserID string          `json:"recipient_user_id,omitempty"`
	Amount          decimal.Decimal `json:"amount,omitempty"`
	ReturnURL       string          `json:"return_url,omitempty"`
	Description     string          `json:"description,omitempty"`
}

func (c InitUserP2PPayment) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.RecipientUserID, validation.Required.Error("recipient user id is required")),
		validation.Field(&c.Amount, validation.Required.Error("amount is required"),
			validation.By(ValidateDecimalMin(decimal.NewFromFloat(0.01),
				"amount must be greater than 0"))),
		validation.Field(&c.ReturnURL,
			validation.When(c.ReturnURL != "", is.URL.Error("invalid return url provided"))),
	)
}
