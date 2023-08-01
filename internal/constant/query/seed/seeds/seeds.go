package seeds

import (
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/query/seed/seed"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v4/pgxpool"

	"github.com/shopspring/decimal"
)

func All() []seed.Seed {
	businessID := uuid.New()
	branchID := uuid.New()
	serviceID := uuid.New()
	CurrencyID := uuid.New()

	return []seed.Seed{
		{
			// Seed business
			Name: "Create Business",
			Run: func(c *pgxpool.Pool) error {
				return CreateBusiness(c, &dto.Business{
					ID:              businessID,
					Name:            "Ride",
					Email:           "test@ride.com",
					PhoneNumber:     "0909090909",
					Address:         "Bole, Addis Ababa, Ethiopia",
					BusinessName:    "Ride Taxi hailing",
					LicenseDocument: "ride.jpg",
					LicenseNumber:   "ride.jpg",
					TINNumber:       "ride.jpg",
					Secret:          "12345",
					Logo:            "ride.jpg",
					UnitAmount:      decimal.NewFromInt(100),
					Recurring:       "YES",
					Detail:          "test business",
					ReturnURL:       "ride.com",
					CallbackURL:     "ride.com",
					Commission:      "10 percent",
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
					BusinessID:         businessID,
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
				return CreateProducts(c, &dto.Products{
					ID:          serviceID,
					Name:        "Sewasew Multimedia",
					BranchID:    branchID,
					BusinessID:  businessID,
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
					BusinessID:  businessID,
					FullName:    "abebe kebede",
					PhoneNumber: "0909090909",
					Email:       "abebe@gmail.com",
					Status:      dto.StatusActive,
				})

			},
		},
	}
}
