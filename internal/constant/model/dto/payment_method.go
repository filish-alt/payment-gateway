package dto

import (
	"paymentgateway/internal/constant"
	"time"

	"github.com/google/uuid"
)

type PaymentMethod struct {
	ID                       uuid.UUID                `json:"id"`
	Label                    string                   `json:"label"`
	Name                     constant.PaymentProvider `json:"name"`
	Logo                     string                   `json:"logo"`
	Status                   constant.Status          `json:"status"`
	WebSupport               constant.StatusBool      `json:"web_support"`
	BillSupport              constant.StatusBool      `json:"bill_support"`
	RecurringSupport         constant.StatusBool      `json:"recurring_support"`
	RequirePaymentInitiation constant.StatusBool      `json:"require_payment_initiation"`
	PayoutSupport            constant.StatusBool      `json:"payout_support"`
	RequireAccount           constant.StatusBool      `json:"require_account"`
	UpdatedAt                time.Time                `json:"updated_at"`
	CreatedAt                time.Time                `json:"created_at"`
}
