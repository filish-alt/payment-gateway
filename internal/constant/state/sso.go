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

func (m SSOConfig) Validate() error {
	return validation.ValidateStruct(&m,
		validation.Field(&m.AccessToken, validation.Required.Error("access_token is required")),
		validation.Field(&m.UserInfoURL, validation.Required.Error("user_info_url is required")),
		validation.Field(&m.ClientID, validation.Required.Error("client_id is required")),
		validation.Field(&m.ClientSecret, validation.Required.Error("client_secret is required")),
		validation.Field(&m.RsID, validation.Required.Error("rs_id is required")),
		validation.Field(&m.RsSecret, validation.Required.Error("rs_secret is required")),
		validation.Field(&m.UserByPhoneURL, validation.Required.Error("user_by_phone_url is required")),
		validation.Field(&m.UserByIDURL, validation.Required.Error("user_by_id_url is required")),
		validation.Field(&m.UsersByPhoneURL, validation.Required.Error("users_by_phone_url is required")),
		validation.Field(&m.UsersByIDURL, validation.Required.Error("users_by_id_url is required")),
	)
}
