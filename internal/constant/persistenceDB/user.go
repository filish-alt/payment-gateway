package persistencedb

import (
	"context"
	"database/sql"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"time"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type SystemUsers struct {
	ID             uuid.UUID            `json:"id,omitempty"`
	SsoID          uuid.UUID            `json:"sso_id,omitempty"`
	Pin            sql.NullString       `json:"pin,omitempty"`
	FirstName      sql.NullString       `json:"first_name,omitempty"`
	MiddleName     sql.NullString       `json:"middle_name,omitempty"`
	LastName       sql.NullString       `json:"last_name,omitempty"`
	Phone          sql.NullString       `json:"phone,omitempty"`
	Email          sql.NullString       `json:"email,omitempty"`
	Gender         sql.NullString       `json:"gender,omitempty"`
	ProfilePicture sql.NullString       `json:"profile_picture,omitempty"`
	Status         string               `json:"status,omitempty"`
	CreatedAt      time.Time            `json:"created_at,omitempty"`
	Roles          []opa.UserTenantRole `json:"roles,omitempty"`
	UpdatedAt      sql.NullTime         `json:"updated_at,omitempty"`
}

type UserWithInfo struct {
	ID                   uuid.UUID      `json:"id,omitempty"`
	SsoID                string         `json:"sso_id,omitempty"`
	FirstName            sql.NullString `json:"first_name,omitempty"`
	MiddleName           sql.NullString `json:"middle_name,omitempty"`
	LastName             sql.NullString `json:"last_name,omitempty"`
	Phone                sql.NullString `json:"phone,omitempty"`
	Email                sql.NullString `json:"email,omitempty"`
	Gender               sql.NullString `json:"gender,omitempty"`
	ProfilePicture       sql.NullString `json:"profile_picture,omitempty"`
	Status               string         `json:"status,omitempty"`
	CreatedAt            time.Time      `json:"created_at,omitempty"`
	UpdatedAt            sql.NullTime   `json:"updated_at,omitempty"`
	WalletID             sql.NullString `json:"wallet_id,omitempty"`
	PGReceivableWalletID sql.NullString `json:"pg_receivable_wallet_id,omitempty"`
}

func (q *PersistenceDB) GetUsers(
	ctx context.Context,
	tenant string,
	param pagewave.FilterParams,
) ([]SystemUsers, *response.MetaData, error) {
	filteredQuery := pagewave.GetFilterSQLWithCustomWhere(
		fmt.Sprintf(
			"t.tenant_name ='%s' and rl.deleted_at is null and t.deleted_at is null and tur.deleted_at is null", tenant,
		),
		param,
	)
	filteredQuery.GroupBy = `ssou.first_name,
         ssou.middle_name,
         ssou.last_name,
         ssou.phone,
         ssou.email,
         ssou.gender,
         ssou.profile_picture,
         us.status,
         us.sso_id,
         us.updated_at,
         us.created_at,
         us.id, total_count`

	rows, err := q.pool.Query(ctx, pagewave.GetSelectColumnsQueryWithJoins([]string{
		"us.id",
		"us.sso_id",
		"ssou.first_name as first_name",
		"ssou.middle_name as middle_name",
		"ssou.last_name as last_name",
		"ssou.phone as phone",
		"ssou.email as email",
		"ssou.gender as gender",
		"ssou.profile_picture as profile_picture",
		"us.status",
		"us.created_at",
		"us.updated_at",
		`json_agg(
			json_build_object('role_name', rl.name, 'status', tur.status, 'id', rl.id)) AS roles`,
	}, pagewave.Table{
		Name:  fmt.Sprintf("%s.tenant_users_roles", q.options.AuthzDB),
		Alias: "tur",
	}, []pagewave.JOIN{

		{
			Table: pagewave.Table{
				Name:  fmt.Sprintf("%s.tenants", q.options.AuthzDB),
				Alias: "t",
			},
			JoinType: "INNER JOIN",
			On:       "t.id = tur.tenant_id",
		},
		{
			Table: pagewave.Table{
				Name:  fmt.Sprintf("%s.roles", q.options.AuthzDB),
				Alias: "rl",
			},
			JoinType: "INNER JOIN",
			On:       "rl.id = tur.role_id",
		},
		{
			Table: pagewave.Table{
				Name:  fmt.Sprintf("%s.users", q.options.AuthzDB),
				Alias: "u",
			},
			JoinType: "INNER JOIN",
			On:       "u.id = tur.user_id",
		},
		{
			Table: pagewave.Table{
				Name:  "users",
				Alias: "us",
			},
			JoinType: "INNER JOIN",
			On:       "us.sso_id = u.user_id::string",
		},
		{
			Table: pagewave.Table{
				Name:  fmt.Sprintf("%s.users", q.options.SSODB),
				Alias: "ssou",
			},
			JoinType: "JOIN",
			On:       "us.sso_id = ssou.id::string",
		},
	}, filteredQuery))
	if err != nil {
		return nil, nil, err
	}

	defer rows.Close()

	var count int

	var items []SystemUsers

	for rows.Next() {
		var i SystemUsers
		if err := rows.Scan(
			&i.ID,
			&i.SsoID,
			&i.FirstName,
			&i.MiddleName,
			&i.LastName,
			&i.Phone,
			&i.Email,
			&i.Gender,
			&i.ProfilePicture,
			&i.Status,
			&i.CreatedAt,
			&i.UpdatedAt,
			&i.Roles,
			&count,
		); err != nil {
			return nil, nil, err
		}

		items = append(items, i)
	}

	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	return items, &response.MetaData{
		Total:        count,
		FilterParams: param,
	}, nil
}

func (q *PersistenceDB) GetUserByID(ctx context.Context, id string) (UserWithInfo, error) {
	var getUserByID = `
	SELECT 
	u.id,
	u.sso_id,
	u.status, 
	u.created_at,
	u.updated_at,
	u.wallet_id,
	u.pg_receivable_wallet_id,
	ssou.first_name as first_name,
	ssou.middle_name as middle_name,
	ssou.last_name as last_name,
	ssou.phone as phone,
	ssou.email as email,
	ssou.gender as gender,
	ssou.profile_picture as profile_picture
	FROM users u
	JOIN  ` + fmt.Sprintf("%s.users", q.options.SSODB) + ` ssou ON u.sso_id = ssou.id::string
	WHERE u.sso_id = $1 and u.deleted_at is null
	`

	row := q.pool.QueryRow(ctx, getUserByID, id)

	var i UserWithInfo

	err := row.Scan(
		&i.ID,
		&i.SsoID,
		&i.Status,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.WalletID,
		&i.PGReceivableWalletID,
		&i.FirstName,
		&i.MiddleName,
		&i.LastName,
		&i.Phone,
		&i.Email,
		&i.Gender,
		&i.ProfilePicture,
	)

	return i, err
}

func (q *PersistenceDB) AddPinToHistory(ctx context.Context, ssoID string, pinHash string, limit int32) error {
	tx, err := q.pool.Begin(ctx)
	if err != nil {
		return errors.ErrUnableToCreate.Wrap(err, "error starting transaction")
	}

	defer func() {
		if p := recover(); p != nil {
			if rbErr := tx.Rollback(ctx); rbErr != nil {
				q.log.Error(ctx, "error rolling back transaction", zap.Error(rbErr))
			}

			panic(p) // re-throw panic after Rollback
		} else if err != nil {
			if rbErr := tx.Rollback(ctx); rbErr != nil {
				q.log.Error(ctx, "error rolling back transaction", zap.Error(rbErr))
			}
		}
	}()

	tQ := q.WithTx(tx)

	if err := tQ.AddPinToHistory(ctx, db.AddPinToHistoryParams{
		UserSsoID: ssoID,
		PinHash:   pinHash,
	}); err != nil {
		return err
	}

	if err := tQ.CleanUpOldPinHistory(ctx, db.CleanUpOldPinHistoryParams{
		UserSsoID: ssoID,
		Limit:     limit,
	}); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (q *PersistenceDB) UpsertBiometricDevice(ctx context.Context,
	ssoID, deviceID string, param dto.EnrollBiometricRequest) (*dto.BiometricDevice, error) {
	tx, err := q.pool.Begin(ctx)
	if err != nil {
		return nil, errors.ErrUnableToCreate.Wrap(err, "error starting transaction")
	}

	defer func() {
		if p := recover(); p != nil {
			if rbErr := tx.Rollback(ctx); rbErr != nil {
				q.log.Error(ctx, "error rolling back transaction", zap.Error(rbErr))
			}

			panic(p) // re-throw panic after Rollback
		} else if err != nil {
			if rbErr := tx.Rollback(ctx); rbErr != nil {
				q.log.Error(ctx, "error rolling back transaction", zap.Error(rbErr))
			}
		}
	}()

	tQ := q.WithTx(tx)

	if err := tQ.DeactivateActiveUserBiometricDevices(ctx, ssoID); err != nil {
		return nil, err
	}

	biometricDevice, err := tQ.UpsertBiometricDevice(ctx, db.UpsertBiometricDeviceParams{
		UserSsoID:  ssoID,
		DeviceID:   deviceID,
		DeviceName: param.DeviceName,
		PublicKey:  param.PublicKey,
	})

	if err != nil {
		return nil, err
	}

	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &dto.BiometricDevice{
		ID:             biometricDevice.ID,
		UserSSOID:      biometricDevice.UserSsoID,
		DeviceID:       biometricDevice.DeviceID,
		DeviceName:     biometricDevice.DeviceName,
		PublicKey:      biometricDevice.PublicKey,
		Status:         constant.Status(biometricDevice.Status),
		BiometricSetAt: biometricDevice.BiometricSetAt.Time,
		CreatedAt:      biometricDevice.CreatedAt,
		UpdatedAt:      biometricDevice.UpdatedAt,
	}, nil
}
