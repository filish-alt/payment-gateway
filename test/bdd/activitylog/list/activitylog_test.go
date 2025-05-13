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

type getListofActivityLog struct {
	test.Instance
	apiTest     src.ApiTest
	pgxSeeder   seed.DB
	merchant    dto.Merchant
	activityLog []dto.ActivityLog
	user        map[string]any
	acc         string
}

func TestGetActivityLogs(t *testing.T) {
	p := &getListofActivityLog{}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Logger.Named("get-activitylog-list-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Conn,
	}
	p.apiTest.InitializeServer(p.Server)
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
		s.Logger.Error(context.Background(),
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
		fmt.Println("method", v.Action)
		if _, err := s.Module.ActivityLog.CreateActivityLog(context.Background(),
			dto.ActivityLog{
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
				Status:    v.Status,
				IPAddress: v.IPAddress,
			}); err != nil {
			s.Logger.Error(context.Background(),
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
		s.Logger.Error(context.Background(),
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
		err := s.PersistDB.TruncateTable(context.Background(), s.Logger,
			[]string{"activity_logs", "users", "customers", "merchants"})
		if err != nil {
			s.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}
		s.user = nil
		return ctx, nil
	})
}
