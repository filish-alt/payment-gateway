package module

import (
	"context"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/dto/BankIntegration/airtime"
	"paymentgateway/internal/constant/model/dto/BankIntegration/awash"
	"paymentgateway/internal/constant/model/dto/BankIntegration/cbemobile"
	zemenbankDto "paymentgateway/internal/constant/model/dto/BankIntegration/zemen_bank"

	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"paymentgateway/internal/constant/model/response"

	mp "dev.azure.com/2f-capital/testproject/merchantportalclient.git"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/google/uuid"
)

type UserSubscription interface {
	CreateUserSubscription(
		ctx context.Context,
		merchantID uuid.UUID,
		param dto.CreateUserSubscription) (*dto.UserSubscription, error)
	ConfirmCallBack(ctx context.Context,
		param enatbank.SubscriptionConfirmationResponse) (*enatbank.EBSubscriptionConfirmationForSystem, error)
	CheckoutSubscription(ctx context.Context,
		id string, param dto.CheckoutSubscription) (*dto.SubscriptionProcessResponse, error)
	GetUserSubscription(ctx context.Context, id string) (*dto.UserSubscriptionResponse, error)
	ConfirmCreateDDMCallback(ctx context.Context, cDDM telebirr.Result) error
	ConfirmInitTransDDMCallback(ctx context.Context, res *telebirr.InitTransactionResult) error
	InitiateRecurringPayment(ctx context.Context)
	ConfirmCancelDDMCallback(ctx context.Context, req telebirr.Result) error
	ConfirmQueryDDMCallBack(ctx context.Context, req telebirr.DDMQueryResult) error
	CancelSubscription(ctx context.Context,
		req dto.CancelUserSubscriptions,
		mID string,
		id string,
		domain string,
	) (*dto.UserSubscriptionDetail, error)
	GetListOfUserSubscriptions(ctx context.Context,
		param pagewave.PgnFltQueryParams) ([]dto.UserSubscriptionList, *response.MetaData, error)
	ConfirmUserSubscriptionPaymentCallBack(
		ctx context.Context,
		sc dto.SubscriptionPaymentConfirmation,
		providerConfig any,
		custom bool) (*dto.PaymentIntent, error)
	CancelUserSubscriptionWithStatusCancelling(ctx context.Context)
	InitiateRecurringCancellSubscription(ctx context.Context)
	WritePaymentVerification(ctx context.Context, response []byte)
	ExpireSubscription(ctx context.Context)
	CleanUpExpiredMandates(ctx context.Context)
	AirtimeDataSync(ctx context.Context, req airtime.Envelope) error
	AirtimeRecurringFirstPayment(ctx context.Context)
	ValidateAutomaticSubscriptionDiscount(ctx context.Context,
		sub dto.UserSubscriptionDetail) (*dto.DiscountApplicationDetail, error)
}
type Auth interface {
	Token(ctx context.Context, tokenRequest *dto.SSOTokenRequest) (*dto.SSOTokenResponse, bool, error)
	SetPin(ctx context.Context, ssoID string, param dto.SetPinRequest) error
	ResetPin(ctx context.Context, ssoID string, param dto.ResetPinRequest) error
	ForgetPin(ctx context.Context, ssoID string, param dto.SetPinRequest) error
	ApproveResetPin(ctx context.Context, ssoID string, req dto.ConfirmResetPinRequest) error
	ClearUserSessions(ctx context.Context, ssoID string) error
	Close()
	GetUserSecurityStatus(ctx context.Context, ssoID string, clientInfo dto.ClientInfo) (*dto.UserSecurityStatus, error)
	IsUserLocked(ctx context.Context, ssoID string, lockType constant.LockType) (bool, *dto.LockData, error)
	UnlockUser(ctx context.Context, ssoID string, lockType constant.LockType) error
	ValidatePIN(ctx context.Context, ssoID string, pin string) error
	ValidateSession(ctx context.Context, ssoID string, clientInfo dto.ClientInfo) (*dto.SessionData, error)
	HandleSession(ctx context.Context, ssoID string, clientInfo dto.ClientInfo) (*dto.SessionData, error)
	BeginWebAuthnRegistration(ctx context.Context,
		ssoID string, clientInfo dto.ClientInfo) (*protocol.CredentialCreation, error)
	FinishWebAuthnRegistration(ctx context.Context, ssoID string,
		clientInfo dto.ClientInfo, param dto.FinishBiometricRegistration) (*dto.BiometricDevice, error)
	BeginWebAuthnAuthentication(ctx context.Context, ssoID string,
		clientInfo dto.ClientInfo) (*protocol.CredentialAssertion, error)
	FinishWebAuthnAuthentication(ctx context.Context, ssoID string,
		clientInfo dto.ClientInfo, param dto.FinishBiometricAuthentication) error
}

type Product interface {
	CreateProduct(ctx context.Context, id string, param dto.CreateProduct) (*dto.Product, error)
	GetAllProducts(ctx context.Context, param pagewave.PgnFltQueryParams) ([]dto.Product, *response.MetaData, error)
	GetProductByID(ctx context.Context,
		id, merchantID string) (*dto.Product, error)
	GetProductPricesList(ctx context.Context, param pagewave.PgnFltQueryParams,
		productID string) ([]dto.Price, *response.MetaData, error)
	UpdateProduct(ctx context.Context,
		merchantID, productID string, param dto.UpdateProduct) (*dto.Product, error)
	DeleteProduct(ctx context.Context, merchantID, productID string) (*dto.Product, error)
}

type PaymentLink interface {
	CreatePaymentLink(ctx context.Context, merchantID string,
		param dto.CreatePaymentLinkInput) (*dto.PaymentLink, error)
	GetPaymentLinkByID(ctx context.Context, linkID,
		merchantID string) (*dto.PaymentLink, error)
	GetPaymentLinkByShortCode(ctx context.Context,
		shortCode string) (*dto.PaymentLinkDetail, error)
	GetPaymentLinksByMerchant(ctx context.Context,
		merchantID string, param pagewave.PgnFltQueryParams) ([]dto.PaymentLink,
		*response.MetaData, error)
	UpdatePaymentLink(ctx context.Context, linkID,
		merchantID string, param dto.UpdatePaymentLink) (*dto.PaymentLink, error)
	InitiatePaymentFromLink(ctx context.Context,
		shortCode string, param dto.PaymentLinkCheckout) (*dto.PaymentIntent, error)
	ValidatePaymentLink(ctx context.Context,
		link *dto.PaymentLink) error
}
type PriceConfig interface {
	CreatePriceConfig(
		ctx context.Context,
		merchanID,
		productID string, req dto.CreatePriceConfigParams) (*dto.PriceConfig, error)
	DeletePriceConfig(ctx context.Context, merchantID, ID string) error
	UpdatePriceConfig(ctx context.Context,
		priceID string, param dto.UpdatePriceConfigParams) (*dto.Price, error)
}
type Merchant interface {
	CreateMerchant(ctx context.Context,
		param dto.Merchant, domain constant.Domain) (*dto.Merchant, error)
	UpdateMerchantDetails(ctx context.Context, merchantID string, param dto.UpdateMerchantParams) (*dto.Merchant, error)
	GetMerchantByID(ctx context.Context,
		mID1 string) (*dto.Merchant, error)
	GetMerchantByCode(ctx context.Context, code string) (*dto.Merchant, error)
	GetListOfMerchants(ctx context.Context,
		param pagewave.PgnFltQueryParams) ([]dto.Merchant, *response.MetaData, error)
	AddMerchantBankAccount(
		ctx context.Context,
		param dto.CreateBankAccount,
		mID string,
	) (*dto.MerchantBankAccount, error)
	UpdateMerchantBankAccount(
		ctx context.Context,
		id string,
		param dto.UpdateMerchantBankAccount, mID string) (*dto.MerchantBankAccount, error)
	AssignAdminRole(ctx context.Context, param opa.TenantUsersRole) error
	CreatePartnerMerchant(ctx context.Context, req dto.CreatePartnerMerchantParams,
		merchantID string, domain constant.Domain) (
		*dto.PartnerMerchant, error)
	ApprovePartnership(ctx context.Context, partnershipID, merchantID string) error
	GenerateMerchantKey(ctx context.Context, merchantID string) (*dto.Merchant, error)
	GetMerchantByTinNumber(ctx context.Context,
		tinNumber, merchantID string) (*dto.Merchant, error)
	GenerateMerchantPaymentKey(ctx context.Context,
		merchantID, paymentMethodID string) (*dto.MerchantPaymentKey, error)
	RevokeMerchantKey(ctx context.Context, merchantID string) error
	GetListOfMerchantKeys(ctx context.Context,
		merchantID string, param pagewave.PgnFltQueryParams) ([]dto.MerchantKey, *response.MetaData, error)
	GetListOfMerchantPaymentKeys(ctx context.Context,
		merchantID string, param pagewave.PgnFltQueryParams) ([]dto.MerchantPaymentKey, *response.MetaData, error)
	DeleteMerchantKey(ctx context.Context, merchantID, merchantKeyID string) (*dto.DeleteMerchantKeyConfirmation, error)
	DeleteMerchantPaymentKey(ctx context.Context,
		merchantID, merchantPaymentKeyID string) (*dto.DeleteMerchantKeyConfirmation, error)
}

type PaymentMethod interface {
	GetAllPaymentMethods(ctx context.Context,
		param pagewave.PgnFltQueryParams) ([]dto.PaymentMethod, *response.MetaData, error)
}
type Cron interface {
	AddCron(ctx context.Context, name string) error
	Lock(ctx context.Context, name string) (bool, error)
	Unlock(ctx context.Context, name string) error
}
type ZemenBank interface {
	Query(ctx context.Context, id string) (*zemenbankDto.Payment, error)
	Confirm(ctx context.Context, param zemenbankDto.PaymentConfirmation) (*zemenbankDto.Payment, error)
}
type Customer interface {
	GetAllCustomers(ctx context.Context,
		param pagewave.PgnFltQueryParams) ([]dto.CustomerList, *response.MetaData, error)
	GetActiveSubscribersMetrics(
		ctx context.Context,
		merchantID string,
		req dto.GetActiveSubscribersMetricsRequest,
	) (*dto.GetActiveSubscribersMetricsResponse, error)
	GetIncomingCustomerMetrics(
		ctx context.Context,
		merchantID string,
		req dto.GetIncomingCustomerMetricsRequest,
	) (*dto.GetIncomingCustomerMetricsResponse, error)
	GetTopSpendingCustomers(ctx context.Context, mID string,
		param dto.TopSpendingCustomersQueryParams) ([]dto.GetTopSpendingCustomersRow, *response.MetaData, error)
	GetCustomerTransactions(ctx context.Context,
		ssoID string, param pagewave.PgnFltQueryParams) ([]dto.GetCustomerTransactionsRow, *response.MetaData, error)
	ListAllTransactionsCustomer(ctx context.Context,
		param pagewave.PgnFltQueryParams, ssoID string) (*response.Response, error)
}
type Currency interface {
	GetAllCurrencies(ctx context.Context, param pagewave.PgnFltQueryParams) (*[]dto.Currency, *response.MetaData, error)
}
type PayOut interface {
	Payout(ctx context.Context)
	PayOutCallBack(ctx context.Context, req telebirr.InitTransactionResult) (*dto.PayOut, error)
}
type Discount interface {
	CreateDiscounts(ctx context.Context, mID string,
		req dto.CreateDiscountParams) (*dto.Discount, error)
	GetDiscountListByCodes(
		ctx context.Context,
		param pagewave.PgnFltQueryParams,
		discountCode string) ([]dto.DiscountList, *response.MetaData, error)
	GetDiscountCodesList(
		ctx context.Context,
		param pagewave.PgnFltQueryParams,
	) ([]dto.MerchantDiscount, *response.MetaData, error)
	ValidateDiscount(ctx context.Context, req dto.ValidateDiscount) (
		*dto.DiscountedSubscriptionDetail, error)
	GetDiscountByID(ctx context.Context, discountID,
		merchantID string) (*dto.DiscountList, error)
	UpdateDiscount(ctx context.Context, req dto.UpdateDiscountParams,
		discountID, merchantID string) (*dto.Discount, error)
	ValidateWebDiscount(ctx context.Context, req dto.ValidateDiscount) (
		*dto.DiscountedSubscriptionDetail, error)
	DiscountCodeExists(ctx context.Context, mID string,
		code string) (*dto.ValidateDiscountCodeResponse, error)
}
type Role interface {
	CreateRole(ctx context.Context, authParam opa.Request, role opa.CreateRole) (*opa.Role, error)
	List(ctx context.Context, authPram opa.Request, filter string) (*opa.RoleList, error)
	UpdateRole(ctx context.Context, authParam opa.Request, role opa.UpdateRole) error
	GetRole(ctx context.Context, authParam opa.Request, roleID string) (*opa.Role, error)
	Delete(ctx context.Context, authParam opa.Request, roleID string) error
}

type User interface {
	AssignRole(ctx context.Context, authParam opa.Request, role opa.AssignRole) error
	RevokeUserRole(ctx context.Context, authParam opa.Request, role opa.RevokeUserRole) error
	GetUsers(
		ctx context.Context,
		param pagewave.PgnFltQueryParams,
		mID string,
	) ([]dto.UserDetail, *response.MetaData, error)
	GetUserByPhone(ctx context.Context, phone string) (*dto.UserInfo, error)
	InviteUser(ctx context.Context, phone string, invitationType constant.InvitationType) error
}
type Permission interface {
	GetAllPermissions(ctx context.Context, authParam opa.Request) ([]opa.Permission, error)
	ListDomainPermissions(ctx context.Context) ([]dto.UserPermissions, error)
	GetUserPermissionsWithinTenant(ctx context.Context, userID, tenant string) ([]opa.Permission, error)
}

type PaymentIntent interface {
	InitPaymentIntent(ctx context.Context, merchantID string, param dto.InitPaymentIntent) (*dto.PaymentIntent, error)
	GetPaymentIntentDetailByID(
		ctx context.Context,
		paymentIntentID, merchantID string,
	) (*dto.PaymentIntentDetail, error)
	ConfirmPaymentIntent(ctx context.Context, paymentID string,
		param dto.ConfirmPaymentIntent) (*dto.PaymentProcessResponse, error)
	GetPaymentList(
		ctx context.Context,
		param pagewave.PgnFltQueryParams,
	) ([]dto.PaymentIntent, *response.MetaData, error)
	ListPaymentIntentsWithDetails(
		ctx context.Context,
		param pagewave.PgnFltQueryParams,
	) ([]dto.PaymentIntentWithDetails, *response.MetaData, error)
	TeleBirrWebNotification(ctx context.Context, payload telebirr.C2BNotification) error
	ValidateCustomer(ctx context.Context, paymentID string, param dto.ValidateCustomerConsent) error
	Validate(ctx context.Context, param dto.ValidationTransaction) error
	MpesaCallback(ctx context.Context, param dto.Envelope, paymentID string) error
	EnatbankCallBackNotification(ctx context.Context,
		param enatbank.WebPayConfirmation) (*enatbank.WebPayConfirmationResponse, error)
	GetTransactionSummary(
		ctx context.Context,
		req dto.TransactionComparisonSummaryRequest,
		merchantID string,
	) (*dto.TransactionSummaryComparisonResponse, error)
	ValidateAutomaticWebDiscount(ctx context.Context,
		pi dto.PaymentIntent) (*dto.DiscountApplicationDetail, error)
	GetPaymentTypeSummaryByMerchant(
		ctx context.Context,
		merchantID string,
		req dto.PaymentTypeSummaryByMerchantQuery,
	) (*dto.PaymentTypeSummaryByMerchantResponse, error)
	GetSplitDashboard(
		ctx context.Context,
		merchantID string,
		req dto.SplitDashboardQuery,
	) (*dto.SplitDashboardResponse, error)
	CallBack(ctx context.Context, resp mp.ProductPaymentRequest) error
	InitWalletTopUpIntent(
		ctx context.Context,
		param dto.InitDeposit,
	) (*dto.PaymentProcessResponse, error)
	ProcessProviderCallback(
		ctx context.Context,
		sc dto.WebPaymentConfirmation,
	) (*dto.PaymentIntent, error)
	AwashbankCallBackNotification(ctx context.Context, param awash.CallbackPayload) error
	USSDPushCallbackNotification(ctx context.Context, param telebirr.USSDPushCallbackRequest) error

	ExpirePaymentIntents(ctx context.Context)
	ListPaymentIntentsWithDetailsMerchant(ctx context.Context, merchantID string,
		param pagewave.PgnFltQueryParams,
	) ([]dto.PaymentIntentWithDetails, *response.MetaData, error)
}

type Asset interface {
	UploadAsset(ctx context.Context, param dto.UploadAssetRequest) (string, error)
}

type Transfer interface {
	Create(ctx context.Context, param dto.CreateTransfer, mID, domain string) (*dto.Transfer, error)
	Confirm(ctx context.Context, param string, mID string) (*dto.Transfer, error)
	PayOutCallBack(ctx context.Context, req telebirr.InitTransactionResult) (*dto.Transfer, error)
}

type Config interface {
	AddConfig(ctx context.Context, param dto.CreateConfig) (*dto.Config, error)
	GetConfigs(ctx context.Context,
		param pagewave.PgnFltQueryParams) ([]dto.Config, *response.MetaData, error)
}
type PaymentProvider interface {
	CreatePaymentProvider(ctx context.Context, merchantID, paymentMethodID string,
		req []byte) (*dto.PaymentProviderConfig, error)
}
type Biller interface {
	GenerateBillerToken(ctx context.Context,
		req cbemobile.TokenRequest) (*cbemobile.TokenResponse, error)
	CBEMobileQuery(ctx context.Context, req cbemobile.CBEMobileQueryRequest) (
		*cbemobile.CBEMobileQueryResponse, error)
	CBEMobilePayment(ctx context.Context, req cbemobile.CBEMobilePaymentRequest) (
		*cbemobile.CBEMobilePaymentResponse, error)
}
type Callback interface {
	CallBackHandler(ctx context.Context, payload []byte)
	ListenExpiredCallback(ctx context.Context, payload []byte)
	InitiateFailedCallbacks(ctx context.Context)
	GetCallbackList(ctx context.Context,
		param pagewave.PgnFltQueryParams) ([]dto.CallBack, *response.MetaData, error)
	GetCallbackHistoryList(ctx context.Context,
		param pagewave.PgnFltQueryParams) ([]dto.CallbackHistory, *response.MetaData, error)
	TiggerCallbackByID(ctx context.Context, callbackID, domain string) error
}
type Account interface {
	GetAccountDetail(ctx context.Context, merchantID, domain string) (*dto.AccountDetail, error)
	ListAllTransactions(ctx context.Context,
		param pagewave.PgnFltQueryParams) (*response.Response, error)
}

type Wallet interface {
	CreateGigWallet(ctx context.Context, merchantID string, param dto.CreateWalletsParams) (*dto.Wallet, error)
	GetWallet(ctx context.Context, id string, merchantID string) (*dto.Wallet, error)
	UpdateWallet(ctx context.Context, walletID, merchantID string, param dto.UpdateWallet) (*dto.Wallet, error)
	GetMerchantWallets(ctx context.Context,
		param pagewave.PgnFltQueryParams,
		merchantID string) ([]dto.Wallet, *response.MetaData, error)
	DeleteWallet(ctx context.Context, merchantID, walletID string) (*dto.Wallet, error)
	GenerateQrCode(ctx context.Context, req dto.CreateQrCode, mID string) (*dto.QrCode, error)
	ProcessQrCode(ctx context.Context, qrData string) (string, error)
	GetQRCodeDetail(ctx context.Context, token string) (*dto.QrCode, error)
	UpdateQRCode(ctx context.Context, qrCodeID, merchantID string, param dto.UpdateQrCode) (*dto.QrCode, error)
	QRPayment(ctx context.Context, token string, param dto.QRPayment) (*dto.PaymentIntent, error)
	ValidatePaymentToken(ctx context.Context, token string) (uuid.UUID, string, error)
	GeneratePaymentToken(ctx context.Context, qrID uuid.UUID) (string, error)
	DeleteQRCode(ctx context.Context, merchantID, qrCodeID string) (*dto.QrCode, error)
	ValidateDiscountRedemption(ctx context.Context,
		token string,
		param dto.ValidateDiscountRedemption) (*dto.Discount, error)
	TransferBalance(ctx context.Context,
		fromMerchantID string,
		param dto.CreateWalletTransfer) (*dto.WalletTransfer, error)
}
type ActivityLog interface {
	CreateActivityLog(ctx context.Context,
		param dto.ActivityLog) (*dto.ActivityLog, error)
	GetActivityLogList(ctx context.Context,
		param pagewave.PgnFltQueryParams) ([]dto.ActivityLog,
		*response.MetaData, error)
}

type BillShare interface {
	// Bill sharing functionality
	CreateBillShare(ctx context.Context, param dto.CreateBillShare) (*dto.BillShare, error)
	GetBillShare(ctx context.Context, shareID string) (*dto.BillShare, error)
	UpdateBillShare(
		ctx context.Context,
		shareID string,
		payerID string,
		param dto.UpdateBillShare,
	) (*dto.BillShare, error)
	DeleteBillShare(ctx context.Context, shareID string, payerID string) (*dto.BillShare, error)
	PayBillShare(ctx context.Context, shareID string, param dto.PayBillShare) (*dto.PaymentIntent, error)
	ListPayerBillShares(
		ctx context.Context,
		param pagewave.PgnFltQueryParams,
	) ([]dto.BillShare, *response.MetaData, error)
	// For participants: Get incoming bill share requests where they need to pay
	GetUserBillShareRequests(
		ctx context.Context,
		param pagewave.PgnFltQueryParams) ([]dto.BillShareRequest, *response.MetaData, error)
	// Cancel bill share request (by payer)
	CancelBillShare(ctx context.Context, shareID string, param dto.DeclineBillRequest) (*dto.BillShare, error)
	// Decline bill share request (by participant)
	DeclineBillShareRequest(ctx context.Context, shareID string, param dto.DeclineBillRequest) (*dto.BillShare, error)

	// Direct P2P payment functionality
	InitiateUserP2PPayment(ctx context.Context, param dto.InitUserP2PPayment) (*dto.PaymentIntent, error)
}

type EphemeralQR interface {
	GenerateEphemeralQR(
		ctx context.Context,
		merchantID string,
		req dto.CreateEphemeralQRRequest,
	) (*dto.EphemeralQRCode, error)
	ProcessEphemeralQRPayment(ctx context.Context, req dto.EphemeralQRPaymentRequest) (*dto.PaymentIntent, error)
	ScanEphemeralQR(ctx context.Context, qrData string) (*dto.EphemeralQRScanResponse, error)
}

type UserEphemeralQR interface {
	GenerateUserEphemeralQR(
		ctx context.Context,
		user *dto.UserDetail,
		req dto.UserEphemeralQRRequest,
	) (*dto.UserEphemeralQRCode, error)
	ProcessUserEphemeralQRPayment(
		ctx context.Context,
		req dto.UserEphemeralQRPaymentRequest,
	) (*dto.PaymentIntent, error)
	ScanUserEphemeralQR(
		ctx context.Context,
		qrData string,
	) (*dto.UserEphemeralQRScanResponse, error)
}

type PaymentRequest interface {
	// Core payment request operations
	CreatePaymentRequest(ctx context.Context, param dto.CreatePaymentRequest) (*dto.PaymentRequest, error)
	GetPaymentRequest(ctx context.Context, requestID string) (*dto.PaymentRequest, error)
	AcceptPaymentRequest(
		ctx context.Context,
		requestID string,
		param dto.AcceptPaymentRequest,
	) (*dto.PaymentIntent, error)
	DeclinePaymentRequest(
		ctx context.Context,
		requestID string,
		param dto.DeclinePaymentRequest) (*dto.PaymentRequest, error)
	CancelPaymentRequest(
		ctx context.Context,
		requestID string,
		param dto.CancelPaymentRequest) (*dto.PaymentRequest, error)
	ListPaymentRequests(
		ctx context.Context,
		param pagewave.PgnFltQueryParams) ([]dto.PaymentRequest, *response.MetaData, error)
}
