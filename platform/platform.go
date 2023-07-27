package platform

import (
	"context"
	"paymentgateway/internal/constant/model/dto"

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
