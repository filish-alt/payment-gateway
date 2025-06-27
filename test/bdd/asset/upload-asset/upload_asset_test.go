package uploadasset

import (
	"bytes"
	"context"
	"fmt"
	"mime/multipart"
	"net/http"
	"os"
	"path"
	"testing"

	"paymentgateway/internal/constant/model/response"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/platform/utils"
	"paymentgateway/test"

	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"github.com/cucumber/godog"
)

type uploadAssetTest struct {
	test.Instance
	apiTest   src.ApiTest
	assetType string
	buffer    *bytes.Buffer
	writer    *multipart.Writer
	pgxSeeder *test.PgxSeeder
	user      map[string]any
}

func TestUploadAsset(t *testing.T) {
	l := &uploadAssetTest{
		user: map[string]any{
			"id":     "7a628b40-8a65-4f6d-9a45-46b825feb4cb",
			"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
		},
	}
	instance, dbCleanUp := test.Initiate("../../../../")
	l.Instance = instance
	l.apiTest.InitializeServer(l.Server)
	l.pgxSeeder = &test.PgxSeeder{
		DB: l.Conn,
	}
	l.apiTest.Method = http.MethodPost
	l.apiTest.URL = "/api/v2/assets"
	l.apiTest.RunTest(t,
		"upload asset test",
		&src.TestOptions{
			Paths: []string{"features/upload_asset.feature"},
		},
		l.InitializeScenario,
		func(ctx *godog.TestSuiteContext) {
			ctx.AfterSuite(func() {
				if err := dbCleanUp(); err != nil {
					t.Error(err)
				}
			})
		},
	)
}

// background
func (u *uploadAssetTest) iAmALoggedInUser() error {
	err := u.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           u.user,
	})
	if err != nil {
		return err
	}

	acc, err := sso.GetAccessTokenFor("cef6dd6d-9a45-4f76-b43c-db73561e6a14", &u.Platform.SSO)
	u.apiTest.SetHeader("Authorization", "Bearer "+acc)

	return err
}
func (u *uploadAssetTest) assetUploadingHasTheFollowingConfigurations(_ *godog.Table) error {
	return nil // met with viper configuration file
}

// given
func (u *uploadAssetTest) iHaveSelectedTheAssetWithType(assetName, assetType string) error {
	body, writer, err := utils.PrepareMultipartFormFile("./samples/"+assetName, "asset")
	if err != nil {
		return err
	}

	if err := writer.WriteField("type", assetType); err != nil {
		return err
	}

	if err := writer.Close(); err != nil {
		return err
	}

	u.buffer = body
	u.writer = writer
	u.assetType = assetType

	return err
}

// when
func (u *uploadAssetTest) iUploadTheAsset() error {
	u.apiTest.Body = u.buffer.String()
	u.apiTest.SetHeader("Content-Type", u.writer.FormDataContentType())
	u.apiTest.SendRequest()

	return nil
}

// then @success
func (u *uploadAssetTest) iShouldReceiveTheNameOfTheAsset() error {
	if err := u.apiTest.AssertStatusCode(http.StatusCreated); err != nil {
		return err
	}

	return u.apiTest.AssertColumnExists("data")
}

func (u *uploadAssetTest) theAssetShouldBeUploaded() error {
	var res response.Response

	err := u.apiTest.UnmarshalResponseBody(&res)
	if err != nil {
		return err
	}

	fileName, ok := res.Data.(string)
	if !ok {
		return fmt.Errorf("non string file name")
	}

	file, err := os.Open(path.Join("..", "..", "..", "..", "assets", u.assetType, fileName))
	if err != nil {
		return err
	}

	_, fileName = path.Split(file.Name())

	return u.apiTest.AssertEqual(fileName, fmt.Sprintf("%v", res.Data))
}

// then @failure
func (u *uploadAssetTest) myRequestShouldFailWith(msg string) error {
	if err := u.apiTest.AssertStatusCode(http.StatusBadRequest); err != nil {
		return err
	}

	if err := u.apiTest.AssertStringValueOnPathInResponse("error.message", msg); err != nil {
		if err := u.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", msg); err != nil {
			return err
		}
	}

	return nil
}

func (u *uploadAssetTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^asset uploading has the following configurations$`, u.assetUploadingHasTheFollowingConfigurations)
	ctx.Step(`^I am a logged in user$`, u.iAmALoggedInUser)
	ctx.Step(`^I have selected the asset "([^"]*)" with type "([^"]*)"$`, u.iHaveSelectedTheAssetWithType)
	ctx.Step(`^I should receive the name of the asset$`, u.iShouldReceiveTheNameOfTheAsset)
	ctx.Step(`^I upload the asset$`, u.iUploadTheAsset)
	ctx.Step(`^my request should fail with "([^"]*)"$`, u.myRequestShouldFailWith)
	ctx.Step(`^the asset should be uploaded$`, u.theAssetShouldBeUploaded)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := u.pgxSeeder.Starve(test.PgxSeederTable{
			TableName:      "users",
			PrimaryKeyName: "id",
			Data:           u.user,
		})
		if err != nil {
			return ctx, err
		}

		err = os.RemoveAll("../../../../assets")

		return ctx, err
	})
}
