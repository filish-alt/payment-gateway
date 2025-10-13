package domain

import (
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"
	"paymentgateway/internal/storage/account"
	"paymentgateway/internal/storage/activitylog"
	billShare "paymentgateway/internal/storage/bill_share"
	"paymentgateway/internal/storage/callbacks"
	"paymentgateway/internal/storage/config"
	"paymentgateway/internal/storage/cron"
	"paymentgateway/internal/storage/currency"
	"paymentgateway/internal/storage/customer"
	"paymentgateway/internal/storage/discount"
	"paymentgateway/internal/storage/merchant"
	paymentprovider "paymentgateway/internal/storage/paymentProvider"
	paymentintent "paymentgateway/internal/storage/payment_intent"
	paymentmethod "paymentgateway/internal/storage/payment_method"
	paymentrequest "paymentgateway/internal/storage/payment_request"
	paymentlink "paymentgateway/internal/storage/paymentlink"
	"paymentgateway/internal/storage/payout"
	price "paymentgateway/internal/storage/price"
	"paymentgateway/internal/storage/product"
	"paymentgateway/internal/storage/transfer"
	usersubsctription "paymentgateway/internal/storage/user_subsctription"
	"paymentgateway/internal/storage/users"
	"paymentgateway/internal/storage/wallet"
	zemenbank "paymentgateway/internal/storage/zemen_bank"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type PersistenceLayer struct {
	UserSubscription storage.UserSubscription
	price            storage.Price
	customer         storage.Customer
	PaymentIntent    storage.PaymentIntent
	PaymentMethod    storage.PaymentMethod
	merchant         storage.Merchant
	product          storage.Product
	currency         storage.Currency
	cron             storage.Cron
	zemenbank        storage.ZemenBank
	Callback         storage.CallBack
	payOut           storage.PayOut
	Users            storage.Users
	Discount         storage.Discount
	transfer         storage.Transfer
	config           storage.Config
	paymentProvider  storage.PaymentProvider
	accounts         storage.Accounts
	wallet           storage.Wallet
	activityLog      storage.ActivityLog
	paymentLink      storage.PaymentLink
	billShare        storage.BillShare
	paymentRequest   storage.PaymentRequest
}

func InitPersistence(db persistencedb.PersistenceDB, log logit.Logger) PersistenceLayer {
	return PersistenceLayer{
		UserSubscription: usersubsctription.InitUserSubscription(db,
			log.Named("user-subscription-persistence")),
		price:    price.InitPrice(db, log.Named("price-persistence")),
		customer: customer.InitCustomer(db, log.Named("customer-persistence")),
		PaymentMethod: paymentmethod.InitPaymentMethod(db,
			log.Named("payment-method-persistence")),
		PaymentIntent: paymentintent.InitPaymentIntent(db,
			log.Named("payment-intent-persistence")),
		merchant: merchant.InitMerchant(db,
			log.Named("merchant-persistence")),
		product:         product.Init(log.Named("product-persistence"), db),
		currency:        currency.Init(db, log.Named("currency-persistence")),
		cron:            cron.Init(log.Named("cron-persistence"), db),
		zemenbank:       zemenbank.Init(log.Named("zemen-bank-persistence"), db),
		Callback:        callbacks.Init(db, log.Named("call-back-persistence")),
		payOut:          payout.Init(db, log.Named("payout-persistence")),
		Users:           users.InitUsers(log.Named("users-persistence"), db),
		Discount:        discount.INIT(db, log.Named("discount-persistence")),
		transfer:        transfer.Init(db, log.Named("transfer-persistence")),
		config:          config.Init(db, log.Named("config-persistence")),
		paymentProvider: paymentprovider.Init(db, log.Named("payment-provide-persistence")),
		accounts:        account.NewAccount(db, log.Named("account-persistence")),
		wallet:          wallet.NewWallet(db, log.Named("wallet-persistence")),
		activityLog:     activitylog.Init(db, log.Named("activity-log-persistence")),
		paymentLink:     paymentlink.Init(db, log.Named("payment-link")),
		billShare:       billShare.Init(db, log.Named("bill-sharing-persistence")),
		paymentRequest:  paymentrequest.Init(db, log.Named("payment-request-persistence")),
	}
}
