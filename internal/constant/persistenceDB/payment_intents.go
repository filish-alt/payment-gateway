package persistencedb

import (
	"context"
	"database/sql"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"time"

	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/google/uuid"
	"github.com/jackc/pgtype"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (q *PersistenceDB) GetPaymentList(ctx context.Context,
	param pagewave.FilterParams) ([]GetPaymentListRow, *response.MetaData, error) {
	filterParam := pagewave.GetFilterSQLWithCustomWhere("p.deleted_at IS NULL", param)

	sql := pagewave.GetSelectColumnsQueryWithJoins([]string{
		`
    p.id,
	p.discount_id,
    p.third_party_payment_id,
    p.user_subscription_method_id,
    p.payment_type,
    p.amount,
    p.status,
    p.reason_failed,
    p.currency_id,
    p.callback_url,
    p.return_url,
    p.branch_id,
    p.description,
    p.extra,
    p.split_bill,
    p.bill_ref_no,
    p.merchant_id,
    p.created_at,
    p.updated_at,
    p.provider_cut,
	p.config_version,
	p.payment_method_list,
	p.wallet_id,
	p.channel,
	p.payment_link_id,
	p.payer_user_id,
	p.participant_user_id,
	p.bill_share_id,
	p.participant_id,
    jsonb_build_object(
        'id', cu.id, 
        'full_name', cu.full_name,
        'merchant_id', cu.merchant_id,
        'phone_number', cu.phone_number,
        'email', cu.email,
        'status', cu.status,
        'created_at', cu.created_at,
        'updated_at', cu.updated_at
    ) AS customer,
	json_build_object(
		'id', c.id,
		'name', c.name,
		'code', c.code,
		'created_at',c.created_at,
		'status',c.status
	 ) AS currency,
	 json_build_object(
	   'id',m.id,
	   'name',m.name,
	   'status',m.status,
	   'email',m.email,
	   'phone_number',m.phone_number,
	   'address',m.address,
	   'merchant_name',m.merchant_name,
	   'logo',m.logo,
	   'created_at',m.created_at
	 ) as merchant,
	json_build_object(
    'id', w.id,
    'merchant_id', w.merchant_id,
    'type', w.type, 
    'wallet_id', w.wallet_id, 
    'name', w.name,
    'description', w.description,
    'created_at', w.created_at,
    'updated_at', w.updated_at
  ) AS wallet
`,
	}, pagewave.Table{
		Name:  "payment_intents",
		Alias: "p",
	}, []pagewave.JOIN{
		{
			Table: pagewave.Table{
				Name:  "customers",
				Alias: "cu",
			},
			JoinType: "JOIN",
			On:       "p.customer_id=cu.id",
		},
		{
			Table: pagewave.Table{
				Name:  "currencies",
				Alias: "c",
			},
			JoinType: "JOIN",
			On:       "p.currency_id=c.id",
		},
		{
			Table: pagewave.Table{
				Name:  "wallets",
				Alias: "w",
			},
			JoinType: "JOIN",
			On:       "p.wallet_id=w.id",
		},
		{
			Table: pagewave.Table{
				Name:  "merchants",
				Alias: "m",
			},
			JoinType: "JOIN",
			On:       "p.merchant_id=m.id",
		}}, filterParam)

	rows, err := q.Pool.Query(ctx, sql)
	if err != nil {
		return nil, nil, err
	}

	defer rows.Close()

	var count int

	var items []GetPaymentListRow

	for rows.Next() {
		var i GetPaymentListRow
		if err := rows.Scan(
			&i.ID,
			&i.DiscountID,
			&i.ThirdPartyPaymentID,
			&i.UserSubscriptionMethodID,
			&i.PaymentType,
			&i.Amount,
			&i.Status,
			&i.ReasonFailed,
			&i.CurrencyID,
			&i.CallbackURL,
			&i.ReturnURL,
			&i.BranchID,
			&i.Description,
			&i.Extra,
			&i.SplitBill,
			&i.BillRefNo,
			&i.MerchantID,
			&i.CreatedAt,
			&i.UpdatedAt,
			&i.ProviderCut,
			&i.ConfigVersion,
			&i.PaymentMethodList,
			&i.WalletID,
			&i.Channel,
			&i.PaymentLinkID,
			&i.PayerUserID,
			&i.ParticipantUserID,
			&i.BillShareID,
			&i.ParticipantID,
			&i.Customer,
			&i.Currency,
			&i.Merchant,
			&i.Wallet,
			&count,
		); err != nil {
			return nil, nil, err
		}

		items = append(items, i)
	}

	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	return items, &response.MetaData{Total: count, FilterParams: param}, nil
}

type GetPaymentListRow struct {
	ID                       uuid.UUID
	DiscountID               uuid.NullUUID
	ThirdPartyPaymentID      sql.NullString
	UserSubscriptionMethodID uuid.NullUUID
	PaymentType              string
	Amount                   decimal.Decimal
	Status                   sql.NullString
	ReasonFailed             sql.NullString
	CurrencyID               uuid.UUID
	CallbackURL              sql.NullString
	ReturnURL                sql.NullString
	BranchID                 uuid.NullUUID
	Description              sql.NullString
	Extra                    pgtype.JSON
	SplitBill                constant.Status
	BillRefNo                sql.NullString
	MerchantID               uuid.NullUUID
	CreatedAt                time.Time
	UpdatedAt                time.Time
	Customer                 pgtype.JSONB
	Currency                 pgtype.JSONB
	Merchant                 pgtype.JSONB
	Wallet                   pgtype.JSONB
	ConfigVersion            sql.NullInt32
	ProviderCut              decimal.NullDecimal
	PaymentMethodList        []uuid.UUID
	WalletID                 uuid.NullUUID
	PayerUserID              sql.NullString
	ParticipantUserID        sql.NullString
	BillShareID              uuid.NullUUID
	ParticipantID            uuid.NullUUID
	Channel                  db.NullPaymentChannel
	PaymentLinkID            uuid.NullUUID
}

func (q *PersistenceDB) CreatePaymentIntent(ctx context.Context,
	param db.CreatePaymentIntentParams,
	splitRule []dto.CreateSplitPaymentRule) (db.PaymentIntent, error) {
	tx, err := q.Pool.Begin(ctx)
	if err != nil {
		return db.PaymentIntent{}, errors.ErrUnableToCreate.Wrap(err, "error starting transaction")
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

	pay, err := tQ.CreatePaymentIntent(ctx, param)
	if err != nil {
		return db.PaymentIntent{}, err
	}

	for _, v := range splitRule {
		_, err = tQ.CreateSplitPaymentRule(ctx, db.CreateSplitPaymentRuleParams{
			PaymentIntentID: pay.ID,
			MerchantID:      v.MerchantID,
			SplitRatio:      v.SplitRatio,
			SplitType:       db.AmountType(v.SplitType),
		})
		if err != nil {
			return db.PaymentIntent{}, err
		}
	}

	if err = tx.Commit(ctx); err != nil {
		return db.PaymentIntent{}, errors.ErrUnableToCreate.Wrap(err, "error committing transaction")
	}

	return pay, nil
}
