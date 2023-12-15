package seeds

import (
	"time"

	"paymentgateway/internal/constant"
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
					Status:          constant.StatusActive,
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
					Status:             constant.StatusActive,
					Email:              "hq@ride.com",
					Website:            "ride.com",
					IsDefault:          constant.StatusBoolYes,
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
					Status:      constant.StatusActive,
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
					Status: constant.StatusActive,
				})

			},
		},

		{
			// Seed price
			Name: "Create Price",
			Run: func(c *pgxpool.Pool) error {
				return CreatePrice(c, &dto.Price{
					Name:              "Weekly Subscription",
					CurrencyID:        CurrencyID,
					ProductID:         serviceID,
					Description:       "sewasew multimedia weekly subscription",
					Expiration:        time.Now().AddDate(1, 1, 30),
					RecurringCycle:    10,
					Amount:            decimal.NewFromInt(10),
					Status:            constant.StatusActive,
					Frequency:         constant.Frequency(constant.FrequencyWeekly),
					FrequencyInterval: 1,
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
					Status:      constant.StatusActive,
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
					Status:           constant.StatusActive,
					Logo:             "enat.logo",
					WebSupport:       constant.StatusBoolYes,
					BillSupport:      constant.StatusBoolYes,
					RecurringSupport: constant.StatusBoolYes,
					PayoutSupport:    constant.StatusBoolYes,
				})

			},
		},
		{
			// Seed Config
			Name: "Create Config",
			Run: func(c *pgxpool.Pool) error {
				return AddConfig(c, &dto.CreateConfig{
					MaxPayout:  decimal.NewFromInt(10000),
					MinPayout:  decimal.NewFromInt(100),
					Tax:        decimal.NewFromInt(15),
					Vat:        decimal.NewFromInt(15),
					ServiceFee: decimal.NewFromInt(15),
				})

			},
		},
	}
}
