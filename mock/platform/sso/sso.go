package sso

import (
	"context"
	"crypto/rsa"
	"fmt"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type MockTable struct {
	UserInfo     dto.UserInfo
	AccessToken  string
	RefreshToken string
	IDToken      string
	Code         string
	RedirectURI  string
}

type AccessToken struct {
	jwt.RegisteredClaims
	Scope string `json:"scope"`
}

type IDTokenPayload struct {
	jwt.RegisteredClaims
	FirstName  string `json:"first_name"`
	MiddleName string `json:"middle_name"`
	LastName   string `json:"last_name"`
	Picture    string `json:"picture"`
	Email      string `json:"email"`
	Phone      string `json:"phone"`
	AZP        string `json:"azp"`
}

type mockSSO struct {
	validUsers []MockTable
	clientID   string
	privateKey *rsa.PrivateKey
	log        logit.Logger
}

func InitMockSSO(validUsers []MockTable, clientID string, privateKey *rsa.PrivateKey, log logit.Logger) platform.SSO {
	mock := mockSSO{
		validUsers: validUsers,
		clientID:   clientID,
		privateKey: privateKey,
		log:        log,
	}
	if err := mock.GenerateTokens(); err != nil {
		log.Fatal(context.Background(), "failed to initiate mock sso", zap.Error(err))
	}

	return &mock
}

func (s *mockSSO) Token(ctx context.Context, tokenRequest *dto.SSOTokenRequest) (*dto.SSOTokenResponse, error) {
	switch tokenRequest.GrantType {
	case "authorization_code":
		for _, v := range s.validUsers {
			if v.Code == tokenRequest.Code {
				return &dto.SSOTokenResponse{
					AccessToken:  v.AccessToken,
					RefreshToken: v.RefreshToken,
					IDToken:      v.IDToken,
				}, nil
			}
		}

		s.log.Error(ctx, "invalid authorization code", zap.Any("token-request", tokenRequest))

		return nil, errors.ErrSSOAuthenticationFailed.New("invalid authorization code")
	case "refresh_token":
		for _, v := range s.validUsers {
			if v.RefreshToken == tokenRequest.RefreshToken {
				return &dto.SSOTokenResponse{
					AccessToken:  v.AccessToken,
					RefreshToken: v.RefreshToken,
					IDToken:      v.IDToken,
				}, nil
			}
		}

		s.log.Error(ctx, "invalid refresh token", zap.Any("token-request", tokenRequest))

		return nil, errors.ErrSSOAuthenticationFailed.New("invalid refresh token")
	}

	s.log.Error(ctx, "invalid grant type", zap.Any("token-request", tokenRequest))

	return nil, errors.ErrSSOAuthenticationFailed.New("invalid grant type")
}

func (s *mockSSO) UserInfo(ctx context.Context, accessToken string) (*dto.UserInfo, error) {
	for _, v := range s.validUsers {
		if v.AccessToken == accessToken { // return this user
			return &v.UserInfo, nil
		}
	}

	s.log.Error(ctx, "access token not found", zap.String("access-token", accessToken))

	return nil, errors.ErrSSOAuthenticationFailed.New("access token not found")
}

func (s *mockSSO) GenerateTokens() error {
	for k, v := range s.validUsers {
		// generate access token
		claims := AccessToken{
			Scope: "",
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(10 * time.Minute)),
				Issuer:    "sso",
				NotBefore: jwt.NewNumericDate(time.Now()),
				Subject:   v.UserInfo.Sub,
				Audience:  jwt.ClaimStrings{s.clientID},
			},
		}

		token, err := jwt.NewWithClaims(jwt.SigningMethodPS512, claims).SignedString(s.privateKey)
		if err != nil {
			return fmt.Errorf("error creating access token for %v", v)
		}

		s.validUsers[k].AccessToken = token

		// generate id token
		idTokenClaims := IDTokenPayload{
			FirstName:  v.UserInfo.FirstName,
			MiddleName: v.UserInfo.MiddleName,
			LastName:   v.UserInfo.LastName,
			Picture:    v.UserInfo.ProfilePicture,
			Email:      v.UserInfo.Email,
			Phone:      v.UserInfo.Phone,
			RegisteredClaims: jwt.RegisteredClaims{
				Subject:   v.UserInfo.Sub,
				Audience:  jwt.ClaimStrings{s.clientID},
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Hour)),
				IssuedAt:  jwt.NewNumericDate(time.Now()),
			},
		}

		idToken, err := jwt.NewWithClaims(jwt.SigningMethodPS512, idTokenClaims).SignedString(s.privateKey)
		if err != nil {
			return fmt.Errorf("error creating id token")
		}

		s.validUsers[k].IDToken = idToken
	}

	return nil
}

func GetAccessTokenFor(userID string, sso *platform.SSO) (string, error) {
	p, ok := (*sso).(*mockSSO)
	if !ok {
		return "", fmt.Errorf("platform.SSO is not of type mockSSO")
	}

	for _, v := range p.validUsers {
		if v.UserInfo.Sub == userID {
			return v.AccessToken, nil
		}
	}

	return "", fmt.Errorf("user not found from mockSSO")
}

func GetIDTokenFor(userID string, sso *platform.SSO) (string, error) {
	p, ok := (*sso).(*mockSSO)
	if !ok {
		return "", fmt.Errorf("platform.SSO is not of type mockSSO")
	}

	for _, v := range p.validUsers {
		if v.UserInfo.Sub == userID {
			return v.IDToken, nil
		}
	}

	return "", fmt.Errorf("user not found from mockSSO")
}
func (s *mockSSO) GetUserByID(_ context.Context, id uuid.UUID) (*dto.UserInfo, error) {
	for _, v := range s.validUsers {
		if v.UserInfo.Sub == id.String() || v.UserInfo.ID == id.String() {
			return &v.UserInfo, nil
		}
	}

	return nil, fmt.Errorf("user not found")
}
func (s *mockSSO) GetUserByPhone(_ context.Context, phone string) (*dto.UserInfo, error) {
	for _, v := range s.validUsers {
		if v.UserInfo.Phone == phone {
			return &v.UserInfo, nil
		}
	}

	return nil, errors.ErrNoRecordFound.New("user not found")
}
func (s *mockSSO) GetUsersByID(_ context.Context, ids []uuid.UUID) ([]dto.UserInfo, error) {
	var users []dto.UserInfo

	for _, v := range ids {
		for _, y := range s.validUsers {
			if y.UserInfo.Sub == v.String() || y.UserInfo.ID == v.String() {
				users = append(users, y.UserInfo)
			}
		}
	}

	if len(users) == 0 {
		return nil, fmt.Errorf("users not found")
	}

	return users, nil
}
func (s *mockSSO) GetUsersByPhone(_ context.Context, phones []string) ([]dto.UserInfo, error) {
	var users []dto.UserInfo

	for _, v := range phones {
		for _, y := range s.validUsers {
			if y.UserInfo.Phone == v {
				users = append(users, y.UserInfo)
			}
		}
	}

	if len(users) == 0 {
		return nil, fmt.Errorf("users not found")
	}

	return users, nil
}
