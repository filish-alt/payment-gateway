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
	p.payment_request_id,
	p.provider_trans_id,
    p.payment_method_id,
    p.trans_time,
    p.acc_transaction_id,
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
			&i.ProviderTransID,
			&i.PaymentMethodID,
			&i.TransTime,
			&i.AccTransactionID,
			&i.PaymentRequestID,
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
	PaymentRequestID         uuid.NullUUID
	ProviderTransID          sql.NullString
	PaymentMethodID          uuid.NullUUID
	TransTime                sql.NullString
	AccTransactionID         uuid.NullUUID
}

// ListPaymentIntentsWithDetails provides comprehensive payment intent listing with related entities
// This serves as an alternative to the transactions API for user-centric transaction views
func (q *PersistenceDB) ListPaymentIntentsWithDetails(
	ctx context.Context,
	userPhone string,
	param pagewave.FilterParams,
) ([]PaymentIntentWithDetailsRow, *response.MetaData, error) {
	_, filterSQL := pagewave.GetFilterSQL(param)

	where := ""
	if len(filterSQL.Where) > 0 {
		where = fmt.Sprintf("AND (%s)", filterSQL.Where)
	}

	if len(filterSQL.Search) > 0 {
		if where != "" {
			where += fmt.Sprintf(" AND (%s)", filterSQL.Search)
		} else {
			where = fmt.Sprintf("AND (%s)", filterSQL.Search)
		}
	}

	orderBy := "ORDER BY p.created_at DESC"
	if len(filterSQL.Sort) > 0 {
		orderBy = fmt.Sprintf("ORDER BY %s", filterSQL.Sort)
	}

	limitOffset := ""
	if filterSQL.Limit > 0 {
		limitOffset = fmt.Sprintf("LIMIT %d OFFSET %d", filterSQL.Limit, filterSQL.Offset)
	}

	query := fmt.Sprintf(`
WITH matched_users AS (
    SELECT id::text AS id
    FROM %s.users
    WHERE phone = '%s'
),
matched_customers AS (
    SELECT id
    FROM customers
    WHERE phone_number = '%s'
),
total_count AS (
    SELECT COUNT(*) AS cnt
    FROM payment_intents p
    LEFT JOIN customers cu ON p.customer_id = cu.id
    LEFT JOIN merchants m ON p.merchant_id = m.id
    LEFT JOIN wallets w ON p.wallet_id = w.id
    LEFT JOIN user_subscription_payment_methods uspm ON p.user_subscription_method_id = uspm.id
    LEFT JOIN user_subscriptions us ON uspm.user_subscription_id = us.id
    LEFT JOIN prices pr ON us.price_id = pr.id
    LEFT JOIN products prod ON pr.product_id = prod.id
    LEFT JOIN payment_methods pm ON p.payment_method_id = pm.id
    LEFT JOIN bill_shares bs ON p.bill_share_id = bs.id
    LEFT JOIN payment_links pl ON p.payment_link_id = pl.id
    LEFT JOIN %s.users payer_u ON p.payer_user_id = payer_u.id::text
    LEFT JOIN %s.users participant_u ON p.participant_user_id = participant_u.id::text
    WHERE p.deleted_at IS NULL
      AND (
        (p.payment_type IN ('P2P', 'TOPUP')
          AND (p.payer_user_id IN (SELECT id FROM matched_users)
               OR p.participant_user_id IN (SELECT id FROM matched_users)))
        OR
        (p.payment_type NOT IN ('P2P','TOPUP')
          AND p.customer_id IN (SELECT id FROM matched_customers))
      )
      %s
)
SELECT
    p.id,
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
    p.provider_trans_id,
    p.payment_method_id,
    p.trans_time,
    p.acc_transaction_id,
    p.payment_request_id,
     CASE 
     WHEN cu.id IS NOT NULL 
	 THEN jsonb_build_object(
        'id', cu.id,
        'full_name', cu.full_name,
        'phone_number', cu.phone_number,
        'email', cu.email,
        'merchant_id', cu.merchant_id,
        'status', cu.status,
        'created_at', cu.created_at,
        'updated_at', cu.updated_at
     ) 
	END AS customer,
    CASE 
     WHEN m.id IS NOT NULL 
	 THEN jsonb_build_object(
        'id', m.id,
        'name', m.name,
        'phone_number', m.phone_number,
        'email', m.email,
        'status', m.status,
        'address', m.address,
        'merchant_name', m.merchant_name,
        'merchant_code', m.merchant_code,
        'logo', m.logo,
        'created_at', m.created_at,
        'updated_at', m.updated_at
    )
	END AS merchant,
    CASE 
     WHEN pm.id IS NOT NULL 
	 THEN jsonb_build_object(
        'id', pm.id,
        'label', pm.label,
        'name', pm.name,
        'logo', pm.logo,
        'status', pm.status,
        'web_support', pm.web_support,
        'bill_support', pm.bill_support,
        'recurring_support', pm.recurring_support,
        'require_payment_initiation', pm.require_payment_initiation,
        'payout_support', pm.payout_support,
        'require_account', pm.require_account,
        'created_at', pm.created_at,
        'updated_at', pm.updated_at
    ) 
	END AS payment_method,
    CASE 
     WHEN us.id IS NOT NULL 
	 THEN jsonb_build_object(
        'id', us.id,
        'customer_id', us.customer_id,
        'price_id', us.price_id,
        'status', us.status,
        'last_paid', us.last_paid,
        'next_payment_expected', us.next_payment_expected,
        'total_cycles_paid', us.total_cycles_paid,
        'current_period_start', us.current_period_start,
        'current_period_end', us.current_period_end,
        'trial_start', us.trial_start,
        'trial_end', us.trial_end,
        'third_party_id', us.third_party_id,
        'created_at', us.created_at,
        'updated_at', us.updated_at,
        'plan', jsonb_build_object(
            'id', prod.id,
            'name', prod.name,
            'description', prod.description,
            'merchant_id', prod.merchant_id,
            'picture_url', prod.picture_url,
            'amount', prod.amount,
            'type', prod.type,
            'status', prod.status,
            'created_at', prod.created_at,
            'updated_at', prod.updated_at,
            'price', jsonb_build_object(
                'id', pr.id,
                'name', pr.name,
                'amount', pr.amount,
                'currency_id', pr.currency_id,
                'frequency', pr.frequency,
                'frequency_interval', pr.frequency_interval,
                'recurring_cycle', pr.recurring_cycle,
                'description', pr.description,
                'status', pr.status,
                'created_at', pr.created_at,
                'updated_at', pr.updated_at
            )
        )
    ) 
	END AS subscription,
   CASE 
     WHEN bs.id IS NOT NULL 
	 THEN  jsonb_build_object(
        'id', bs.id,
        'payer_id', bs.payer_id,
        'note', bs.note,
        'payment_intent_id', bs.payment_intent_id,
        'share_type', bs.share_type,
        'status', bs.status,
        'created_at', bs.created_at,
        'updated_at', bs.updated_at
    )
	END AS bill_share,
    CASE 
     WHEN pl.id IS NOT NULL 
	 THEN jsonb_build_object(
        'id', pl.id,
        'merchant_id', pl.merchant_id,
        'code', pl.code,
        'title', pl.title,
        'description', pl.description,
        'total_amount', pl.total_amount,
        'currency_id', pl.currency_id,
        'status', pl.status,
        'expires_at', pl.expires_at,
        'max_usage', pl.max_usage,
        'created_at', pl.created_at,
        'updated_at', pl.updated_at
    )
	END AS payment_link,
    CASE 
     WHEN payer_u.id IS NOT NULL 
	 THEN jsonb_build_object(
        'id', payer_u.id,
        'first_name', payer_u.first_name,
        'last_name', payer_u.last_name,
        'middle_name', payer_u.middle_name,
        'phone', payer_u.phone,
        'email', payer_u.email,
        'profile_picture', payer_u.profile_picture
    )
	END AS payer_user,
    CASE 
     WHEN participant_u.id IS NOT NULL 
	 THEN jsonb_build_object(
        'id', participant_u.id,
        'first_name', participant_u.first_name,
        'last_name', participant_u.last_name,
        'middle_name', participant_u.middle_name,
        'phone', participant_u.phone,
        'email', participant_u.email,
        'profile_picture', participant_u.profile_picture
    )
	END AS participant_user,
    (SELECT cnt FROM total_count) AS total_count
FROM payment_intents p
LEFT JOIN customers cu ON p.customer_id = cu.id
LEFT JOIN merchants m ON p.merchant_id = m.id
LEFT JOIN wallets w ON p.wallet_id = w.id
LEFT JOIN user_subscription_payment_methods uspm ON p.user_subscription_method_id = uspm.id
LEFT JOIN user_subscriptions us ON uspm.user_subscription_id = us.id
LEFT JOIN prices pr ON us.price_id = pr.id
LEFT JOIN products prod ON pr.product_id = prod.id
LEFT JOIN payment_methods pm ON p.payment_method_id = pm.id
LEFT JOIN bill_shares bs ON p.bill_share_id = bs.id
LEFT JOIN payment_links pl ON p.payment_link_id = pl.id
LEFT JOIN %s.users payer_u ON p.payer_user_id = payer_u.id::text
LEFT JOIN %s.users participant_u ON p.participant_user_id = participant_u.id::text
WHERE p.deleted_at IS NULL
  AND (
    (p.payment_type IN ('P2P','TOPUP')
      AND (p.payer_user_id IN (SELECT id FROM matched_users)
           OR p.participant_user_id IN (SELECT id FROM matched_users)))
    OR
    (p.payment_type NOT IN ('P2P','TOPUP')
      AND p.customer_id IN (SELECT id FROM matched_customers))
  )
  %s
%s %s`,
		q.options.SSODB, userPhone, // matched_users CTE
		userPhone,                        // matched_customers CTE
		q.options.SSODB, q.options.SSODB, // total_count CTE joins
		where,                            // additional filters in total_count
		q.options.SSODB, q.options.SSODB, // main query joins
		where, // additional filters in main query
		orderBy, limitOffset)

	rows, err := q.Pool.Query(ctx, query)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var (
		items []PaymentIntentWithDetailsRow
		count int
	)

	for rows.Next() {
		var i PaymentIntentWithDetailsRow
		if err := rows.Scan(
			&i.ID,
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
			&i.ProviderTransID,
			&i.PaymentMethodID,
			&i.TransTime,
			&i.AccTransactionID,
			&i.PaymentRequestID,
			&i.Customer,
			&i.Merchant,
			&i.PaymentMethod,
			&i.Subscription,
			&i.BillShare,
			&i.PaymentLink,
			&i.PayerUser,
			&i.ParticipantUser,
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

// PaymentIntentWithDetailsRow represents a comprehensive payment intent with all related entities
type PaymentIntentWithDetailsRow struct {
	ID                       uuid.UUID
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
	ProviderCut              decimal.NullDecimal
	ConfigVersion            sql.NullInt32
	PaymentMethodList        []uuid.UUID
	WalletID                 uuid.NullUUID
	Channel                  db.NullPaymentChannel
	PaymentLinkID            uuid.NullUUID
	PayerUserID              sql.NullString
	ParticipantUserID        sql.NullString
	BillShareID              uuid.NullUUID
	ParticipantID            uuid.NullUUID
	ProviderTransID          sql.NullString
	PaymentMethodID          uuid.NullUUID
	TransTime                sql.NullString
	AccTransactionID         uuid.NullUUID
	PaymentRequestID         uuid.NullUUID
	// Related entity JSON objects
	Customer        pgtype.JSONB
	Merchant        pgtype.JSONB
	PaymentMethod   pgtype.JSONB
	Subscription    pgtype.JSONB
	BillShare       pgtype.JSONB
	PaymentLink     pgtype.JSONB
	PayerUser       pgtype.JSONB
	ParticipantUser pgtype.JSONB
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

	if err := tx.Commit(ctx); err != nil {
		return db.PaymentIntent{}, errors.ErrUnableToCreate.Wrap(err, "error committing transaction")
	}

	return pay, nil
}

// ListPaymentIntentsWithDetails provides comprehensive payment intent listing with related entities
// This serves as an alternative to the transactions API for merchant-centric transaction views
func (q *PersistenceDB) ListPaymentIntentsWithDetailsMerchant(
	ctx context.Context,
	merchantID uuid.UUID,
	param pagewave.FilterParams,
) ([]PaymentIntentWithDetailsRow, *response.MetaData, error) {

	baseWhere := "p.deleted_at IS NULL AND p.merchant_id = $1 AND p.payment_type IN ('ONETIME','RECURRING')"

	filterParam := pagewave.GetFilterSQLWithCustomWhere(baseWhere, param)

	where := ""
	if len(filterParam.Where) > 0 {
		where = fmt.Sprintf("AND (%s)", filterParam.Where)
	}
	if len(filterParam.Search) > 0 {
		where += fmt.Sprintf(" AND (%s)", filterParam.Search)
	}

	orderBy := "ORDER BY p.created_at DESC"
	if len(filterParam.Sort) > 0 {
		orderBy = "ORDER BY " + filterParam.Sort
	}

	limitOffset := ""
	if filterParam.Limit > 0 {
		limitOffset = fmt.Sprintf("LIMIT %d OFFSET %d", filterParam.Limit, filterParam.Offset)
	}

	query := fmt.Sprintf(`
	WITH total_count AS (
		SELECT COUNT(*) AS cnt
		FROM payment_intents p
		LEFT JOIN customers cu ON p.customer_id = cu.id
		LEFT JOIN payment_links pl ON p.payment_link_id = pl.id
		WHERE %s %s
	)
	SELECT
		p.id,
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
		p.provider_trans_id,
		p.payment_method_id,
		p.trans_time,
		p.acc_transaction_id,
		p.payment_request_id,

		-- Customer JSON
		CASE WHEN cu.id IS NOT NULL THEN jsonb_build_object(
			'id', cu.id,
			'full_name', cu.full_name,
			'phone_number', cu.phone_number,
			'email', cu.email
		) END AS customer,

		-- Payment Method JSON
		CASE WHEN pm.id IS NOT NULL THEN jsonb_build_object(
			'id', pm.id,
			'name', pm.name,
			'label', pm.label,
			'logo', pm.logo
		) END AS payment_method,

		-- Subscription JSON
		CASE WHEN us.id IS NOT NULL THEN jsonb_build_object(
			'id', us.id,
			'status', us.status,
			'next_payment_expected', us.next_payment_expected
		) END AS subscription,

		-- Payment link JSON
		CASE WHEN pl.id IS NOT NULL THEN jsonb_build_object(
			'id', pl.id,
			'title', pl.title,
			'code', pl.code,
			'total_amount', pl.total_amount
		) END AS payment_link,

		(SELECT cnt FROM total_count) AS total_count

	FROM payment_intents p
	LEFT JOIN customers cu ON p.customer_id = cu.id
	LEFT JOIN user_subscription_payment_methods uspm ON p.user_subscription_method_id = uspm.id
	LEFT JOIN user_subscriptions us ON uspm.user_subscription_id = us.id
	LEFT JOIN payment_methods pm ON p.payment_method_id = pm.id
	LEFT JOIN payment_links pl ON p.payment_link_id = pl.id

	WHERE %s %s %s %s;
	`, baseWhere, where, baseWhere, where, orderBy, limitOffset)

	// Execute query safely (merchantID passed as parameter)
	rows, err := q.Pool.Query(ctx, query, merchantID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var (
		items []PaymentIntentWithDetailsRow
		count int
	)

	for rows.Next() {
		var i PaymentIntentWithDetailsRow
		if err := rows.Scan(
			&i.ID,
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
			&i.ProviderTransID,
			&i.PaymentMethodID,
			&i.TransTime,
			&i.AccTransactionID,
			&i.PaymentRequestID,
			&i.Customer,
			&i.PaymentMethod,
			&i.Subscription,
			&i.PaymentLink,
			&count,
		); err != nil {
			return nil, nil, err
		}
		items = append(items, i)
	}

	if err = rows.Err(); err != nil {
		return nil, nil, err
	}

	return items, &response.MetaData{Total: count, FilterParams: param}, nil
}
