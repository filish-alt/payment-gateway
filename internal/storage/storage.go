package storage

import (
	"context"
	"time"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"

	zemenbankDto "paymentgateway/internal/constant/model/dto/BankIntegration/zemen_bank"

	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/google/uuid"
)

type UserSubscription interface {
	CreateUserSubscription(ctx context.Context, param dto.CreateUserSubscription) (*dto.UserSubscription, error)
	UpdateUserSubscription(ctx context.Context, param dto.UserSubscription) (*dto.UserSubscription, error)
	GetUserSubscriptionByID(ctx context.Context, req dto.GetUserSubscriptionByIDParams) (*dto.UserSubscription, error)
	GetUserSubscriptionDetailByID(ctx context.Context, ID uuid.UUID) (*dto.UserSubscriptionDetail, error)
	GetUserSubscriptionsByMethodID(ctx context.Context, id uuid.UUID) (
		*dto.UserSubscription, error)
	CreateUserSubscriptionPaymentMethod(ctx context.Context, req dto.CreateUserSubscriptionMethodsParams) (
		*dto.UserSubscriptionPaymentMethod, error)
	UpdateUserSubscriptionPaymentMethod(ctx context.Context, req dto.UpdateUserSubscriptionMethodsParams) (
		*dto.UserSubscriptionPaymentMethod, error)
	GetUserSubscriptionMethodByUserSubIDandStatus(ctx context.Context, req dto.GetusersubscriptionMethodsParams) (
		*dto.UserSubscriptionPaymentMethod, error)
	UpdateUserMandate(ctx context.Context, req dto.UpdateUserMandateParams) (*dto.Mandate, error)
	CreateUserMandate(ctx context.Context, param dto.Mandate) (*dto.Mandate, error)
	GetExpiredMandates(ctx context.Context) ([]dto.ExpiredMandate, error)
	GetUserMandateByID(ctx context.Context, mandateID uuid.UUID) (*dto.Mandate, error)
	GetUserMandateBySubscriptionPaymnetMethodID(ctx context.Context, subscriptionPaymentMethodID uuid.UUID) (
		*dto.Mandate, error)
	GetActiveUserSubscriptions(ctx context.Context) ([]dto.UserSubscription, error)
	GetActiveUserSubscriptionsWithMaxRetries(
		ctx context.Context,
		maxRetryAttempts int32,
	) ([]dto.UserSubscription, error)
	GetListOfUserSubscriptions(
		ctx context.Context,
		param pagewave.FilterParams,
	) ([]dto.UserSubscriptionList, *response.MetaData, error)
	CheckIfCustomerHaveSubscription(ctx context.Context,
		param dto.GetUserSubscriptionByCustomerIDandProductIDParams) (*dto.UserSubscription, bool, error)
	GetUserSubscriptionPaymentMethodByID(ctx context.Context,
		id uuid.UUID) (*dto.UserSubscriptionPaymentMethod, error)
	CancelUserSubscriptionOnProductDelete(ctx context.Context, productID uuid.UUID) error
	CancelSubscriptionsOnPlanDeletion(ctx context.Context,
		priceID uuid.UUID) error
	GetCancellingUserSubscriptions(ctx context.Context) ([]dto.UserSubscription, error)
	CheckDiscountUsage(ctx context.Context, req dto.CheckDiscountUsageParams) (bool, error)
	GetUserSubscriptionsToBeCancelled(ctx context.Context) ([]dto.UserSubscription, error)
	ExpireSubscription(ctx context.Context, upperLimit, lowerLimit time.Duration) error
	CheckIfCustomerHaveInProcessSubscriptions(ctx context.Context, customerID uuid.UUID) (bool, error)
	GetUserSubscriptionByStatus(ctx context.Context,
		param dto.GetUserSubscriptionsStatus) (*dto.UserSubscription, error)
	GetUserSubscriptionsWithStatusPending(
		ctx context.Context) ([]dto.UserSubscription, error)
	CheckExistedUSPMToday(ctx context.Context, userSubscriptionMethodID uuid.UUID) (bool, error)
	CheckIfCustomerHaveActiveSubscription(ctx context.Context,
		customerID uuid.UUID) (*dto.UserSubscription, bool, error)
}
type Price interface {
	GetPriceByID(ctx context.Context, req dto.GetPriceParams) (*dto.Price, error)
	CreatePriceConfig(
		ctx context.Context,
		productID uuid.UUID,
		req dto.CreatePriceConfigParams,
	) (*dto.PriceConfig, error)
	DeletePriceConfig(ctx context.Context, priceID uuid.UUID) error
	CheckIfAllPricesAreValid(ctx context.Context, req dto.CheckIfAllPricesAreValidParams) error
	UpdatePriceConfig(ctx context.Context,
		priceID uuid.UUID, price dto.UpdatePriceConfigParams) (*dto.Price, error)
}

type Customer interface {
	CreateCustomer(ctx context.Context, param dto.Customer) (*dto.Customer, error)
	GetCustomerByID(ctx context.Context, param uuid.UUID) (*dto.Customer, error)
	GetAllCustomers(ctx context.Context,
		param pagewave.FilterParams) ([]dto.CustomerList, *response.MetaData, error)
	GetCustomerByPhoneNum(ctx context.Context,
		phone string, merchantID uuid.UUID) (*dto.Customer, error)
	GetActiveSubscribersMetrics(ctx context.Context,
		arg dto.GetActiveSubscribersMetricsParams) (*dto.GetActiveSubscribersMetrics, error)
	GetIncomingCustomerMetrics(ctx context.Context,
		arg dto.GetIncomingCustomerMetricsParams) (*dto.GetIncomingCustomerMetrics, error)
	GetTopSpendingCustomers(ctx context.Context, merchantID uuid.UUID,
		param dto.TopSpendingCustomersQueryParams) ([]dto.GetTopSpendingCustomersRow, *response.MetaData, error)
	GetCustomerTransactions(ctx context.Context, phone string,
		param pagewave.FilterParams) ([]dto.GetCustomerTransactionsRow, *response.MetaData, error)
}

type Merchant interface {
	CreateMerchant(ctx context.Context, param dto.Merchant) (*dto.Merchant, error)
	UpdateMerchant(ctx context.Context, param dto.Merchant) (*dto.Merchant, error)
	CheckIFExist(ctx context.Context, req dto.CheckMerchantByTINOrLicenseExists) (bool, error)
	GetMerchantByID(ctx context.Context, merchanID uuid.UUID) (*dto.Merchant, error)
	GetListOfMerchants(ctx context.Context,
		param pagewave.FilterParams) ([]dto.Merchant, *response.MetaData, error)
	CreateMerchantKey(ctx context.Context, req dto.CreateMerchantKeyParams) (*dto.MerchantKey, error)
	GetMerchantKeyByMerchantID(ctx context.Context, merchantID uuid.UUID) (*dto.MerchantKey, error)
	GetActiveMerchantBankAccount(ctx context.Context, merchantID uuid.UUID) (*dto.MerchantBankAccount, error)
	AddMerchantBankAccount(
		ctx context.Context,
		merchantID uuid.UUID,
		param dto.CreateBankAccount) (*dto.MerchantBankAccount, error)
	CheckBankAccount(ctx context.Context, bankID uuid.UUID, accountNumber string) (*dto.MerchantBankAccount, error)
	UpdateMerchantBankAccount(
		ctx context.Context,
		param dto.UpdateMerchantBankAccount,
		ID,
		merchantID uuid.UUID) (*dto.MerchantBankAccount, error)
	CreatePartnerMerchant(ctx context.Context, req dto.CreatePartnerMerchant) (
		*dto.PartnerMerchant, error)
	UpdateIsApproved(ctx context.Context, isApproved constant.StatusBool, id uuid.UUID) error
	GetPartnershipByIDAndPartnerID(
		ctx context.Context, id, partnerID uuid.UUID) (*dto.PartnerMerchant, error)
	GetPartnerMerchantByPartnerAndParent(
		ctx context.Context,
		partnerID, parentID uuid.UUID,
	) (*dto.PartnerMerchant, error)
	GenerateMerchantKey(ctx context.Context,
		req dto.CreateMerchantKeyParams) error
	GetMerchantByTinNumber(ctx context.Context,
		tinNumber string, merchantID uuid.UUID) (*dto.Merchant, error)
	GetMerchantPaymentKeyByMerchantID(ctx context.Context,
		merchantID, paymentID uuid.UUID) (
		*dto.MerchantPaymentKey, error)
	CreateMerchantPaymentKey(ctx context.Context, req dto.CreateMerchantPaymentKeyParams) (
		*dto.MerchantPaymentKey, error)
	InActiveMerchantPaymentKey(ctx context.Context,
		merchantID, paymentMethodID uuid.UUID) error
	InActiveMerchantKey(ctx context.Context,
		merchantID uuid.UUID) error
	GetListOfMerchantKeys(ctx context.Context,
		merchantID uuid.UUID, param pagewave.FilterParams) ([]dto.MerchantKey, *response.MetaData, error)
	GetListOfMerchantPaymentKeys(ctx context.Context,
		merchantID uuid.UUID, param pagewave.FilterParams) ([]dto.MerchantPaymentKey, *response.MetaData, error)
	DeleteMerchantKey(
		ctx context.Context,
		merchantID, merchantKeyID uuid.UUID,
	) (*dto.DeleteMerchantKeyConfirmation, error)
	DeleteMerchantPaymentKey(ctx context.Context,
		merchantID, merchantPaymentKeyID uuid.UUID) (*dto.DeleteMerchantKeyConfirmation, error)
	GetMerchantByCode(ctx context.Context, code string) (*dto.Merchant, error)
}

type PaymentMethod interface {
	GetPaymentMethodByID(ctx context.Context, id uuid.UUID) (*dto.PaymentMethod, error)
	CreatePaymentMethod(ctx context.Context, param *dto.PaymentMethod) (*dto.PaymentMethod, error)
	UpdatePaymentMethod(ctx context.Context, param *dto.PaymentMethod) (*dto.PaymentMethod, error)
	GetAllPaymentMethods(ctx context.Context,
		param pagewave.FilterParams) ([]dto.PaymentMethod, *response.MetaData, error)
	GetPaymentMethodByDetail(ctx context.Context,
		name constant.PaymentProvider) (*dto.PaymentMethod, error)
	// VerifyPaymentMethods(ctx context.Context, pm []uuid.UUID) (bool, error)
}

type PaymentIntent interface {
	CreatePaymentIntent(ctx context.Context, param dto.CreatePaymentIntent) (*dto.PaymentIntent, error)
	UpdatePaymentIntent(ctx context.Context, param dto.CreatePaymentIntent) (*dto.PaymentIntent, error)
	GetPaymentIntentDetail(ctx context.Context, id, merchanID uuid.UUID) (*dto.PaymentIntent, error)
	CheckTransactionExists(
		ctx context.Context,
		providerTransID string,
		paymentMethodID uuid.UUID) (bool, error)
	GetPaymentList(ctx context.Context, param pagewave.FilterParams) ([]dto.PaymentIntent,
		*response.MetaData, error)
	ListPaymentIntentsWithDetails(
		ctx context.Context,
		userID string,
		param pagewave.FilterParams,
	) ([]dto.PaymentIntentWithDetails, *response.MetaData, error)
	CheckWebDiscountUsage(ctx context.Context, req dto.CheckWebDiscountUsageParams) (bool, error)
	CreateSplitPaymentRule(
		ctx context.Context,
		params dto.CreateSplitPaymentRule,
		paymentID uuid.UUID,
	) (*dto.SplitPaymentRule, error)
	GetTransactionSummary(
		ctx context.Context,
		comparedBy constant.Frequency,
		paymentType constant.PaymentType,
		startTime, endTime time.Time,
		merchantID uuid.UUID) ([]dto.TransactionSummaryRow, error)
	PaymentTypeSummaryByMerchant(ctx context.Context,
		arg dto.PaymentTypeSummaryByMerchantParams) (*dto.PaymentTypeSummary, error)
	GetSplitDashboard(
		ctx context.Context,
		merchantID uuid.UUID,
		q dto.SplitDashboardQuery,
	) (*dto.SplitDashboardResponse, error)
	GetExpiredPaymentIntents(ctx context.Context, timeoutMinutes int32) ([]dto.PaymentIntent, error)
	ListPaymentIntentsWithDetailsMerchant(ctx context.Context,
		merchantID uuid.UUID,
		param pagewave.FilterParams,
	) ([]dto.PaymentIntentWithDetails, *response.MetaData, error)
}

type Product interface {
	CreateProduct(ctx context.Context,
		param dto.Product) (*dto.Product, error)
	CheckIfProductExists(ctx context.Context, name string,
		merchantID, branchID uuid.UUID) (bool, error)
	GetProductByID(ctx context.Context, productID,
		merchantID uuid.UUID) (*dto.Product, error)
	GetAllProducts(ctx context.Context, param pagewave.FilterParams) ([]dto.Product, *response.MetaData, error)
	GetProductPricesList(ctx context.Context, param pagewave.FilterParams,
		productID uuid.UUID) ([]dto.Price, *response.MetaData, error)
	UpdateProduct(ctx context.Context, productID, merchantID uuid.UUID,
		param dto.UpdateProduct) (*dto.Product, error)
	DeleteProduct(ctx context.Context, productID uuid.UUID) (*dto.Product, error)
}

type PaymentLink interface {
	CreatePaymentLink(ctx context.Context, mID uuid.UUID,
		input dto.CreatePaymentLink) (*dto.PaymentLink, error)
	GetPaymentLinkByID(ctx context.Context, id, merchantID uuid.UUID) (*dto.PaymentLink, error)
	GetPaymentLinkByShortCode(ctx context.Context, shortCode string) (*dto.PaymentLink, error)
	GetPaymentLinksByMerchant(ctx context.Context,
		merchantID uuid.UUID, param pagewave.FilterParams) ([]dto.PaymentLink,
		*response.MetaData, error)
	UpdatePaymentLink(ctx context.Context, id, merchanID uuid.UUID,
		params dto.UpdatePaymentLink) (*dto.PaymentLink, error)
	CheckShortCodeExists(ctx context.Context, shortCode string) (bool, error)
	CountSuccessfulPaymentsByPaymentLink(ctx context.Context,
		paymentLinkID uuid.UUID) (int64, error)
	DeletePaymentLink(ctx context.Context, id uuid.UUID, merchantID uuid.UUID) error
}
type Currency interface {
	GetCurrenciesByID(ctx context.Context, id uuid.UUID) (*dto.Currency, error)
	GetAllCurrencies(ctx context.Context, param pagewave.FilterParams) (
		*[]dto.Currency, *response.MetaData, error)
	GetCurrenciesByCode(ctx context.Context, code constant.CurrencyCode) (*dto.Currency, error)
}
type Cron interface {
	AddCron(ctx context.Context, name string) error
	Lock(ctx context.Context, name string) (bool, error)
	Unlock(ctx context.Context, name string) error
}
type ZemenBank interface {
	Query(ctx context.Context, id string) (*zemenbankDto.Payment, error)
	Confirm(ctx context.Context, id string, param zemenbankDto.PaymentConfirmation) (*zemenbankDto.Payment, error)
}

type CallBack interface {
	AddCallBack(ctx context.Context, c dto.CreateCallbackParams) (*dto.CallBack, error)
	UpdateCallBack(ctx context.Context, c dto.CallBack) (dto.CallBack, error)
	GetCallBack(ctx context.Context, c dto.CallBack) (dto.CallBack, error)
	GetFailedCallbacks(ctx context.Context) ([]dto.CallBack, error)
	AddCallbackHistory(ctx context.Context, param dto.CallbackHistory) (*dto.CallbackHistory, error)
	GetLastCallbackHistory(ctx context.Context, callbackID uuid.UUID) (*dto.CallbackHistory, error)
	GetCallbackList(ctx context.Context, param pagewave.FilterParams) ([]dto.CallBack, *response.MetaData, error)
	GetCallbackHistoryList(ctx context.Context,
		param pagewave.FilterParams) ([]dto.CallbackHistory, *response.MetaData, error)
}

type PayOut interface {
	GetPayOut(ctx context.Context, payoutID uuid.UUID) (*dto.PayOut, error)
	CreatePayOut(ctx context.Context, param dto.PayOut) (*dto.PayOut, error)
	UpdatePayOut(ctx context.Context, param dto.PayOut) (*dto.PayOut, error)
}
type Users interface {
	CreateUsers(ctx context.Context, SSOID string) (*dto.Users, error)
	CheckIfUserExists(ctx context.Context, SSOID string) (bool, error)
	GetUserByID(ctx context.Context, SSOID string) (*dto.UserDetail, error)
	GetUsers(ctx context.Context, param pagewave.FilterParams, tenant string) ([]dto.UserDetail,
		*response.MetaData, error)
	UserExists(ctx context.Context, userID string) (bool, error)
	UpdateUsers(ctx context.Context, req dto.UpdateUser) (*dto.Users, error)
	SetUserPin(ctx context.Context, ssoID string, pinHash string) error
	GetUserPinData(ctx context.Context, ssoID string) (*dto.PinData, error)
	AddPinToHistory(ctx context.Context, ssoID string, pinHash string, limit int32) error
	GetPinHistory(ctx context.Context, ssoID string) ([]dto.PinHistoryRow, error)
	UpsertBiometricDevice(ctx context.Context, ssoID string,
		param dto.EnrollBiometricRequest) (*dto.BiometricDevice, error)
	GetUserBiometricData(ctx context.Context, ssoID string) (*dto.BiometricDevice, error)
	UpdateBiometricDeviceSignCount(ctx context.Context, ssoID, deviceID string, signCount int32) error
}
type Discount interface {
	GetDiscountListByCodes(ctx context.Context, param pagewave.FilterParams,
		discountCode string) ([]dto.DiscountList, *response.MetaData, error)
	GetDiscountCodesList(
		ctx context.Context,
		param pagewave.FilterParams,
	) ([]dto.MerchantDiscount, *response.MetaData, error)
	CreateDiscounts(ctx context.Context, req dto.CreateDiscountParams, MerchantID uuid.UUID) (
		*dto.Discount, error)
	GetActiveSubscriptionDiscount(ctx context.Context, req dto.FetchActiveDiscountParams) (
		*dto.Discount, bool, error)
	GetDiscountByID(ctx context.Context, merchantID, discountID uuid.UUID) (*dto.Discount, error)
	GetDiscountByPriceID(ctx context.Context, merchantID, discountID, priceID uuid.UUID) (*dto.Discount, error)
	UpdateDiscount(ctx context.Context, req dto.UpdateDiscountParams, discountID uuid.UUID) (*dto.Discount, error)
	GetActivePaymentDiscount(ctx context.Context, req dto.FetchActiveDiscountParams) (*dto.Discount, bool, error)
	DiscountCodeExists(ctx context.Context, code string, merchantID uuid.UUID) (constant.StatusBool, error)
	CreatePriceDiscountAmounts(ctx context.Context,
		req dto.CreatePlanDiscount) error
	GetPerPlanDiscountByDiscountID(ctx context.Context,
		discountID uuid.UUID) ([]dto.PlanDiscount, error)
	DeactivateDiscounts(ctx context.Context, discountID uuid.UUID) error
	UpdateDiscountStatus(ctx context.Context, discountID uuid.UUID) (*dto.Discount, error)
	CreateAutomaticDiscount(ctx context.Context,
		merchantID uuid.UUID, param dto.CreateDiscountParams) (*dto.Discount, error)
	GetActiveAutomaticOneTimeDiscount(ctx context.Context,
		param dto.FetchActiveDiscountParams) (*dto.Discount, bool, error)
	GetActiveAutomaticRecurringDiscount(ctx context.Context,
		param dto.FetchActiveDiscountParams) (*dto.Discount, bool, error)
}

type Transfer interface {
	Create(
		ctx context.Context,
		merchantID uuid.UUID,
		param dto.CreateTransfer,
		transferSource constant.TransferSource) (*dto.Transfer, error)
	GetTransferRequest(ctx context.Context, param, merchanID uuid.UUID) (*dto.Transfer, error)
	UpdateTransferRequest(ctx context.Context, param dto.Transfer) (*dto.Transfer, error)
}

type Config interface {
	AddConfig(ctx context.Context, param dto.CreateConfig) (*dto.Config, error)
	GetConfigs(ctx context.Context,
		param pagewave.FilterParams) ([]dto.Config, *response.MetaData, error)
	GetConfig(ctx context.Context) (*dto.Config, error)
	GetConfigByVersion(ctx context.Context, version int32) (*dto.Config, error)
}
type PaymentProvider interface {
	CreatePaymentProvider(ctx context.Context, req dto.CreatePaymentProvider) (
		*dto.PaymentProviderConfig, error)
	CheckPaymentProvider(ctx context.Context, req dto.CheckMerchantProviderConfig) (
		*dto.PaymentProviderConfig, bool, error)
}
type Accounts interface {
	CreateAccount(ctx context.Context, req dto.CreateAccountsParams) (*dto.Account, error)
	UpdateAccount(ctx context.Context, req dto.UpdateAccountsParams) (*dto.Account, error)
	GetAccount(ctx context.Context, merchantID uuid.UUID,
		userID string) (*dto.Account, bool, error)
}

type Wallet interface {
	CreateWallet(ctx context.Context, arg dto.Wallet, paymentChannels uuid.UUIDs) (*dto.Wallet, error)
	GetPrimaryWalletByMerchantID(ctx context.Context, merchantID uuid.UUID) (*dto.Wallet, error)
	GetWallet(ctx context.Context, id, merchantID uuid.UUID) (*dto.Wallet, error)
	UpdateWallet(ctx context.Context, walletID, merchantID uuid.UUID, param dto.UpdateWallet) (*dto.Wallet, error)
	GetMerchantWallets(ctx context.Context,
		merchantID uuid.UUID,
		param pagewave.FilterParams,
	) ([]dto.Wallet, *response.MetaData, error)
	DeleteWallet(ctx context.Context, merchantID, walletID uuid.UUID) (*dto.Wallet, error)
	InsertQRMetaData(ctx context.Context, param dto.CreateQrCode, walletID uuid.UUID) (*dto.QrCode, error)
	GetQRMetaData(ctx context.Context, id uuid.UUID) (*dto.QrCode, error)
	UpdateQRCode(ctx context.Context, qrCodeID, merchantID uuid.UUID, param dto.UpdateQrCode) (*dto.QrCode, error)
	DeleteQRCode(ctx context.Context, merchantID, qrCodeID uuid.UUID) (*dto.QrCode, error)
	GetQRCodePaymentChannels(ctx context.Context, qrCodeID uuid.UUID) ([]dto.PaymentMethod, error)
	ValidateDiscountRedemption(ctx context.Context,
		req dto.ValidateDiscountRedemption,
		discountID, merchantID uuid.UUID) (bool, error)
	TransferBalance(
		ctx context.Context,
		fromMerchantID uuid.UUID,
		param dto.WalletTransfer,
	) (*dto.WalletTransfer, error)
	UpdateWalletTransfer(ctx context.Context, param dto.WalletTransfer) (*dto.WalletTransfer, error)
	// QR Payment Token management
	CreateQRPaymentToken(ctx context.Context, param dto.CreateQRPaymentToken) (*dto.QrPaymentToken, error)
	ValidateQRPaymentToken(ctx context.Context, tokenHash string) (*dto.QrPaymentToken, error)
	MarkQRPaymentTokenAsUsed(ctx context.Context, tokenHash string) (*dto.QrPaymentToken, error)
}
type ActivityLog interface {
	CreateActivityLog(ctx context.Context,
		param dto.ActivityLog) (*dto.ActivityLog, error)
	GetMerchantActivityLogs(ctx context.Context,
		param pagewave.FilterParams) ([]dto.ActivityLog, *response.MetaData, error)
}

type PaymentRequest interface {
	CreatePaymentRequest(ctx context.Context,
		param dto.CreatePaymentRequest,
		requesterID string) (*dto.PaymentRequest, error)
	GetPaymentRequestByID(ctx context.Context,
		id uuid.UUID) (*dto.PaymentRequest, error)
	DeletePaymentRequest(ctx context.Context,
		id uuid.UUID) error
	AcceptPaymentRequest(ctx context.Context,
		id uuid.UUID) (*dto.PaymentRequest, error)
	DeclinePaymentRequest(ctx context.Context,
		id uuid.UUID,
		reason string) (*dto.PaymentRequest, error)
	CancelPaymentRequest(ctx context.Context,
		id uuid.UUID,
		reason string) (*dto.PaymentRequest, error)
	ListPaymentRequests(ctx context.Context,
		payerID string,
		filter pagewave.FilterParams) ([]dto.PaymentRequest, *response.MetaData, error)
	UpdatePaymentRequestStatus(
		ctx context.Context,
		id uuid.UUID,
		status dto.PaymentRequestStatus,
	) (*dto.PaymentRequest, error)
}

type BillShare interface {
	CreateBillShare(ctx context.Context, req dto.CreateBillShare, payerID string) (*dto.BillShare, error)
	GetBillShareByID(ctx context.Context, shareID uuid.UUID) (*dto.BillShare, error)
	UpdateBillShare(ctx context.Context, shareID uuid.UUID, updates dto.UpdateBillShare) (*dto.BillShare, error)
	DeleteBillShare(ctx context.Context, shareID uuid.UUID) error
	UpdateBillShareParticipantStatus(
		ctx context.Context,
		participantID uuid.UUID,
		param dto.UpdateBillShareParticipant,
	) (*dto.BillShareParticipant, error)
	CheckBillShareCompletion(ctx context.Context, shareID uuid.UUID) (bool, error)
	GetBillShareWithParticipant(
		ctx context.Context,
		shareID uuid.UUID,
		userID string,
	) (*dto.BillShare, *dto.BillShareParticipant, error)
	ListPayerBillShares(
		ctx context.Context,
		payerID string,
		param pagewave.FilterParams,
	) ([]dto.BillShare, *response.MetaData, error)
	// For participants: Get incoming bill share requests
	GetUserBillShareRequests(
		ctx context.Context,
		userID string,
		param pagewave.FilterParams) ([]dto.BillShareRequest, *response.MetaData, error)
}
