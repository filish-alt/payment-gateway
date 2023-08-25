package domain

import (
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"
	"paymentgateway/internal/storage/customer"
	"paymentgateway/internal/storage/merchant"
	"paymentgateway/internal/storage/mpesa"
	paymentintent "paymentgateway/internal/storage/payment_intent"
	paymentmethod "paymentgateway/internal/storage/payment_method"
	price "paymentgateway/internal/storage/price"
	usersubsctription "paymentgateway/internal/storage/user_subsctription"
	zemenbank "paymentgateway/internal/storage/zemen_bank"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type PersistenceLayer struct {
	userSubscription storage.UserSubscription
	price            storage.Price
	customer         storage.Customer
	mpesa            storage.MPesa
	PaymentIntent    storage.PaymentIntent
	paymentMethod    storage.PaymentMethod
	merchant         storage.Merchant
	zemenbank        storage.ZemenBank
}

func InitPersistence(db persistencedb.PersistenceDB, log logit.Logger) PersistenceLayer {
	return PersistenceLayer{
		userSubscription: usersubsctription.InitUserSubscription(db,
			log.Named("user-subscription-persistence")),
		price:    price.InitPrice(db, log.Named("price-persistence")),
		customer: customer.InitCustomer(db, log.Named("customer-persistence")),
		mpesa:    mpesa.Init(log.Named("mpesa-persistence"), db),
		paymentMethod: paymentmethod.InitPaymentMethod(db,
			log.Named("payment-method-persistence")),
		PaymentIntent: paymentintent.InitPaymentIntent(db,
			log.Named("payment-intent-persistence")),
		merchant:  merchant.Init(log.Named("merchant-persistence"), db),
		zemenbank: zemenbank.Init(log.Named("zemen-bank-persistence"), db),
	}
}
