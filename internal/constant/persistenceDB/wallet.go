package persistencedb

import (
	"context"
	"database/sql"
	"fmt"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/response"
	"time"

	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/google/uuid"
	"github.com/jackc/pgtype"
	"go.uber.org/zap"
)

func (q *PersistenceDB) UpdateWallet(ctx context.Context,
	param db.UpdateWalletParams,
	PaymentChannels []uuid.UUID) (*db.Wallet, error) {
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

	wallet, err := tQ.UpdateWallet(ctx, param)
	if err != nil {
		return nil, err
	}

	if err = tQ.RemoveWalletPaymentChannels(ctx, wallet.ID); err != nil {
		return nil, err
	}

	if err = tQ.InsertWalletPaymentChannels(ctx, db.InsertWalletPaymentChannelsParams{
		WalletID:        wallet.ID,
		PaymentChannels: PaymentChannels,
	}); err != nil {
		return nil, err
	}

	if err = tx.Commit(ctx); err != nil {
		return nil, errors.ErrUnableToCreate.Wrap(err, "error committing transaction")
	}

	return &wallet, nil
}
func (q *PersistenceDB) CreateWallet(ctx context.Context,
	param db.CreateWalletParams,
	PaymentChannels []uuid.UUID) (*db.Wallet, error) {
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

	wallet, err := tQ.CreateWallet(ctx, param)
	if err != nil {
		return nil, err
	}

	if err = tQ.InsertWalletPaymentChannels(ctx, db.InsertWalletPaymentChannelsParams{
		WalletID:        wallet.ID,
		PaymentChannels: PaymentChannels,
	}); err != nil {
		return nil, err
	}

	if err = tx.Commit(ctx); err != nil {
		return nil, errors.ErrUnableToCreate.Wrap(err, "error committing transaction")
	}

	return &wallet, nil
}

type Wallet struct {
	ID             uuid.UUID
	MerchantID     uuid.UUID
	Name           string
	Description    sql.NullString
	Type           string
	WalletID       string
	Status         string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	PaymentMethods pgtype.JSON
	QrCode         pgtype.JSON
}

func (q *PersistenceDB) GetMerchantWallets(ctx context.Context,
	param pagewave.FilterParams, merchantID uuid.UUID) ([]Wallet, *response.MetaData, error) {
	filter := pagewave.GetFilterSQLWithCustomWhere(fmt.Sprintf(
		`w.deleted_at IS NULL and
		 w.merchant_id='%v' and
		  wpc.deleted_at is null and
		   pm.deleted_at is null`,
		merchantID), param)
	filter.GroupBy = "w.id,total_count"

	sql := pagewave.GetSelectColumnsQueryWithJoins([]string{
		`
		w.id,
		w.merchant_id,
		w.type,
		w.wallet_id,
		w.name,
		w.status,
		w.description,
		w.created_at,
		w.updated_at,
		COALESCE(json_agg(
		 json_build_object(
        	'id',pm.id,
        	'label',pm.label,
        	'name',pm.name,
        	'logo',pm.logo,
        	'status',pm.status,
        	'web_support',pm.web_support,
        	'bill_support',pm.bill_support,
        	'recurring_support',pm.recurring_support,
        	'payout_support',pm.payout_support,
        	'require_payment_initiation',pm.require_payment_initiation,
        	'require_account',pm.require_account,
        	'created_at',pm.created_at,
        	'updated_at',pm.updated_at
         )
	) filter (where pm.id is not null),'[]') AS payment_methods,
		COALESCE(json_agg(json_build_object(
        'id',qr.id,
        'wallet_id',qr.wallet_id,
        'amount', qr.amount, 
        'type',qr.type,
        'created_at',qr.created_at,
        'updated_at',qr.updated_at
		)
	) filter (where qr.id is not null),'[]') AS qr_code
	`,
	}, pagewave.Table{
		Name:  "wallets",
		Alias: "w",
	}, []pagewave.JOIN{
		{
			Table: pagewave.Table{
				Name:  "wallet_payment_channels",
				Alias: "wpc",
			},
			JoinType: "LEFT JOIN",
			On:       "wpc.wallet_id=w.id",
		},
		{
			Table: pagewave.Table{
				Name:  "payment_methods",
				Alias: "pm",
			},
			JoinType: "LEFT JOIN",
			On:       "wpc.payment_channel_id=pm.id",
		},
		{
			Table: pagewave.Table{
				Name:  "qr_codes",
				Alias: "qr",
			},
			JoinType: "LEFT JOIN",
			On:       "qr.wallet_id=w.id and qr.deleted_at is null",
		},
	}, filter)
	rows, err := q.pool.Query(ctx, sql)

	if err != nil {
		return nil, nil, err
	}

	defer rows.Close()

	walletList := []Wallet{}

	var count int

	for rows.Next() {
		var i Wallet
		if err := rows.Scan(
			&i.ID,
			&i.MerchantID,
			&i.Type,
			&i.WalletID,
			&i.Name,
			&i.Status,
			&i.Description,
			&i.CreatedAt,
			&i.UpdatedAt,
			&i.PaymentMethods,
			&i.QrCode,
			&count,
		); err != nil {
			return nil, nil, err
		}

		walletList = append(walletList, i)
	}

	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	return walletList, &response.MetaData{Total: count, FilterParams: param}, nil
}
