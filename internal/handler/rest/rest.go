package rest

import (
	"github.com/gin-gonic/gin"
)

type UserSubscription interface {
	CreateUserSubscription(ctx *gin.Context)
	EnatbankCallBackNotification(c *gin.Context)
	CheckoutSubscription(ctx *gin.Context)
	GetUserSubscription(ctx *gin.Context)
	TeleDDMCreateCallback(c *gin.Context)
	TeleDDMInitTransCallback(c *gin.Context)
	CancelUserSubscription(c *gin.Context)
	TeleDDMCancelSubscriptionCallback(ctx *gin.Context)
	TeleDDMQueryCallback(ctx *gin.Context)
	GetListOfUserSubscriptions(c *gin.Context)
	GetListOfCustomerSubscriptions(c *gin.Context)
	AirtimeSubscription(c *gin.Context)
	CreateInAppSubscription(c *gin.Context)
}
type Auth interface {
	Token(ctx *gin.Context)
	SetPin(c *gin.Context)
	ForgetPin(c *gin.Context)
	VerifyPin(c *gin.Context)
	ResetPin(c *gin.Context)
	ConfirmResetPin(c *gin.Context)
	GetUserSecurityStatus(c *gin.Context)
	BeginBiometricRegistration(c *gin.Context)
	FinishBiometricRegistration(c *gin.Context)
	BeginBiometricAuthentication(c *gin.Context)
	FinishBiometricAuthentication(c *gin.Context)
}
type MPesa interface {
}

type PriceConfig interface {
	CreatePriceConfig(ctx *gin.Context)
	DeletePriceConfig(c *gin.Context)
	UpdatePriceConfig(c *gin.Context)
}
type Merchant interface {
	CreateMerchant(ctx *gin.Context)
	GetListOfMerchants(ctx *gin.Context)
	UpdateMerchantDetails(ctx *gin.Context)
	GetMerchant(c *gin.Context)
	GetMerchantByCode(c *gin.Context)
	AddMerchantBankAccountAccount(ctx *gin.Context)
	UpdateMerchantBankAccount(c *gin.Context)
	MerchantSelfRegister(c *gin.Context)
	AssignAdminRole(ctx *gin.Context)
	CreatePartnerMerchant(c *gin.Context)
	ApprovePartnership(c *gin.Context)
	GenerateMerchantKey(c *gin.Context)
	GetMerchantByTinNumber(c *gin.Context)
	GenerateMerchantPaymentKey(c *gin.Context)
	RevokeMerchantKey(c *gin.Context)
	GetMerchantKeysList(c *gin.Context)
	GetMerchantPaymentKeysList(c *gin.Context)
	DeleteMerchantKey(c *gin.Context)
	DeleteMerchantPaymentKey(c *gin.Context)
}
type Product interface {
	CreateProduct(ctx *gin.Context)
	GetAllProducts(ctx *gin.Context)
	GetProductByID(c *gin.Context)
	GetProductPricesList(c *gin.Context)
	UpdateProduct(c *gin.Context)
	DeleteProduct(ctx *gin.Context)
	ListSubscriptionPlans(c *gin.Context)
}
type PaymentMethod interface {
	GetAllPaymentMethods(ctx *gin.Context)
}
type PaymentLink interface {
	CreatePaymentLink(ctx *gin.Context)
	GetPaymentLinkByID(ctx *gin.Context)
	GetPaymentLinksByMerchant(ctx *gin.Context)
	UpdatePaymentLink(ctx *gin.Context)
	GetPaymentLinkByShortCode(ctx *gin.Context)
	InitiatePaymentFromLink(ctx *gin.Context)
}
type ZemenBank interface {
	Query(ctx *gin.Context)
	Confirm(ctx *gin.Context)
}
type Customer interface {
	GetAllCustomers(ctx *gin.Context)
	GetIncomingCustomerMetrics(ctx *gin.Context)
	GetActiveSubscribersMetrics(c *gin.Context)
	GetTopSpendingCustomers(c *gin.Context)
	GetCustomerTransactionsListFromAccounting(c *gin.Context)
}
type Currency interface {
	GetAllCurrencies(ctx *gin.Context)
}

type PayOut interface {
	PayoutCallBack(c *gin.Context)
}
type Discount interface {
	CreateDiscount(ctx *gin.Context)
	GetDiscountListByCodes(ctx *gin.Context)
	GetDiscountCodesList(ctx *gin.Context)
	ValidateDiscount(ctx *gin.Context)
	DiscountCodeExists(ctx *gin.Context)
	GetDiscountByID(ctx *gin.Context)
	UpdateDiscount(ctx *gin.Context)
}
type Role interface {
	CreateRole(ctx *gin.Context)
	ListRoles(c *gin.Context)
	UpdateRole(ctx *gin.Context)
	GetRole(c *gin.Context)
	DeleteRole(c *gin.Context)
}
type User interface {
	AssignRole(ctx *gin.Context)
	RevokeRole(ctx *gin.Context)
	GetUsers(ctx *gin.Context)
	GetUserByPhone(ctx *gin.Context)
	InviteUser(c *gin.Context)
}

type Permission interface {
	GetAllPermissions(ctx *gin.Context)
	ListDomainPermissions(c *gin.Context)
	GetUserPermissionsWithinTenant(ctx *gin.Context)
}

type PaymentIntent interface {
	InitPaymentIntent(ctx *gin.Context)
	// User-initiated payment for a specific merchant
	InitPaymentIntentForUser(ctx *gin.Context)
	EnatBankWebPaymentNotification(c *gin.Context)
	GetPaymentIntentDetailByID(ctx *gin.Context)
	ConfirmPaymentIntent(c *gin.Context)
	GetPaymentList(ctx *gin.Context)
	ListPaymentIntentsWithDetails(c *gin.Context)
	TelebirrWebPaymentNotification(c *gin.Context)
	ValidateCustomer(c *gin.Context)
	MpesaValidate(ctx *gin.Context)
	MpesaConfirm(ctx *gin.Context)
	MpesaCallback(ctx *gin.Context)
	EnatbankCallBackNotification(c *gin.Context)
	GetTransactionSummary(c *gin.Context)
	GetPaymentTypeSummaryByMerchant(c *gin.Context)
	GetSplitDashboard(c *gin.Context)
	CallBack(c *gin.Context)
	Deposit(c *gin.Context)
	AwashbankCallBackNotification(c *gin.Context)
	USSDPushCallbackNotification(c *gin.Context)
	ListPaymentIntentsWithDetailsMerchant(c *gin.Context)
}

type Asset interface {
	UploadAsset(ctx *gin.Context)
}

type Transfer interface {
	CreateTransfer(ctx *gin.Context)
	ConfirmTransfer(ctx *gin.Context)
	PayoutCallBack(c *gin.Context)
}

type Config interface {
	AddConfig(ctx *gin.Context)
	GetConfigs(ctx *gin.Context)
}
type PaymentProvider interface {
	CreatePaymentProvider(c *gin.Context)
}
type Biller interface {
	GenerateBillerToken(c *gin.Context)
	CBEMobileQuery(c *gin.Context)
	CBEMobilePayment(c *gin.Context)
}
type Account interface {
	GetAccountDetails(c *gin.Context)
	GetTransactionsList(c *gin.Context)
}

type Wallet interface {
	CreateGigWallet(ctx *gin.Context)
	GetWallet(c *gin.Context)
	GetMerchantWallets(c *gin.Context)
	DeleteMerchantWallets(c *gin.Context)
	UpdateWallet(c *gin.Context)
	CreateQRCode(c *gin.Context)
	ProcessQRCode(c *gin.Context)
	GetQRCodeDetail(c *gin.Context)
	QRPayment(c *gin.Context)
	DeleteQRCode(c *gin.Context)
	ValidateDiscountRedemption(c *gin.Context)
	TransferBalance(c *gin.Context)
	UpdateQRCode(c *gin.Context)
}
type ActivityLog interface {
	GetActivityLogList(c *gin.Context)
}

type Callback interface {
	TriggerCallback(c *gin.Context)
	GetCallbackList(c *gin.Context)
	GetCallbackHistoryList(c *gin.Context)
}

type BillShare interface {
	// Bill sharing functionality
	CreateBillShare(c *gin.Context)
	GetBillShare(c *gin.Context)
	UpdateBillShare(c *gin.Context)
	DeleteBillShare(c *gin.Context)
	PayBillShare(c *gin.Context)
	ListPayerBillShares(c *gin.Context)
	GetUserBillShareRequests(c *gin.Context)
	CancelBillShare(c *gin.Context)
	DeclineBillShareRequest(c *gin.Context)

	// Direct P2P payment functionality
	InitiateUserP2PPayment(c *gin.Context)
}

type EphemeralQR interface {
	GenerateEphemeralQR(c *gin.Context)
	ProcessEphemeralQRPayment(c *gin.Context)
	ScanEphemeralQR(c *gin.Context)
}

type UserEphemeralQR interface {
	GenerateUserEphemeralQR(c *gin.Context)
	ProcessUserEphemeralQRPayment(c *gin.Context)
	ScanUserEphemeralQR(c *gin.Context)
}

type PaymentRequest interface {
	// Core payment request operations
	CreatePaymentRequest(c *gin.Context)
	GetPaymentRequest(c *gin.Context)
	AcceptPaymentRequest(c *gin.Context)
	DeclinePaymentRequest(c *gin.Context)
	CancelPaymentRequest(c *gin.Context)
	ListPaymentRequests(c *gin.Context)
}
