package platform

import (
	"context"
	"mime/multipart"
	"net/http"

	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/dto/BankIntegration/airtime"
	amharabank "paymentgateway/internal/constant/model/dto/BankIntegration/amhara_bank"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"paymentgateway/internal/constant/model/dto/BankIntegration/etswitch"
	"paymentgateway/internal/constant/state"

	"paymentgateway/internal/constant/model/dto/BankIntegration/awash"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	zemenbank "paymentgateway/internal/constant/model/dto/BankIntegration/zemen_bank"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"
)

type SSO interface {
	Token(ctx context.Context, tokenRequest *dto.SSOTokenRequest) (*dto.SSOTokenResponse, error)
	UserInfo(ctx context.Context, accessToken string) (*dto.UserInfo, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (*dto.UserInfo, error)
	GetUserByPhone(ctx context.Context, phone string) (*dto.UserInfo, error)
	GetUsersByID(ctx context.Context, ids []uuid.UUID) ([]dto.UserInfo, error)
	GetUsersByPhone(ctx context.Context, phones []string) ([]dto.UserInfo, error)
}
type Telebirr interface {
	// this create Direct Debit Mandate among Telebir and Customer
	CreateDDM(ctx context.Context,
		req telebirr.CreateDDMRequest, tl *state.TLConfig) (*telebirr.Response, error)
	// this method facilitates call back  and respond the data incoming as a handler for CreateDDM call back request
	//CreateDDM CallBack(ctx context.Context) (DDMCreateResponse, error)
	// this method called when DDM is successful to initialize the first payment for the subscription
	InitTransDDMRequest(ctx context.Context,
		req telebirr.DDMInitTransDDMRequest, tl *state.TLConfig) (
		*telebirr.Response, error)
	// this method facilitates call back and respond the data incoming as a handler for
	//InitTransDDMRequest call back request
	//InitDDMCallBack(ctx context.Context) (DDMInitTransactionResponse, error)
	// method to cancel user subscriptions
	CancelDDMSubscription(ctx context.Context, req telebirr.CancelDDMRequest, tl *state.TLConfig) (
		*telebirr.Response, error)
	// this method facilitates call back and respond the data incoming as a
	//handler for CancelSubscription call back request
	//cancelDDMCallBack(ctx context.Context) (DDMCancelResponse, error)
	// method to Quey up subscription
	QueryDDMSubscription(ctx context.Context,
		req telebirr.QueryDDMRequest, tl *state.TLConfig) (*telebirr.Response, error)

	PayOut(ctx context.Context, req telebirr.PayOut,
		tl *state.TLConfig) (*telebirr.Response, error)
	C2BWebPayment(ctx context.Context, payload telebirr.C2BCreateOrderRequest,
		tl *state.TLConfig) (string, error)
	InitiateUSSDPush(ctx context.Context,
		req telebirr.CreateUSSDPushPaymentRequest,
		config *state.TLConfig) (*telebirr.USSDPushPaymentResponse, error)
}
type CircuitBreaker interface {
	CheckHealth(ctx context.Context, host string) error
}

type HTTPClient interface {
	DoRequest(ctx context.Context, method, url string, contentTypeAccept string,
		modifyRequest func(*http.Request), body interface{}, response interface{}) (*http.Response, error)
	CircuitBreaker
}

type MPesa interface {
	InitiateOC(ctx context.Context,
		param dto.MpesaOcInitiate, paymentID string) (*dto.MpesaOcInitiateResponse, error)
}
type EnatBank interface {
	CreateMandate(ctx context.Context,
		param enatbank.SubscriptionRequest,
		providerConfig *state.EnatBankConfig) (*enatbank.EBSubscriptionRespone, error)
	CancelSubscriptionEnatBank(ctx context.Context,
		stopRequest enatbank.EBcancelSubscriptionRequest,
		providerConfig *state.EnatBankConfig) (
		*enatbank.SubscriptionStopResponse, error)
	Payout(ctx context.Context, param enatbank.PayOut,
		providerConfig *state.EnatBankConfig) (*enatbank.CashoutRequestResponse, error)
	WebPay(ctx context.Context, param enatbank.WebPay,
		providerConfig *state.EnatBankConfig) (*enatbank.WebPayResponse, error)
}

type Asset interface {
	SaveAsset(ctx context.Context, asset multipart.File, dst string) error
}

type AmharaBank interface {
	Authenticate(context.Context) error
	ValidateTransaction(context.Context, dto.PaymentIntent, dto.ValidateCustomerConsent) error
	MakeTransaction(
		context.Context,
		dto.PaymentIntent,
		dto.CustomerConsent,
	) (*amharabank.MakeTransactionResponseData, error)
}

type ZemenBank interface {
	ValidateCustomer(context.Context, zemenbank.ValidateCustomer) error
	MakeTransaction(context.Context, zemenbank.RequestPayment) (*zemenbank.PaymentResponse, error)
}

type EtSwitch interface {
	GetOrderStatus(
		ctx context.Context,
		ep etswitch.GetStatusRequest,
	) (*etswitch.GetStatusResponse, error)
	InitPayment(ctx context.Context, ep etswitch.PaymentRequest) (*etswitch.Response, error)
	RequestPayment(ctx context.Context, recurrenceID string) (*etswitch.RecurResponse, error)
	GetMdOrder(ctx context.Context, orderID string) (*etswitch.Transaction, error)
	Cancel(ctx context.Context, orderID string, config *state.EtSwitchConfig) error
}
type Airtime interface {
	AirtimeChargeRequest(ctx context.Context,
		req airtime.ChargeRequestparam,
		conf *state.AirtimeConfig) (*airtime.ChargeResponse, error)
}
type SMS interface {
	Send(context.Context, dto.Message) error
}

type Awash interface {
	// MerchantCustomerDebitRequest initiates a debit request from bank to wallet
	MerchantCustomerDebitRequest(ctx context.Context,
		req awash.DebitRequest, providerConfig *state.AwashConfig) (*awash.DebitResponse, error)

	// MerchantCustomerDebitStatus checks the status of a debit transaction
	MerchantCustomerDebitStatus(ctx context.Context,
		req awash.DebitStatusRequest) (*awash.DebitStatusResponse, error)
}

type WebAuthn interface {
	// BeginRegistration starts the WebAuthn registration process
	BeginRegistration(user WebAuthnUser,
		opts ...WebAuthnRegistrationOption) (*protocol.CredentialCreation, *webauthn.SessionData, error)

	// CreateCredential completes the WebAuthn registration process
	CreateCredential(user WebAuthnUser, sessionData *webauthn.SessionData,
		response *protocol.ParsedCredentialCreationData) (*webauthn.Credential, error)

	// BeginLogin starts the WebAuthn authentication process
	BeginLogin(user WebAuthnUser,
		opts ...WebAuthnLoginOption) (*protocol.CredentialAssertion, *webauthn.SessionData, error)

	// ValidateLogin completes the WebAuthn authentication process
	ValidateLogin(user WebAuthnUser, sessionData *webauthn.SessionData,
		response *protocol.ParsedCredentialAssertionData) (*webauthn.Credential, error)
}

// WebAuthnUser represents a user for WebAuthn operations
type WebAuthnUser interface {
	WebAuthnID() []byte
	WebAuthnName() string
	WebAuthnDisplayName() string
	WebAuthnIcon() string
	WebAuthnCredentials() []webauthn.Credential
	CredentialExcludeList() []protocol.CredentialDescriptor
}

// WebAuthnRegistrationOption represents options for WebAuthn registration
type WebAuthnRegistrationOption interface{}

// WebAuthnLoginOption represents options for WebAuthn login
type WebAuthnLoginOption interface{}

type PubSub interface {
	SendMessage(ctx context.Context, eventMessage dto.PubSubEvent) (int64, error)
	RegisterHandler(handler dto.ResponseHandler, eventType string)
	GetServerID() uuid.UUID
	Shutdown()
}
