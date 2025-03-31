package list

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/permission"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"

	"go.uber.org/zap"
)

type CreateActivityLog struct {
	// ID is the unique identifier for the activity log.
	// example: 550e8400-e29b-41d4-a716-446655440000
	ID uuid.UUID `json:"id"`

	// MerchantID is the unique identifier for the merchant responsible for this activity log.
	// This field is optional. For direct API calls using secret credentials or system admin calls,
	// this may be omitted.
	// example: 550e8400-e29b-41d4-a716-446655440000
	MerchantID uuid.UUID `json:"merchant_id,omitempty"`

	// Domain indicates the source of the activity log.
	// Valid values might include "merchant", "system", "checkout", etc.
	// example: merchant
	Domain string `json:"domain" example:"merchant"`

	// UserID is the unique identifier for the user responsible for this activity log.
	// This field is optional and may be null when not applicable (for example, in direct API calls).
	// example: 550e8400-e29b-41d4-a716-446655440000
	UserID string `json:"user_id,omitempty"`

	// Action is the HTTP method used in the request.
	// example: POST
	Action string `json:"action" example:"POST" description:"HTTP method used for the request"`

	// RequestObject contains the JSON payload of the request.
	// example: {"order_id": "12345", "amount": 100.0}
	RequestObject map[string]any `json:"request_object,omitempty" description:"JSON payload of the request"`

	// ResponseObject contains the JSON payload of the response.
	// example: {"status": "success", "order_id": "12345"}
	ResponseObject map[string]any `json:"response_object,omitempty" description:"JSON payload of the response"`

	// URL is the endpoint URL that was accessed.
	// example: https://api.example.com/v1/payment
	URL string `json:"url" example:"https://api.example.com/v1/payment" description:"URL of the request"`

	// IPAddress is the IP address of the client that initiated the request.
	// example: 192.168.1.1
	IPAddress string `json:"ip_address" example:"192.168.1.1" description:"IP address of the client"`
	// UserAgent is the raw User-Agent string from the request.
	// example: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML,
	// like Gecko) Chrome/90.0.4430.212 Safari/537.36
	UserAgent string `json:"user_agent" example:"Mozilla/5.0"`

	// Browser is the parsed browser name.
	// example: Chrome
	Browser string `json:"browser,omitempty" example:"Chrome" description:"Name of the browser parsed from the User-Agent"`

	// OS is the parsed operating system.
	// example: Windows
	OS string `json:"os,omitempty" example:"Windows" description:"Operating system parsed from the User-Agent"`

	// DeviceType is the type of device (e.g. Desktop, Mobile).
	// example: Desktop
	DeviceType string `json:"device_type,omitempty" example:"Desktop"`

	// DeviceModel is the device model provided by the client.
	// example: Dell XPS 15
	DeviceModel string `json:"device_model,omitempty" example:"Dell XPS 15"`

	// AppVersion is the version of the client application.
	// example: 1.0.0
	AppVersion string `json:"app_version,omitempty" example:"1.0.0" description:"Version of the application if applicable"`

	// OSVersion is the full operating system version.
	// example: Windows 10 Pro 21H2
	OSVersion string `json:"os_version,omitempty" example:"Windows 10 Pro 21H2"`
}
type getListofActivityLog struct {
	test.Instance
	apiTest     src.ApiTest
	pgxSeeder   seed.DB
	merchant    dto.Merchant
	activityLog []CreateActivityLog
	user        map[string]any
	acc         string
}

func TestGetActivityLogs(t *testing.T) {
	p := &getListofActivityLog{}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Instance.Logger.Named("get-activitylog-list-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Instance.Conn,
	}
	p.apiTest.InitializeServer(p.Instance.Server)
	p.apiTest.RunTest(t, "get activitylog-list-test",
		&src.TestOptions{
			Paths: []string{
				"features/activitylog.feature",
			},
		},
		p.InitializeScenario,
		func(ctx *godog.TestSuiteContext) {
			ctx.AfterSuite(func() {
				if err := cleanDB(); err != nil {
					t.Error(err)
				}
			})
		})

}
func (s *getListofActivityLog) iAmLoggedInAsAMerchantUser() error {
	var err error
	user, ok := s.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	s.acc, err = sso.GetAccessTokenFor(user, &s.Platform.SSO)
	return err
}

func (s *getListofActivityLog) iHaveThePermission(perm string) error {
	user, ok := s.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := s.merchant.ID.String()
	_, err := s.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})
	if err != nil {
		return err
	}
	return nil
}
func (s *getListofActivityLog) thereAreAListOfRegisteredActivityLogs(activityLog *godog.Table) error {
	s.user = map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}
	err := s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           s.user,
	})
	if err != nil {
		return err
	}
	body, err := s.apiTest.ReadRows(activityLog, nil, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &s.activityLog)
	if err != nil {
		return err
	}
	//seed test merchant data
	s.merchant = dto.Merchant{
		ID:              uuid.New(),
		Name:            "Twof Capital",
		Email:           "test@twofcapital.com",
		PhoneNumber:     "251988888888",
		Address:         "Bole, Addis Ababa, Ethiopia",
		MerchantName:    "test one merchant",
		LicenseDocument: "testmerchant.jpg",
		LicenseNumber:   "123456789",
		TINNumber:       "123456789",
		Secret:          "test12",
		Logo:            "test.merchant.jpg",
		Recurring:       "twofcapital.com",
		Detail:          "this is test merchant info",
		ReturnURL:       "https://twofcapital.com",
		CallbackURL:     "https://twofcapital.com",
		Status:          constant.StatusActive,
	}
	err = s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           s.merchant,
	})
	if err != nil {
		s.Instance.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}
	if err := s.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: s.merchant.ID.String(),
		DomainID:   s.State.AuthDomains.Merchant.ID,
	}); err != nil {
		return err
	}
	//seed payment methods
	for _, v := range s.activityLog {
		v.MerchantID = s.merchant.ID
		user, ok := s.user["sso_id"].(string)
		if !ok {
			return fmt.Errorf("invalid user id")
		}
		v.UserID = user
		if _, err := s.Instance.Module.ActivityLog.CreateActivityLog(context.Background(),
			dto.CreateActivityLog{
				MerchantID:     v.MerchantID,
				UserID:         v.UserID,
				Domain:         s.State.AuthDomains.Merchant.ID,
				Action:         v.Action,
				URL:            v.URL,
				RequestObject:  v.RequestObject,
				ResponseObject: v.ResponseObject,
				DeviceInfo: dto.DeviceInfo{
					UserAgent:   v.UserAgent,
					DeviceType:  v.DeviceType,
					DeviceModel: v.DeviceModel,
					OS:          v.OS,
					OSVersion:   v.OSVersion,
					Browser:     v.Browser,
					AppVersion:  v.AppVersion,
				},
			}); err != nil {
			s.Instance.Logger.Error(context.Background(),
				"error unable to seed test activity log", zap.Error(err))
			return err
		}
	}
	return nil
}
func (s *getListofActivityLog) theUserSendsGetActivitylogListRequest() error {
	s.apiTest.URL = fmt.Sprintf("/v2/merchants/%s/activity-log", s.merchant.ID.String())
	s.apiTest.Method = http.MethodGet
	s.apiTest.SetHeader("Content-Type", "application/json")
	s.apiTest.SetHeader("Authorization", "Bearer "+s.acc)
	s.apiTest.SendRequest()
	return nil
}

func (s *getListofActivityLog) theUserShouldGetTheListOfActivitylogs() error {
	if err := s.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	activityLog := []dto.ActivityLog{}
	err := s.apiTest.UnmarshalResponseBodyPath("data", &activityLog)
	if err != nil {
		er := errors.ErrInternalServerError.Wrap(err,
			"unable to unmarshal activity log list response")
		s.Instance.Logger.Error(context.Background(),
			"unable to unmarshal activity log list response", zap.Error(er))
		return err
	}
	if len(s.activityLog) != len(activityLog) {
		s.Logger.Error(context.Background(), "invalid activity log")
		return err
	}

	return nil
}
func (s *getListofActivityLog) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		s.apiTest.SetHeader("Content-Type", "application/json")
		return ctx, nil
	})
	ctx.Step(`^I am logged in as a merchant user$`, s.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, s.iHaveThePermission)
	ctx.Step(`^the user sends get activitylog list request$`, s.theUserSendsGetActivitylogListRequest)
	ctx.Step(`^the user should get the list of activitylogs$`, s.theUserShouldGetTheListOfActivitylogs)
	ctx.Step(`^there are a list of registered activity logs:$`, s.thereAreAListOfRegisteredActivityLogs)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := s.Instance.PersistDB.TruncateTable(context.Background(), s.Instance.Logger,
			[]string{"activity_logs", "users", "customers", "merchants"})
		if err != nil {
			s.Instance.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}
		s.user = nil
		return ctx, nil
	})
}
