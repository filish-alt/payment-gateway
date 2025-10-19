package listusers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/permission"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"
	"paymentgateway/test/seeds"
	"testing"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/jackc/pgtype"
	"go.uber.org/zap"
)

type listUsers struct {
	test.Instance
	apiTest   src.ApiTest
	roles     map[string]uuid.UUID
	dropDb    func() error
	pgxSeeder seed.DB
	user      map[string]any
	tenant    uuid.UUID
	acc       string
	users     []struct {
		name string
		seed.Seed
	}
	serviceID uuid.UUID
	merchant  seed.Seed
}

func TestListUsers(t *testing.T) {
	l := &listUsers{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	},
		roles: make(map[string]uuid.UUID),
	}

	l.Instance, l.dropDb = test.Initiate("../../../../")
	l.pgxSeeder = &test.PgxSeeder{
		DB: l.Conn,
	}
	l.apiTest.InitializeServer(l.Server)
	l.apiTest.RunTest(t, "list users test", &src.TestOptions{
		Paths: []string{
			"feature/list_users.feature",
		},
	}, l.InitializeScenario, func(cntx *godog.TestSuiteContext) {
		cntx.AfterSuite(func() {
			if err := l.dropDb(); err != nil {
				t.Error(err)
			}
		})
		cntx.BeforeSuite(func() {
			id, err := seeds.CreateService(context.Background(), l.Conn, seeds.Service{
				Name: "payment-gateway",
			}, fmt.Sprintf("authz_%s", l.DBName))
			if err != nil {
				t.Error(err)
			}

			l.serviceID = id
		})
	})
}
func (l *listUsers) aMerchantIsRegistered(merchant *godog.Table) error {
	body, err := l.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	m := dto.Merchant{}

	err = json.Unmarshal([]byte(body), &m)
	if err != nil {
		return err
	}

	m.ID = uuid.New()

	l.merchant = seed.Seed{
		Name: "merchant",
		DB:   l.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "merchants",
			PrimaryKeyName: "id",
			Data:           m,
		},
	}

	if err := l.merchant.Feed(); err != nil {
		return err
	}

	l.tenant, err = seeds.CreateTenent(context.Background(), l.Conn, seeds.CreateTenentParams{
		TenantName: m.ID.String(),
		ServiceID:  l.serviceID,
	}, fmt.Sprintf("authz_%s", l.DBName))
	if err != nil {
		return err
	}

	return l.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: m.ID.String(),
		DomainID:   l.State.AuthDomains.Merchant.ID,
	})
}

func (l *listUsers) iAmLoggedInAsAMerchantUser() error {
	err := l.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           l.user,
	})
	if err != nil {
		return err
	}

	user, ok := l.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	l.acc, err = sso.GetAccessTokenFor(user, &l.Platform.SSO)

	return err
}

func (l *listUsers) iHaveThePermission(perm string) error {
	user, ok := l.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	pgxData, ok := l.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	tenant := merchant.ID.String()
	_, err := l.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})

	return err
}

func (l *listUsers) iRequestTheListOfUsersWithRolesForCompany() error {
	pgxData, ok := l.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	tenant := merchant.ID.String()
	l.apiTest.URL = "/api/v2/merchants/" + tenant + "/users"
	l.apiTest.Method = http.MethodGet
	l.apiTest.SetHeader("Authorization", "Bearer "+l.acc)
	l.apiTest.SendRequest()

	return nil
}

func (l *listUsers) iShouldSeeAListOfUsersWithTheirDetailsAndAssignedRoles() error {
	if err := l.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	response := []dto.Users{}
	if err := l.apiTest.UnmarshalResponseBodyPath("data", &response); err != nil {
		return err
	}

	for _, user := range response {
		exists := false

		for _, u := range l.users {
			ssoID, ok := u.Seed.Data.(test.PgxSeederTable).Data.(map[string]interface{})["sso_id"].(uuid.UUID)
			if !ok {
				return fmt.Errorf("invalid user id")
			}

			if user.SsoID == ssoID.String() {
				exists = true
				break
			}
		}

		if !exists {
			return fmt.Errorf("not getting the complete system users list")
		}
	}

	return nil
}

func (l *listUsers) theFollowingRolesExistInCompany(r *godog.Table) error {
	var roles []struct {
		Role        string   `json:"role"`
		Permissions []string `json:"permissions"`
	}

	body, err := l.apiTest.ReadRows(r, []src.Type{
		{
			Column: "permissions",
			Kind:   src.Array,
		},
	},
		true)
	if err != nil {
		return err
	}

	if err := json.Unmarshal([]byte(body), &roles); err != nil {
		return err
	}

	pgxData, ok := l.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	tenant := merchant.ID

	for _, role := range roles {
		perm := []uuid.UUID{}

		for _, permissions := range role.Permissions {
			statement, err := json.Marshal(opa.Statement{
				Effect:   opa.Allow,
				Resource: "payment-gateway:products:" + permissions,
				Action:   http.MethodPatch,
				Fields:   []string{"*"},
			})
			if err != nil {
				return err
			}

			id, err := seeds.CreatePermission(context.Background(), l.Conn, seeds.CreatePermissionParams{
				Name: permissions,
				Statement: pgtype.JSON{
					Bytes:  statement,
					Status: pgtype.Present,
				},
				Description: permissions,
				ServiceID:   l.serviceID,
				Tenant:      l.tenant,
			}, fmt.Sprintf("authz_%s", l.DBName))
			if err != nil {
				return err
			}

			perm = append(perm, id)
		}

		rID, err := seeds.CreateRole(context.Background(), l.Conn, seeds.CreateRoleParams{
			TenantName: tenant.String(),
			Name:       role.Role,
			ServiceID:  l.serviceID,
			Column4:    perm,
		}, fmt.Sprintf("authz_%s", l.DBName))
		if err != nil {
			return err
		}

		l.roles[role.Role] = rID
	}

	return nil
}

func (l *listUsers) theFollowingUsersAreRegisteredInCompany(u *godog.Table) error {
	var users []struct {
		Name string `json:"name"`
	}

	body, err := l.apiTest.ReadRows(u, []src.Type{}, true)
	if err != nil {
		return err
	}

	if err := json.Unmarshal([]byte(body), &users); err != nil {
		return err
	}

	ssoID := []uuid.UUID{
		uuid.MustParse("42f0ba99-e5c0-4292-a515-6ccc439372b0"),
		uuid.MustParse("63c01e0c-b4f8-4ec4-b67e-ef7fce6f9c5c"),
	}

	for i, user := range users {
		u := seed.Seed{
			Name: "users",
			DB:   l.pgxSeeder,
			Data: test.PgxSeederTable{
				TableName:      "users",
				PrimaryKeyName: "id",
				Data: map[string]interface{}{
					"id":     uuid.NewString(),
					"sso_id": ssoID[i],
				},
			},
		}
		if err := u.Feed(); err != nil {
			return err
		}

		l.users = append(l.users, struct {
			name string
			seed.Seed
		}{
			name: user.Name,
			Seed: u,
		})
	}

	return nil
}

func (l *listUsers) theUsersHasRole(user, role string) error {
	pgxdata, ok := l.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxdata.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	for _, u := range l.users {
		if u.name != user {
			continue
		}

		role, ok := l.roles[role]
		if !ok {
			return fmt.Errorf("role not found")
		}

		pgxdata, ok := u.Data.(test.PgxSeederTable)
		if !ok {
			return fmt.Errorf("invalid user data")
		}

		seed, ok := pgxdata.Data.(map[string]interface{})
		if !ok {
			return fmt.Errorf("invalid user data")
		}

		userID, ok := seed["sso_id"].(uuid.UUID)
		if !ok {
			return fmt.Errorf("invalid user id")
		}

		if err := seeds.AssignRole(context.Background(), l.Conn, seeds.AssignRoleParams{
			ID:         role,
			UserID:     userID,
			TenantName: merchant.ID.String(),
			ServiceID:  l.serviceID,
		}, fmt.Sprintf("authz_%s", l.DBName)); err != nil {
			return err
		}
	}

	return nil
}
func (l *listUsers) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, _ *godog.Scenario, err error) (context.Context, error) {
		if err != nil {
			l.Logger.Error(ctx, "error after scenario", zap.Error(err))
		}

		err = l.PersistDB.TruncateTable(
			context.Background(),
			l.Logger,
			[]string{
				fmt.Sprintf("authz_%s.users", l.DBName),
				fmt.Sprintf("authz_%s.permissions", l.DBName),
				fmt.Sprintf("authz_%s.roles", l.DBName),
				fmt.Sprintf("authz_%s.tenants", l.DBName),
				fmt.Sprintf("authz_%s.services", l.DBName),
			},
		)
		if err != nil {
			l.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		if err := l.pgxSeeder.Starve(
			test.PgxSeederTable{
				TableName:      "users",
				PrimaryKeyName: "id",
				Data:           l.user,
			},
		); err != nil {
			return ctx, err
		}

		for _, user := range l.users {
			return ctx, seed.StarveSeeds([]seed.Seed{
				user.Seed,
			})
		}

		return ctx, seed.StarveSeeds([]seed.Seed{
			l.merchant,
		})
	})
	ctx.Step(`^the users "([^"]*)" has "([^"]*)" role$`, l.theUsersHasRole)
	ctx.Step(`^A merchant is registered$`, l.aMerchantIsRegistered)
	ctx.Step(`^I am logged in as a merchant user$`, l.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, l.iHaveThePermission)
	ctx.Step(`^I request the list of users with roles for company$`,
		l.iRequestTheListOfUsersWithRolesForCompany)
	ctx.Step(`^I should see a list of users with their details and assigned roles$`,
		l.iShouldSeeAListOfUsersWithTheirDetailsAndAssignedRoles)
	ctx.Step(`^the following roles exist in company$`, l.theFollowingRolesExistInCompany)
	ctx.Step(`^the following users are registered in company$`, l.theFollowingUsersAreRegisteredInCompany)
}
