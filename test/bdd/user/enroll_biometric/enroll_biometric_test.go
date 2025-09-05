package enrollbiometric

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"
	"testing"
	"time"

	"dev.azure.com/2f-capital/go-packages/utils.git"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type enrollBiometricTest struct {
	test.Instance
	apiTest                src.ApiTest
	pgxSeeder              seed.DB
	user                   map[string]any
	accessToken            string
	hasValidToken          bool
	enrollBiometricRequest dto.EnrollBiometricRequest
	previousBiometricID    uuid.UUID
	response               dto.BiometricDevice
	deviceID               string
	requestData            struct {
		DeviceName string `json:"device_name"`
		PublicKey  string `json:"public_key"`
		DeviceID   string `json:"device_id"`
	}
}

func TestEnrollBiometricDevice(t *testing.T) {
	m := &enrollBiometricTest{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	instance, cleanDB := test.Initiate("../../../../")
	m.Instance = instance
	m.Logger.Named("enroll-biometric-test")
	m.pgxSeeder = &test.PgxSeeder{
		DB: m.Conn,
	}
	m.apiTest.InitializeServer(m.Server)
	m.apiTest.RunTest(t, "enroll biometric device test",
		&src.TestOptions{
			Paths: []string{
				"feature/enroll_biometric.feature",
			},
		},
		m.InitializeScenario,
		func(ctx *godog.TestSuiteContext) {
			ctx.AfterSuite(func() {
				if err := cleanDB(); err != nil {
					t.Error(err)
				}
			})
		})
}

func (e *enrollBiometricTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^I have a valid user account$`, e.iHaveAValidUserAccount)
	ctx.Step(`^I am authenticated with a valid JWT token$`, e.iAmAuthenticatedWithAValidJWTToken)
	ctx.Step(`^I have not enrolled any biometric device before$`, e.iHaveNotEnrolledAnyBiometricDeviceBefore)
	ctx.Step(`^I try to enroll a biometric device with the following details:$`,
		e.iTryToEnrollABiometricDeviceWithTheFollowingDetails)
	ctx.Step(`^I submit biometric enroll request$`, e.iSubmitBiometricEnrollRequest)
	ctx.Step(`^the biometric device should be enrolled successfully$`,
		e.theBiometricDeviceShouldBeEnrolledSuccessfully)
	ctx.Step(`^I should receive a success response with biometric device data$`,
		e.iShouldReceiveASuccessResponseWithBiometricDeviceData)
	ctx.Step(`^the device status should be "([^"]*)"$`, e.theDeviceStatusShouldBe)
	ctx.Step(`^I have already enrolled a biometric device$`, e.iHaveAlreadyEnrolledABiometricDevice)
	ctx.Step(`^the previous device status should be "([^"]*)"$`, e.thePreviousDeviceStatusShouldBe)
	ctx.Step(`^the biometric device enrollment should fail$`, e.theBiometricDeviceEnrollmentShouldFail)
	ctx.Step(`^I should receive a validation error "([^"]*)"$`, e.iShouldReceiveAValidationError)
	ctx.Step(`^I do not have a valid JWT token$`, e.iDoNotHaveAValidJWTToken)
	ctx.Step(`^I should receive an unauthorized error$`, e.iShouldReceiveAnUnauthorizedError)
	ctx.Step(`^I already have deactivated biometric device$`, e.iAlreadyHaveDeactivatedBiometricDevice)
	ctx.Step(`^I try to enroll a new biometric device using the same device ID$`,
		e.iTryToEnrollANewBiometricDeviceUsingTheSameDeviceID)
	ctx.Step(`^the previous deactivated biometric device should be activated$`,
		e.thePreviousDeactivatedBiometricDeviceShouldBeActivated)
	ctx.Step(`^I already have an activated biometric device$`, e.iAlreadyHaveAnActivatedBiometricDevice)
	ctx.Step(`^I have cleared the device's local storage$`, func() error { return nil }) // No action needed
	ctx.Step(`^I should receive a newly generated public key$`, e.iShouldReceiveANewlyGeneratedPublicKey)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := e.PersistDB.TruncateTable(context.Background(), e.Logger,
			[]string{"users", "user_biometric_devices"})
		if err != nil {
			e.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		e.accessToken = ""
		e.previousBiometricID = uuid.Nil
		e.response = dto.BiometricDevice{}
		e.enrollBiometricRequest = dto.EnrollBiometricRequest{}
		e.previousBiometricID = uuid.Nil
		e.deviceID = ""

		return ctx, nil
	})
}

func (e *enrollBiometricTest) iHaveAValidUserAccount() error {
	return e.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           e.user,
	})
}

func (e *enrollBiometricTest) iAmAuthenticatedWithAValidJWTToken() error {
	user, ok := e.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	e.hasValidToken = true

	accessToken, err := sso.GetAccessTokenFor(user, &e.Platform.SSO)
	if err != nil {
		return err
	}

	e.accessToken = accessToken

	return nil
}

func (e *enrollBiometricTest) iHaveNotEnrolledAnyBiometricDeviceBefore() error {
	return nil
}

func (e *enrollBiometricTest) iTryToEnrollABiometricDeviceWithTheFollowingDetails(enroll *godog.Table) error {
	body, err := e.apiTest.ReadRow(enroll, nil, true)
	if err != nil {
		return err
	}

	if err := json.Unmarshal([]byte(body), &e.requestData); err != nil {
		e.Logger.Error(context.Background(),
			"unable to unmarshal enroll request fields", zap.Error(err))

		return err
	}

	e.enrollBiometricRequest = dto.EnrollBiometricRequest{
		DeviceName: e.requestData.DeviceName,
		PublicKey:  e.requestData.PublicKey,
	}

	requestBody, err := json.Marshal(e.enrollBiometricRequest)
	if err != nil {
		return err
	}

	e.apiTest.Body = string(requestBody)

	return nil
}

func (e *enrollBiometricTest) iSubmitBiometricEnrollRequest() error {
	e.apiTest.Method = http.MethodPost
	e.apiTest.URL = "/api/v2/auth/biometric/enroll"
	e.apiTest.SetHeader("Content-Type", "application/json")
	e.apiTest.SetHeader("X-Device-Fingerprint", e.requestData.DeviceID)
	e.apiTest.SetHeader("Authorization", "Bearer "+e.accessToken)

	e.apiTest.SendRequest()

	return nil
}

func (e *enrollBiometricTest) theBiometricDeviceShouldBeEnrolledSuccessfully() error {
	return e.apiTest.AssertStatusCode(http.StatusCreated)
}

func (e *enrollBiometricTest) iShouldReceiveASuccessResponseWithBiometricDeviceData() error {
	if err := e.apiTest.UnmarshalResponseBodyPath("data", &e.response); err != nil {
		return err
	}

	return utils.StructEqual(e.response, e.requestData, []string{
		"DeviceName",
		"PublicKey",
		"DeviceID",
	})
}

func (e *enrollBiometricTest) theDeviceStatusShouldBe(status string) error {
	if string(e.response.Status) != status {
		return fmt.Errorf("expected biometric status should be %v, but got %v", status, string(e.response.Status))
	}

	return nil
}

func (e *enrollBiometricTest) iHaveAlreadyEnrolledABiometricDevice() error {
	e.previousBiometricID = uuid.New()

	ssoID, ok := e.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("sso id not found")
	}

	biometricDevice := seed.Seed{
		Name: "user_biometric_devices",
		DB:   e.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "user_biometric_devices",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":               e.previousBiometricID,
				"user_sso_id":      ssoID,
				"device_name":      "sumsung A23",
				"device_id":        "6f1d2c3a4b5e7f49",
				"public_key":       "RIBIjANBgkqh4849w0BAQEFAAOCAQ8AMIIBCgKCAQEA...",
				"status":           constant.StatusActive,
				"biometric_set_at": time.Now(),
			},
		},
	}

	if err := biometricDevice.Feed(); err != nil {
		e.Logger.Error(context.Background(),
			"error unable to seed test biometric device", zap.Error(err))

		return err
	}

	return nil
}

func (e *enrollBiometricTest) thePreviousDeviceStatusShouldBe(status string) error {
	var previousStatus string
	if err := e.Instance.Conn.QueryRow(
		context.Background(), "SELECT status FROM user_biometric_devices WHERE id = $1",
		e.previousBiometricID).Scan(&previousStatus); err != nil {
		return err
	}

	if previousStatus != status {
		return fmt.Errorf("expected biometric status should be %v, but got %v", status, string(e.response.Status))
	}

	return nil
}

func (e *enrollBiometricTest) theBiometricDeviceEnrollmentShouldFail() error {
	if err := e.apiTest.AssertStatusCode(http.StatusBadRequest); err != nil {
		return err
	}

	return nil
}

func (e *enrollBiometricTest) iShouldReceiveAValidationError(expectedError string) error {
	return e.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", expectedError)
}

func (e *enrollBiometricTest) iDoNotHaveAValidJWTToken() error {
	e.accessToken = ""

	return nil
}

func (e *enrollBiometricTest) iShouldReceiveAnUnauthorizedError() error {
	if err := e.apiTest.AssertStatusCode(http.StatusUnauthorized); err != nil {
		return err
	}

	return nil
}

func (e *enrollBiometricTest) iAlreadyHaveDeactivatedBiometricDevice() error {
	e.previousBiometricID = uuid.New()

	ssoID, ok := e.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("sso id not found")
	}

	e.deviceID = "6f1d2c3a4b5e7f49"
	e.enrollBiometricRequest = dto.EnrollBiometricRequest{
		DeviceName: "sumsung A23",
		PublicKey:  "NEWPUBLICKEYIBIjANBgkqh4849w0BAQEFAAOCAQ8AMIIBCgKCAQEA...",
	}
	biometricDevice := seed.Seed{
		Name: "user_biometric_devices",
		DB:   e.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "user_biometric_devices",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":               e.previousBiometricID,
				"user_sso_id":      ssoID,
				"device_name":      e.enrollBiometricRequest.DeviceName,
				"device_id":        e.deviceID,
				"public_key":       "RIBIjANBgkqh4849w0BAQEFAAOCAQ8AMIIBCgKCAQEA...",
				"status":           constant.StatusInactive,
				"biometric_set_at": time.Now(),
			},
		},
	}

	if err := biometricDevice.Feed(); err != nil {
		e.Logger.Error(context.Background(),
			"error unable to seed test biometric device", zap.Error(err))

		return err
	}

	body, err := json.Marshal(e.enrollBiometricRequest)
	if err != nil {
		return err
	}

	e.apiTest.Body = string(body)

	return nil
}

func (e *enrollBiometricTest) iTryToEnrollANewBiometricDeviceUsingTheSameDeviceID() error {
	e.apiTest.Method = http.MethodPost
	e.apiTest.URL = "/api/v2/auth/biometric/enroll"
	e.apiTest.SetHeader("Content-Type", "application/json")
	e.apiTest.SetHeader("X-Device-Fingerprint", e.deviceID)
	e.apiTest.SetHeader("Authorization", "Bearer "+e.accessToken)

	e.apiTest.SendRequest()

	return nil
}

func (e *enrollBiometricTest) thePreviousDeactivatedBiometricDeviceShouldBeActivated() error {
	if err := e.apiTest.UnmarshalResponseBodyPath("data", &e.response); err != nil {
		return err
	}

	if e.response.Status != constant.StatusActive {
		return fmt.Errorf("expected to get status %v, but got %v",
			string(constant.StatusActive), string(e.response.Status))
	}

	return utils.StructEqual(e.response, e.enrollBiometricRequest, []string{
		"DeviceName",
		"PublicKey",
	})
}

func (e *enrollBiometricTest) iAlreadyHaveAnActivatedBiometricDevice() error {
	e.previousBiometricID = uuid.New()

	ssoID, ok := e.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("sso id not found")
	}

	e.deviceID = "6f1d2c3a4b5e7f49"
	e.enrollBiometricRequest = dto.EnrollBiometricRequest{
		DeviceName: "sumsung A23",
		PublicKey:  "NEWPUBLICKEYIBIjANBgkqh4849w0BAQEFAAOCAQ8AMIIBCgKCAQEA...",
	}
	biometricDevice := seed.Seed{
		Name: "user_biometric_devices",
		DB:   e.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "user_biometric_devices",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":               e.previousBiometricID,
				"user_sso_id":      ssoID,
				"device_name":      e.enrollBiometricRequest.DeviceName,
				"device_id":        e.deviceID,
				"public_key":       "RIBIjANBgkqh4849w0BAQEFAAOCAQ8AMIIBCgKCAQEA...",
				"status":           constant.StatusActive,
				"biometric_set_at": time.Now(),
			},
		},
	}

	if err := biometricDevice.Feed(); err != nil {
		e.Logger.Error(context.Background(),
			"error unable to seed test biometric device", zap.Error(err))

		return err
	}

	body, err := json.Marshal(e.enrollBiometricRequest)
	if err != nil {
		return err
	}

	e.apiTest.Body = string(body)

	return nil
}

func (e *enrollBiometricTest) iShouldReceiveANewlyGeneratedPublicKey() error {
	if err := e.apiTest.UnmarshalResponseBodyPath("data", &e.response); err != nil {
		return err
	}

	if e.response.PublicKey != e.enrollBiometricRequest.PublicKey {
		return fmt.Errorf("expected to get public key %v, but got %v",
			e.enrollBiometricRequest.PublicKey, e.response.PublicKey)
	}

	if e.response.ID.String() != e.previousBiometricID.String() {
		return fmt.Errorf("expected to get the same biometric id %v, but got %v",
			e.previousBiometricID.String(), e.response.ID.String())
	}

	return nil
}
