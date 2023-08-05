package platform

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant/model/dto"
	amharabank "paymentgateway/internal/constant/model/dto/bank_models/amhara_bank"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/platform/logger"

	"github.com/gofrs/uuid"
	"github.com/golang-jwt/jwt/v4"
)

type Token interface {
	VerifyToken(signingMethod jwt.SigningMethod, token string) (bool, *jwt.RegisteredClaims)
}

type SSO interface {
	Token(ctx context.Context, tokenRequest *dto.SSOTokenRequest) (*dto.SSOTokenResponse, error)
	UserInfo(ctx context.Context, accessToken string) (*dto.UserInfo, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (*dto.UserInfo, error)
	GetUserByPhone(ctx context.Context, phone string) (*dto.UserInfo, error)
	GetUsersByID(ctx context.Context, ids []uuid.UUID) ([]dto.UserInfo, error)
	GetUsersByPhone(ctx context.Context, phones []string) ([]dto.UserInfo, error)
}
type Errors interface {
	WrapError(ctx context.Context, logger logger.Logger, err dto.ErrorParams) error
	ErrorFields(err error) []response.FieldError
	CastErrorResponse(err error) *response.ErrorResponse
}
type Telebirr interface {
	// this create Direct Debit Mandate among Telebir and Customer
	CreateDDM(ctx context.Context, req dto.CreateDDMRequest) (*dto.CreateDDMResponse, error)
	// this method facilitates call back  and respond the data incoming as a handler for CreateDDM call back request
	//CreateDDM CallBack(ctx context.Context) (DDMCreateResponse, error)
	// this method called when DDM is successfull to initialize the first payment for the subscription
	InitTransDDMRequest(ctx context.Context, req dto.DDMInitTransDDMRequest) (*dto.InitTransactionResponse, error)
	// this method facilitates call back and respond the data incoming as a handler for InitTransDDMRequest call back request
	//InitDDMCallBack(ctx context.Context) (DDMInitTransactionResponse, error)
	// method to cancel user subscriptions
	CancelDDMSubscription(ctx context.Context, req dto.CancelDDMRequest) (*dto.CancelResponse, error)
	// this method facilitates call back and respond the data incoming as a handler for CancelSubscription call back request
	//cancelDDMCallBack(ctx context.Context) (DDMCancelResponse, error)
	// method to Quey up subscription
	QueryDDMSubscription(ctx context.Context, req dto.QueryDDMRequest) (*dto.QueryResponse, error)
}
type HttpClient interface {
	DoRequest(ctx context.Context, method, url string, contentTypeAccept string, modifyRequest func(*http.Request), body interface{}, response interface{}, errorResponse interface{}) error
}

type AmharaBank interface {
	Authenticate(context.Context) error
	ValidateTransaction(context.Context, dto.PaymentIntent, dto.CustomerPayment) error
	MakeTransaction(context.Context, dto.PaymentIntent, dto.CustomerPayment, dto.CustomerConsent) (*amharabank.MakeTransactionResponseData, error)
}
