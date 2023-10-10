package state

import validation "github.com/go-ozzo/ozzo-validation/v4"

type SSOConfig struct {
	AccessToken     string `json:"access_token"`
	UserInfoURL     string `json:"user_info_url"`
	ClientID        string `json:"client_id"`
	ClientSecret    string `json:"client_secret"`
	RsID            string `json:"rs_id"`
	RsSecret        string `json:"rs_secret"`
	UserByPhoneURL  string `json:"user_by_phone_url"`
	UserByIDURL     string `json:"user_by_idurl"`
	UsersByPhoneURL string `json:"users_by_phone_url"`
	UsersByIDURL    string `json:"users_by_idurl"`
}

func (s SSOConfig) Validate() error {
	return validation.ValidateStruct(&s,
		validation.Field(&s.AccessToken, validation.Required.Error("access_token is required")),
		validation.Field(&s.UserInfoURL, validation.Required.Error("user_info_url is required")),
		validation.Field(&s.ClientID, validation.Required.Error("client_id is required")),
		validation.Field(&s.ClientSecret, validation.Required.Error("client_secret is required")),
		validation.Field(&s.RsID, validation.Required.Error("rs_id is required")),
		validation.Field(&s.RsSecret, validation.Required.Error("rs_secret is required")),
		validation.Field(&s.UserByPhoneURL, validation.Required.Error("user_by_phone_url is required")),
		validation.Field(&s.UserByIDURL, validation.Required.Error("user_by_id_url is required")),
		validation.Field(&s.UsersByPhoneURL, validation.Required.Error("users_by_phone_url is required")),
		validation.Field(&s.UsersByIDURL, validation.Required.Error("users_by_id_url is required")),
	)
}
