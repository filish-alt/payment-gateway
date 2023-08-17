package seeds

import (
	"time"

	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/query/seed/seed"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v4/pgxpool"
	"github.com/shopspring/decimal"
)

func All() []seed.Seed {
	merchantID := uuid.New()
	branchID := uuid.New()
	serviceID := uuid.New()
	CurrencyID := uuid.New()

	return []seed.Seed{
		{
			// Seed merchant
			Name: "Create Merchant",
			Run: func(c *pgxpool.Pool) error {
				return CreateMerchant(c, &dto.Merchant{
					ID:              merchantID,
					Name:            "Ride",
					Email:           "test@ride.com",
					PhoneNumber:     "0909090909",
					Address:         "Bole, Addis Ababa, Ethiopia",
					MerchantName:    "Ride Taxi hailing",
					LicenseDocument: "ride.jpg",
					LicenseNumber:   "ride.jpg",
					TINNumber:       "ride.jpg",
					Secret:          "12345",
					Logo:            "ride.jpg",
					Recurring:       "YES",
					Detail:          "test merchant",
					ReturnURL:       "ride.com",
					CallbackURL:     "ride.com",
					Status:          dto.StatusActive,
				})

			},
		},
		{
			// Seed branch
			Name: "Create Branch",
			Run: func(c *pgxpool.Pool) error {
				return CreateBranch(c, &dto.Branch{
					ID:                 branchID,
					Name:               "HQ",
					MerchantID:         merchantID,
					MerchantBranchCode: "RIDE-HQ",
					Phone:              "0988889988",
					Address:            "ride.jpg",
					Status:             dto.StatusActive,
					Email:              "hq@ride.com",
					Website:            "ride.com",
					IsDefault:          dto.StatusBoolYes,
				})

			},
		},

		{
			// Seed services
			Name: "Create Service",
			Run: func(c *pgxpool.Pool) error {
				return CreateProducts(c, &dto.Product{
					ID:          serviceID,
					Name:        "Sewasew Multimedia",
					BranchID:    branchID,
					MerchantID:  merchantID,
					Description: "test service",
					Status:      dto.StatusBoolYes,
				})

			},
		},

		{
			// Seed currency
			Name: "Create Currency",
			Run: func(c *pgxpool.Pool) error {
				return CreateCurrency(c, &dto.Currency{
					ID:     CurrencyID,
					Name:   "Ethiopian Birr",
					Code:   "ETB",
					Status: dto.StatusActive,
				})

			},
		},

		{
			// Seed price
			Name: "Create Price",
			Run: func(c *pgxpool.Pool) error {
				return CreatePrice(c, &dto.Price{
					Name:           "Weekly Subscription",
					CurrencyID:     CurrencyID,
					ProductID:      serviceID,
					Description:    "sewasew multimedia weekly subscription",
					Expiration:     time.Now().AddDate(1, 1, 30),
					RecurringCycle: 10,
					Amount:         decimal.NewFromInt(10),
					Status:         dto.StatusActive,
					Frequency:      dto.Frequency(dto.FrequencyMonthly),
				})

			},
		},
		{
			// Seed customer
			Name: "Create Customer",
			Run: func(c *pgxpool.Pool) error {
				return CreateCustomer(c, &dto.Customer{
					MerchantID:  merchantID,
					FullName:    "abebe kebede",
					PhoneNumber: "0909090909",
					Email:       "abebe@gmail.com",
					Status:      dto.StatusActive,
				})

			},
		},
		{
			// Seed customer
			Name: "Create payment method enat bank",
			Run: func(c *pgxpool.Pool) error {
				return CreatePaymentMethod(c, &dto.PaymentMethod{
					Label:            "ENAT_BANK",
					Name:             "ENAT_BANK",
					Status:           dto.StatusActive,
					Logo:             "enat.logo",
					WebSupport:       dto.StatusBoolYes,
					BillSupport:      dto.StatusBoolYes,
					RecurringSupport: dto.StatusBoolYes,
					PayoutSupport:    dto.StatusBoolYes,
				})

			},
		},
	}
}
