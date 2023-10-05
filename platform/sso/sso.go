package sso

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/google/uuid"
	"gitlab.com/2ftimeplc/2fbackend/httpclient"
	"go.uber.org/zap"
)

type sso struct {
	log       logit.Logger
	SSOConfig state.SSOConfig
	httpclient.HttpClient
}

func InitSSO(log logit.Logger, SSOConfig state.SSOConfig) platform.SSO {
	return &sso{
		HttpClient: httpclient.InitHttpClient(),
		log:        log,
		SSOConfig:  SSOConfig,
	}
}

func (s *sso) Token(ctx context.Context, tokenRequest *dto.SSOTokenRequest) (*dto.SSOTokenResponse, error) {
	// send request for the token endpoint and get token response
	response := struct {
		Data dto.SSOTokenResponse `json:"data"`
	}{}

	res, err := DoRequest(ctx, http.MethodPost, s.SSOConfig.AccessToken,
		tokenRequest, &response, func(req *http.Request) error {
			req.SetBasicAuth(s.SSOConfig.ClientID, s.SSOConfig.ClientSecret)
			req.Header.Add("Content-Type", "application/json")
			return nil
		})
	if err != nil {
		s.log.Error(ctx, "error while sending request for sso token request")
		err := errors.ErrSSOAuthenticationFailed.Wrap(err, "failed to send sso token request")
		return nil, err
	}

	if res.StatusCode != http.StatusOK {
		s.log.Warn(ctx,
			"sso returned non-ok status for access token request",
			zap.Any("token-request", tokenRequest),
			zap.Int("status-code", res.StatusCode))
		err := errors.ErrSSOAuthenticationFailed.New("invalid access token request response status")
		return nil, err
	}

	return &response.Data, nil
}

func (s *sso) UserInfo(ctx context.Context, accessToken string) (*dto.UserInfo, error) {
	// send request for the userinfo endpoint and get token response
	response := struct {
		Data dto.UserInfo `json:"data"`
	}{}

	res, err := DoRequest(ctx, http.MethodGet, s.SSOConfig.UserInfoURL, nil, &response, func(req *http.Request) error {
		req.Header.Add("Content-Type", "application/json")
		req.Header.Add("Authorization", "Bearer "+accessToken)
		return nil
	})
	if err != nil {
		s.log.Error(ctx, "error while sending request for sso user-info request")
		err := errors.ErrSSOAuthenticationFailed.Wrap(err, "failed to send sso user-info request")
		return nil, err
	}

	if res.StatusCode != http.StatusOK {
		s.log.Warn(ctx,
			"sso returned non-ok status for user-info request",
			zap.Any("access-token", accessToken),
			zap.Int("status-code", res.StatusCode))
		err := errors.ErrSSOAuthenticationFailed.New("invalid user-info request response status")
		return nil, err
	}

	return &response.Data, nil
}

func (s *sso) GetUserByID(ctx context.Context, userID uuid.UUID) (*dto.UserInfo, error) {
	response := struct {
		Data dto.UserInfo `json:"data"`
	}{}

	res, err := DoRequest(ctx, http.MethodGet, s.SSOConfig.UserByIDURL, nil, &response, func(req *http.Request) error {
		req.Header.Add("Content-Type", "application/json")
		req.Header.Add("Authorization",
			"Basic "+base64.StdEncoding.EncodeToString([]byte(s.SSOConfig.RsID+":"+s.SSOConfig.RsSecret)))
		query := req.URL.Query()
		query.Add("id", userID.String())
		req.URL.RawQuery = query.Encode()
		return nil
	})
	if err != nil {
		err := errors.ErrSSOError.Wrap(err, "failed user by user id data request to sso")
		s.log.Error(ctx, "error while sending user by user id data request to sso", zap.Error(err))
		return nil, err
	}

	if res.StatusCode != http.StatusOK {
		if res.StatusCode == http.StatusNotFound {
			err := errors.ErrResourceNotFound.New("user not found")
			s.log.Info(ctx, "user not found", zap.Error(err), zap.Any("user-id", userID))
			return nil, err
		}

		err := errors.ErrSSOError.New("invalid user by user id response status")
		s.log.Error(ctx,
			"sso returned non-ok status for user by user id data request",
			zap.Int("status-code", res.StatusCode),
			zap.Any("user-id", userID),
			zap.Error(err),
		)
		return nil, err
	}

	return &response.Data, nil
}
func (s *sso) GetUserByPhone(ctx context.Context, phone string) (*dto.UserInfo, error) {
	response := struct {
		Data dto.UserInfo `json:"data"`
	}{}
	res, err := DoRequest(ctx, http.MethodGet, s.SSOConfig.UserByPhoneURL, nil, &response,
		func(req *http.Request) error {
			req.Header.Add("Content-Type", "application/json")
			req.Header.Add("Authorization",
				"Basic "+base64.StdEncoding.EncodeToString([]byte(s.SSOConfig.RsID+":"+s.SSOConfig.RsSecret)))
			query := req.URL.Query()
			query.Add("phone", phone)
			req.URL.RawQuery = query.Encode()
			return nil
		})
	if err != nil {
		err := errors.ErrSSOError.Wrap(err, "failed user by phone data request to sso")
		s.log.Error(ctx, "error while sending user by phone data request to sso", zap.Error(err))
		return nil, err
	}

	if res.StatusCode != http.StatusOK {
		if res.StatusCode == http.StatusNotFound {
			err := errors.ErrResourceNotFound.New("user not found")
			s.log.Info(ctx, "user not found", zap.Error(err), zap.Any("phone", phone))
			return nil, err
		}

		err := errors.ErrSSOError.New("invalid user by phone response status")
		s.log.Error(ctx,
			"sso returned non-ok status for user by phone data request",
			zap.Int("status-code", res.StatusCode),
			zap.Any("phone", phone),
			zap.Error(err),
		)
		return nil, err
	}

	return &response.Data, nil
}
func (s *sso) GetUsersByID(ctx context.Context, ids []uuid.UUID) ([]dto.UserInfo, error) {
	response := struct {
		Data struct {
			IDS []dto.UserInfo `json:"ids"`
		} `json:"data"`
	}{}

	res, err := DoRequest(ctx, http.MethodPost, s.SSOConfig.UsersByIDURL, map[string]interface{}{
		"ids": ids,
	}, &response, func(req *http.Request) error {
		req.Header.Add("Content-Type", "application/json")
		req.Header.Add("Authorization",
			"Basic "+base64.StdEncoding.EncodeToString([]byte(s.SSOConfig.RsID+":"+s.SSOConfig.RsSecret)))
		return nil
	})
	if err != nil {
		err := errors.ErrSSOError.Wrap(err, "failed users by user id data request to sso")
		s.log.Error(ctx, "error while sending users by user id data request to sso", zap.Error(err))
		return nil, err
	}

	if res.StatusCode != http.StatusOK {
		if res.StatusCode == http.StatusNotFound {
			err := errors.ErrResourceNotFound.New("user not found")
			s.log.Info(ctx, "user not found", zap.Error(err), zap.Any("ids", ids))
			return nil, err
		}

		err := errors.ErrSSOError.New("invalid users by id response status")
		s.log.Error(ctx,
			"sso returned non-ok status for user by phone data request",
			zap.Int("status-code", res.StatusCode),
			zap.Any("ids", ids),
			zap.Error(err),
		)
		return nil, err
	}

	return response.Data.IDS, nil
}
func (s *sso) GetUsersByPhone(ctx context.Context, phones []string) ([]dto.UserInfo, error) {
	response := struct {
		Data struct {
			Phones []dto.UserInfo `json:"phones"`
		} `json:"data"`
	}{}

	res, err := DoRequest(ctx, http.MethodPost, s.SSOConfig.UsersByPhoneURL, map[string]interface{}{
		"phones": phones,
	}, &response, func(req *http.Request) error {
		req.Header.Add("Content-Type", "application/json")
		req.Header.Add("Authorization",
			"Basic "+base64.StdEncoding.EncodeToString([]byte(s.SSOConfig.RsID+":"+s.SSOConfig.RsSecret)))
		return nil
	})
	if err != nil {
		err := errors.ErrSSOError.Wrap(err, "failed users by phone data request to sso")
		s.log.Error(ctx, "error while sending users by phone data request to sso", zap.Error(err))
		return nil, err
	}

	if res.StatusCode != http.StatusOK {
		if res.StatusCode == http.StatusNotFound {
			err := errors.ErrResourceNotFound.New("users not found")
			s.log.Info(ctx, "users not found", zap.Error(err), zap.Any("phones", phones))
			return nil, err
		}

		err := errors.ErrSSOError.New("invalid users by phone response status")
		s.log.Error(ctx,
			"sso returned non-ok status for users by phone data request",
			zap.Int("status-code", res.StatusCode),
			zap.Any("phones", phones),
			zap.Error(err),
		)
		return nil, err
	}

	return response.Data.Phones, nil
}
func DoRequest(ctx context.Context,
	method, url string, body,
	response any, setReq func(req *http.Request) error) (*http.Response, error) {
	var requestBody io.Reader

	if body != nil {
		bodyJSON, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		requestBody = bytes.NewBuffer([]byte(bodyJSON))
	}

	req, err := http.NewRequestWithContext(ctx, method, url, requestBody)
	if err != nil {
		return nil, err
	}

	if setReq != nil {
		err = setReq(req)
		if err != nil {
			return nil, err
		}
	}

	client := http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	if response == nil {
		return res, nil
	}

	resData, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	err = json.Unmarshal(resData, &response)
	return res, err
}
