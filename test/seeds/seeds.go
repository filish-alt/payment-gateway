package seeds

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant/model/dto"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type UserInfo struct {
	// ID is the same as Sub
	ID uuid.UUID `json:"id"`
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
	Password       string `json:"password,omitempty"`
	UserName       string `json:"user_name"`
}

func SeedDB(db *pgxpool.Pool, DBNames []string, logger logit.Logger) error {
	for _, v := range DBNames {
		if v != "" {
			_, err := db.Exec(context.Background(), fmt.Sprintf("%s%s", "create database if not exists ", v))
			if err != nil {
				logger.Error(
					context.Background(),
					"unable to seed database",
					zap.Error(err),
					zap.Any("Database Name", v),
				)

				return err
			}
		}
	}

	return nil
}

func CreateTable(db *pgxpool.Pool, log logit.Logger, schemaPrefix string) error {
	var err error

	// Create SSO schema and table
	ssoSchema := fmt.Sprintf("sso_%s", schemaPrefix)

	_, err = db.Exec(context.Background(), fmt.Sprintf(createSSODBStatement, ssoSchema))
	if err != nil {
		log.Error(context.Background(), "unable to create users table on sso", zap.Error(err))
		return err
	}

	// Create Authz schema and tables
	authzSchema := fmt.Sprintf("authz_%s", schemaPrefix)

	_, err = db.Exec(context.Background(), fmt.Sprintf(AuthzService, authzSchema))
	if err != nil {
		log.Error(context.Background(), "unable to create services table on authz", zap.Error(err))
		return err
	}

	_, err = db.Exec(context.Background(), fmt.Sprintf(AuthzTenant, authzSchema))
	if err != nil {
		log.Error(context.Background(), "unable to create tenants table on authz", zap.Error(err))
		return err
	}

	_, err = db.Exec(context.Background(), fmt.Sprintf(AuthzUsers, authzSchema))
	if err != nil {
		log.Error(context.Background(), "unable to create users table on authz", zap.Error(err))
		return err
	}

	_, err = db.Exec(context.Background(), fmt.Sprintf(AuthzRole, authzSchema))
	if err != nil {
		log.Error(context.Background(), "unable to create role table on authz", zap.Error(err))
		return err
	}

	_, err = db.Exec(context.Background(), fmt.Sprintf(AuthzPermission, authzSchema))
	if err != nil {
		log.Error(context.Background(), "unable to create permission table on authz", zap.Error(err))
		return err
	}

	_, err = db.Exec(
		context.Background(),
		fmt.Sprintf(AuthzTenantUserRole, authzSchema),
	)
	if err != nil {
		log.Error(context.Background(), "unable to create users role table on authz", zap.Error(err))
		return err
	}

	_, err = db.Exec(context.Background(), fmt.Sprintf(AuthzRolePermissions, authzSchema))
	if err != nil {
		log.Error(context.Background(), "unable to create role permission table on authz", zap.Error(err))
		return err
	}

	return nil
}

// seed sso users
func SeeSSOUsers(db *pgxpool.Pool, log logit.Logger, schemaPrefix string) error {
	ssoSchema := fmt.Sprintf("sso_%s", schemaPrefix)
	users := []UserInfo{
		{
			ID:             uuid.MustParse("cef6dd6d-9a45-4f76-b43c-db73561e6a14"), // Keep static for test consistency
			FirstName:      "Teddy",
			MiddleName:     "Michael",
			LastName:       "David",
			Email:          "teddy@gmail.com",
			Phone:          "0912121212",
			Gender:         "male",
			ProfilePicture: "profile-picture-for-user-1",
			Password:       "12345678",
			UserName:       "Teddy",
		},
		{
			ID:             uuid.MustParse("9c175888-d898-4761-b7eb-3bf3ab6a22ea"), // Keep static for test consistency
			FirstName:      "John",
			MiddleName:     "Junior",
			LastName:       "Dough",
			Email:          "john@gmail.com",
			Phone:          "0913131313",
			Gender:         "male",
			ProfilePicture: "profile-picture-for-user-2",
			Password:       "12345678",
			UserName:       "Teddy",
		},
		{
			ID:             uuid.MustParse("dffd558e-63c6-4f94-a9ce-03d85f3c462a"), // Keep static for test consistency
			FirstName:      "Teddy",
			MiddleName:     "Michael",
			LastName:       "David",
			Email:          "teddy2@gmail.com",
			Phone:          "251928023386",
			Gender:         "male",
			ProfilePicture: "profile-picture-for-user-1",
			Password:       "12345678",
			UserName:       "Teddy",
		},
		{
			ID:             uuid.MustParse("42f0ba99-e5c0-4292-a515-6ccc439372b0"), // Keep static for test consistency
			FirstName:      "Teddy",
			MiddleName:     "Michael",
			LastName:       "David",
			Email:          "teddy3@gmail.com",
			Phone:          "251962712150",
			Gender:         "male",
			ProfilePicture: "profile-picture-for-user-1",
			Password:       "12345678",
			UserName:       "Teddy",
		},
		{
			ID:             uuid.MustParse("63c01e0c-b4f8-4ec4-b67e-ef7fce6f9c5c"), // Keep static for test consistency
			FirstName:      "Teddy",
			MiddleName:     "Michael",
			LastName:       "David",
			Email:          "teddy4@gmail.com",
			Phone:          "251962712157",
			Gender:         "male",
			ProfilePicture: "profile-picture-for-user-1",
			Password:       "12345678",
			UserName:       "Teddy",
		},
		{
			ID:             uuid.MustParse("a186462b-6e96-4bea-827e-e94124bd2e2e"), // Keep static for test consistency
			FirstName:      "Teddy",
			MiddleName:     "Michael",
			LastName:       "David",
			Email:          "teddy5@gmail.com",
			Phone:          "251944294981",
			Gender:         "male",
			ProfilePicture: "profile-picture-for-user-1",
			Password:       "12345678",
			UserName:       "Teddy",
		},
	}

	for _, v := range users {
		err := CreateUsers(db, v, log, ssoSchema)
		if err != nil {
			log.Error(context.Background(), "unable to seed users table", zap.Error(err))
			return nil
		}
	}

	err := AddConfig(db, &dto.CreateConfig{
		MaxPayout:  decimal.NewFromInt(10000),
		MinPayout:  decimal.NewFromInt(100),
		Tax:        decimal.NewFromInt(5),
		Vat:        decimal.NewFromInt(5),
		ServiceFee: decimal.NewFromInt(5),
	})
	if err != nil {
		log.Error(context.Background(), "unable to add config", zap.Error(err))
		return err
	}

	return nil
}

func CreateUsers(db *pgxpool.Pool, user UserInfo, log logit.Logger, ssoSchema string) error {
	// First, check if a user exists with the same email or phone
	var existingID string

	err := db.QueryRow(context.Background(),
		fmt.Sprintf(`SELECT id FROM %s.users WHERE email = $1 OR phone = $2 LIMIT 1`, ssoSchema),
		user.Email, user.Phone).Scan(&existingID)
	if err != nil && err != pgx.ErrNoRows {
		log.Error(context.Background(), "error checking for existing user", zap.Error(err))
		return err
	}

	// If a user exists with same email or phone, update that record with the new ID
	if existingID != "" {
		_, err = db.Exec(context.Background(),
			fmt.Sprintf(`UPDATE %s.users SET
				id = $1
			WHERE id = $2`, ssoSchema),
			user.ID,
			existingID,
		)
	} else {
		// No existing user found, try to insert using UPSERT
		_, err = db.Exec(context.Background(),
			fmt.Sprintf(`INSERT INTO %s.users (
				id, first_name, middle_name, last_name, user_name, 
				phone, email, gender, profile_picture, status, password
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)	ON CONFLICT (id) DO NOTHING`, ssoSchema),
			user.ID,
			user.FirstName,
			user.MiddleName,
			user.LastName,
			user.UserName,
			user.Phone,
			user.Email,
			user.Gender,
			user.ProfilePicture,
			user.Status,
			user.Password,
		)
	}

	if err != nil {
		return err
	}

	return nil
}
func AddConfig(db *pgxpool.Pool, param *dto.CreateConfig) error {
	_, err := db.Exec(context.Background(),
		`INSERT INTO configs (
			max_payout,
			min_payout,
			tax,
			vat,
			service_fee
			) VALUES ($1, $2, $3, $4,$5)`,
		param.MaxPayout,
		param.MinPayout,
		param.Tax,
		param.Vat,
		param.ServiceFee,
	)

	return err
}

const createSSODBStatement = `CREATE TABLE IF NOT EXISTS %s.users(
	id UUID NOT NULL DEFAULT gen_random_uuid(),
	first_name VARCHAR NOT NULL,
	middle_name VARCHAR NOT NULL,
	last_name VARCHAR NOT NULL,
	email VARCHAR NULL,
	phone VARCHAR NOT NULL,
	password VARCHAR NOT NULL,
	user_name VARCHAR NOT NULL,
	gender VARCHAR NOT NULL,
	profile_picture VARCHAR NULL,
	status VARCHAR NULL DEFAULT 'ACTIVE':::STRING,
	deleted_at TIMESTAMPTZ,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now():::TIMESTAMPTZ,
	CONSTRAINT "primary" PRIMARY KEY (id ASC),
	UNIQUE INDEX users_email_key (email ASC),
	UNIQUE INDEX users_phone_key (phone ASC));`

const AuthzService = `
CREATE TABLE IF NOT EXISTS %s.services (
                  id UUID NOT NULL DEFAULT gen_random_uuid(),
                  status varchar NOT NULL DEFAULT 'PENDING',
                  name VARCHAR NOT NULL,
                  deleted_at TIMESTAMPTZ NULL,
                  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
                  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
                  CONSTRAINT "primary" PRIMARY KEY (id ASC),
                  UNIQUE INDEX services_name_key (name ASC) WHERE deleted_at IS NULL
              );
`

const AuthzRole = `
CREATE TABLE IF NOT EXISTS %s.roles (
                  id UUID NOT NULL DEFAULT gen_random_uuid(),
                  status varchar NOT NULL DEFAULT 'ACTIVE',
                  name VARCHAR NOT NULL,
                  tenant_id UUID NOT NULL,
                  deleted_at TIMESTAMPTZ NULL,
                  created_at TIMESTAMPTZ NOT NULL DEFAULT now():::TIMESTAMPTZ,
                  updated_at TIMESTAMPTZ NOT NULL DEFAULT now():::TIMESTAMPTZ,
                  CONSTRAINT "primary" PRIMARY KEY (id ASC),
                  CONSTRAINT fk_tenant_id_ref_tenants FOREIGN KEY (tenant_id)
				   REFERENCES %[1]s.tenants(id) ON DELETE CASCADE
              );`

const AuthzTenant = `
			  CREATE TABLE IF NOT EXISTS %s.tenants (
                  id UUID NOT NULL DEFAULT gen_random_uuid(),
                  status varchar NOT NULL DEFAULT 'ACTIVE',
                  tenant_name VARCHAR NOT NULL,
                  service_id UUID NOT NULL,
                  deleted_at TIMESTAMPTZ NULL,
                  created_at TIMESTAMPTZ NOT NULL DEFAULT now():::TIMESTAMPTZ,
                  updated_at TIMESTAMPTZ NOT NULL DEFAULT now():::TIMESTAMPTZ,
                  inherit BOOL NOT NULL DEFAULT true,
                  CONSTRAINT "primary" PRIMARY KEY (id ASC),
                  CONSTRAINT fk_service_id_ref_services FOREIGN KEY (service_id)
				   REFERENCES %[1]s.services(id) ON DELETE CASCADE
              );
			  `

const AuthzPermission = `
			  CREATE TABLE IF NOT EXISTS %s.permissions (
                   id UUID NOT NULL DEFAULT gen_random_uuid(),
                   status varchar NOT NULL DEFAULT 'ACTIVE',
                   name VARCHAR NOT NULL,
                   description VARCHAR NOT NULL,
                   statement JSONB NOT NULL,
                   created_at TIMESTAMPTZ NOT NULL DEFAULT now():::TIMESTAMPTZ,
                   updated_at TIMESTAMPTZ NOT NULL DEFAULT now():::TIMESTAMPTZ,
                   service_id UUID NOT NULL,
                   tenant_id UUID NULL,
                   deleted_at TIMESTAMPTZ NULL,
                   delete_or_update BOOL NOT NULL DEFAULT false,
                   CONSTRAINT "primary" PRIMARY KEY (id ASC),
                   CONSTRAINT fk_service_id_ref_services FOREIGN KEY (service_id)
				    REFERENCES %[1]s.services(id) ON DELETE CASCADE,
                   CONSTRAINT fk_tenant_id_ref_tenants FOREIGN KEY (tenant_id)
				    REFERENCES %[1]s.tenants(id) ON DELETE CASCADE
               );
			  `

const AuthzTenantUserRole = `
			  CREATE TABLE IF NOT EXISTS %s.tenant_users_roles (
                          id UUID NOT NULL DEFAULT gen_random_uuid(),
                          tenant_id UUID NOT NULL,
                          user_id UUID NOT NULL,
                          role_id UUID NOT NULL,
                          status varchar NOT NULL DEFAULT 'ACTIVE',
                          deleted_at TIMESTAMPTZ NULL,
                          created_at TIMESTAMPTZ NOT NULL DEFAULT now():::TIMESTAMPTZ,
                          updated_at TIMESTAMPTZ NOT NULL DEFAULT now():::TIMESTAMPTZ,
                          CONSTRAINT "primary" PRIMARY KEY (id ASC),
                          CONSTRAINT fk_tenant_id_ref_tenants FOREIGN KEY (tenant_id)
					   REFERENCES %[1]s.tenants(id) ON DELETE CASCADE,
                          CONSTRAINT fk_user_id_ref_users FOREIGN KEY (user_id) 
					  REFERENCES %[1]s.users(id) ON DELETE CASCADE,
                          CONSTRAINT fk_role_id_ref_roles FOREIGN KEY (role_id) 
					  REFERENCES %[1]s.roles(id) ON DELETE CASCADE
                      );
			  `

const AuthzRolePermissions = `
			 CREATE TABLE IF NOT EXISTS %s.role_permissions (
                     id UUID NOT NULL DEFAULT gen_random_uuid(),
                     permission_id UUID NOT NULL,
                     role_id UUID NOT NULL,
                     created_at TIMESTAMPTZ NOT NULL DEFAULT now():::TIMESTAMPTZ,
                     updated_at TIMESTAMPTZ NOT NULL DEFAULT now():::TIMESTAMPTZ,
                     CONSTRAINT "primary" PRIMARY KEY (id ASC),
                     CONSTRAINT fk_role_id_ref_roles FOREIGN KEY (role_id) 
					 REFERENCES %[1]s.roles(id) ON DELETE CASCADE,
                     CONSTRAINT fk_permission_id_ref_permissions FOREIGN KEY (permission_id)
					  REFERENCES %[1]s.permissions(id) ON DELETE CASCADE
                 );
			  `

const AuthzUsers = `
			 CREATE TABLE IF NOT EXISTS %s.users (
                 id UUID NOT NULL DEFAULT gen_random_uuid(),
                 user_id UUID NOT NULL,
                 status varchar NOT NULL DEFAULT 'ACTIVE',
                 deleted_at TIMESTAMPTZ NULL,
                 created_at TIMESTAMPTZ NOT NULL DEFAULT now():::TIMESTAMPTZ,
                 updated_at TIMESTAMPTZ NOT NULL DEFAULT now():::TIMESTAMPTZ,
                 service_id UUID NOT NULL,
                 CONSTRAINT "primary" PRIMARY KEY (id ASC),
                 CONSTRAINT fk_service_id_ref_services FOREIGN KEY (service_id) 
				 REFERENCES %[1]s.services(id) ON DELETE CASCADE
             ); 
			 `
