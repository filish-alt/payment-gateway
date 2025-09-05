package dto

import "errors"

// SSOTokenRequest is the request model to ask the sso server for an access token
type SSOTokenRequest struct {
	// RefreshToken is the refresh token to be used for updating an expired access token.
	RefreshToken string `json:"refresh_token"`
	// Code is the code from the code grant flow to request an access token for.
	// this is for new logins.
	Code string `json:"code"`
	// RedirectURL is the redirect url used for the authorization flow.
	// it is required for security purposes.
	RedirectURI string `json:"redirect_uri"`
	// GrantType is the type of grant to be used for getting an access token.
	// currently it can only be one of the following
	//
	// - refresh_token
	//
	// - authorization_code
	GrantType string `json:"grant_type"`
}

func (sso *SSOTokenRequest) Validate() error {
	if sso.RefreshToken != "" && sso.GrantType != "refresh_token" {
		return errors.New(" Grant Type and token request mismatch")
	} else if sso.Code != "" && sso.GrantType != "authorization_code" {
		return errors.New(" Grant Type and token request mismatch")
	} else if sso.Code == "" && sso.RefreshToken == "" {
		return errors.New(" both Authorization Code and Refresh token Can not be empty")
	}

	return nil
}

// SSOTokenResponse is the access token response from the sso server.
type SSOTokenResponse struct {
	// AccessToken is the access token to use.
	AccessToken string `json:"access_token"`
	// RefreshToken is the new refresh token.
	RefreshToken string `json:"refresh_token"`
	// IdToken is the identification token for the user.
	IDToken string `json:"id_token"`
	// is new user
	IsNewUser bool `json:"is_new_user"`
}

// UserInfo is the user data that is returned from the sso server on the `userinfo` endpoint
type UserInfo struct {
	// Sub is unique and never reassigned identifier within for the End-User
	Sub string `json:"sub,omitempty"`
	// ID is the same as Sub
	ID string `json:"id,omitempty"`
	// FirstName is the first name of the user.
	FirstName string `json:"first_name,omitempty"`
	// MiddleName is the middle name of the user.
	MiddleName string `json:"middle_name,omitempty"`
	// LastName is the last name of the user.
	LastName string `json:"last_name,omitempty"`
	// Email is the email of the user.
	Email string `json:"email,omitempty"`
	// Phone is the phone of the user.
	Phone string `json:"phone,omitempty"`
	// Gender is the gender of the user.
	Gender string `json:"gender,omitempty"`
	// status is the status of the user.
	Status string `json:"status,omitempty"`
	// ProfilePicture is the profile image url for the user
	ProfilePicture string `json:"profile_picture,omitempty"`
}
