package auth

import (
	"context"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"
	"paymentgateway/platform"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type auth struct {
	log logit.Logger
	// companyUsersPersistence
	sso             platform.SSO
	userpersistance storage.Users
}

func Init(log logit.Logger,
	sso platform.SSO,
	userpersistance storage.Users) module.Auth {
	return &auth{
		log:             log,
		sso:             sso,
		userpersistance: userpersistance,
	}
}
func (a *auth) Token(ctx context.Context, tokenRequest *dto.SSOTokenRequest) (*dto.SSOTokenResponse, bool, error) {
	// get access token from sso
	token, err := a.sso.Token(ctx, tokenRequest)
	if err != nil {
		return nil, false, err
	}

	// get userinfo from sso
	userInfo, err := a.sso.UserInfo(ctx, token.AccessToken)
	if err != nil {
		return nil, false, err
	}
	//TODO: check if usesr exists
	ok, err := a.userpersistance.CheckIfUserExists(ctx, userInfo.Sub)
	if err != nil {
		return nil, false, err
	}
	if !ok { // if user does not exis
		_, err := a.userpersistance.CreateUsers(ctx, userInfo.Sub)
		if err != nil {
			return nil, false, err
		}
		// TODO: Assign Role to user
		return token, true, nil
	}
	// TODO: if user exists return tokenresonse

	return token, false, nil
}
