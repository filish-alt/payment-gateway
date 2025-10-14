package persistencedb

import (
	"context"
	"database/sql"
	"fmt"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/response"
	"time"

	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/google/uuid"
	"github.com/jackc/pgtype"
	"github.com/shopspring/decimal"
)

type GetBillshareWithParticipantsRow struct {
	ID                    uuid.UUID
	PayerID               string
	Note                  sql.NullString
	PaymentIntentID       uuid.NullUUID
	ShareType             db.BillShareType
	Status                db.BillShareStatus
	CreatedAt             time.Time
	UpdatedAt             time.Time
	BillShareParticipants pgtype.JSON
}

type GetBillShareWithParticipantRow struct {
	ID                        uuid.UUID
	PayerID                   string
	Note                      sql.NullString
	PaymentIntentID           uuid.NullUUID
	ShareType                 db.BillShareType
	Status                    db.BillShareStatus
	CreatedAt                 time.Time
	UpdatedAt                 time.Time
	ParticipantID             uuid.UUID
	ParticipantUserID         string
	ParticipantAmount         decimal.Decimal
	ParticipantStatus         db.Status
	ParticipantPaidAt         sql.NullTime
	ParticipantCreatedAt      time.Time
	ParticipantUpdatedAt      time.Time
	ParticipantFirstName      sql.NullString
	ParticipantMiddleName     sql.NullString
	ParticipantLastName       sql.NullString
	ParticipantPhone          sql.NullString
	ParticipantEmail          sql.NullString
	ParticipantGender         sql.NullString
	ParticipantProfilePicture sql.NullString
}

type GetUserBillShareRequestsRow struct {
	ID                   uuid.UUID
	PayerID              string
	Note                 sql.NullString
	PaymentIntentID      uuid.NullUUID
	ShareType            db.BillShareType
	Status               db.BillShareStatus
	CreatedAt            time.Time
	UpdatedAt            time.Time
	ParticipantID        uuid.UUID
	ParticipantUserID    string
	ParticipantAmount    decimal.Decimal
	ParticipantStatus    db.Status
	ParticipantPaidAt    sql.NullTime
	ParticipantCreatedAt time.Time
	ParticipantUpdatedAt time.Time
	PayerFirstName       sql.NullString
	PayerMiddleName      sql.NullString
	PayerLastName        sql.NullString
	PayerPhone           sql.NullString
	PayerEmail           sql.NullString
	PayerProfilePicture  sql.NullString
}

func (q *PersistenceDB) GetBillShareWithParticipant(
	ctx context.Context,
	shareID uuid.UUID,
	userID string,
) (*GetBillShareWithParticipantRow, error) {
	var GetBillShareWithParticipant = `
select
 bs.id,
 bs.payer_id,
 bs.note,
 bs.payment_intent_id,
 bs.share_type,
 bs.status,
 bs.created_at,
 bs.updated_at,
 bsp.id as participant_id,
 bsp.user_id as participant_user_id,
 bsp.amount as participant_amount,
 bsp.status as participant_status,
 bsp.paid_at as participant_paid_at,
 bsp.created_at as participant_created_at,
 bsp.updated_at as participant_updated_at,
 ssou.first_name as participant_first_name,
 ssou.middle_name as participant_middle_name,
 ssou.last_name as participant_last_name,
 ssou.phone as participant_phone,
 ssou.email as participant_email,
 ssou.gender as participant_gender,
 ssou.profile_picture as participant_profile_picture
from bill_shares bs 
join bill_share_participants bsp on bs.id=bsp.share_id
JOIN  ` + fmt.Sprintf("%s.users", q.options.SSODB) + ` ssou ON bsp.user_id = ssou.id::string
where bs.id=$1 and bsp.user_id=$2 and bs.deleted_at is null and bsp.deleted_at is null
`

	row := q.Pool.QueryRow(ctx, GetBillShareWithParticipant, shareID, userID)

	var i GetBillShareWithParticipantRow

	err := row.Scan(
		&i.ID,
		&i.PayerID,
		&i.Note,
		&i.PaymentIntentID,
		&i.ShareType,
		&i.Status,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.ParticipantID,
		&i.ParticipantUserID,
		&i.ParticipantAmount,
		&i.ParticipantStatus,
		&i.ParticipantPaidAt,
		&i.ParticipantCreatedAt,
		&i.ParticipantUpdatedAt,
		&i.ParticipantFirstName,
		&i.ParticipantMiddleName,
		&i.ParticipantLastName,
		&i.ParticipantPhone,
		&i.ParticipantEmail,
		&i.ParticipantGender,
		&i.ParticipantProfilePicture,
	)

	return &i, err
}

func (q *PersistenceDB) GetBillshareWithParticipants(
	ctx context.Context,
	shareID uuid.UUID,
) (*GetBillshareWithParticipantsRow, error) {
	var getBillshareWithParticipants = `
select
 bs.id,
 bs.payer_id,
 bs.note,
 bs.payment_intent_id,
 bs.share_type,
 bs.status,
 bs.created_at,
 bs.updated_at,
	COALESCE(json_agg(
	json_build_object(
		'id', bsp.id,
		'share_id', bsp.share_id,
		'paid_at', bsp.paid_at,
		'amount', bsp.amount,
		'status', bsp.status,
		'user_id', bsp.user_id,
		'created_at', bsp.created_at,
		'updated_at', bsp.updated_at,
		'first_name', ssou.first_name,
		'middle_name', ssou.middle_name,
		'last_name', ssou.last_name,
		'phone_number', ssou.phone,
		'email', ssou.email,
		'gender', ssou.gender,
		'profile_picture', ssou.profile_picture
	)
 )filter (where bsp.id is not null),'[]')::json AS bill_share_participants
from bill_shares bs 
left join bill_share_participants bsp on bs.id=bsp.share_id and bsp.deleted_at is null
left JOIN  ` + fmt.Sprintf("%s.users", q.options.SSODB) + ` ssou ON bsp.user_id = ssou.id::string
where bs.id=$1 and bs.deleted_at is null
group 
by bs.id, 
bs.payer_id, 
bs.note, 
bs.payment_intent_id, 
bs.share_type, 
bs.status, 
bs.created_at, 
bs.updated_at
`

	row := q.Pool.QueryRow(ctx, getBillshareWithParticipants, shareID)

	var i GetBillshareWithParticipantsRow

	err := row.Scan(
		&i.ID,
		&i.PayerID,
		&i.Note,
		&i.PaymentIntentID,
		&i.ShareType,
		&i.Status,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.BillShareParticipants,
	)

	return &i, err
}

// GetUserBillShareRequests - For participants: Get bill share requests where user is a participant
func (q *PersistenceDB) GetUserBillShareRequests(
	ctx context.Context,
	userID string,
) ([]GetUserBillShareRequestsRow, error) {
	var getUserBillShareRequests = `
SELECT 
    bs.id,
    bs.payer_id,
    bs.note,
    bs.payment_intent_id,
    bs.share_type,
    bs.status,
    bs.created_at,
    bs.updated_at,
    bsp.id as participant_id,
    bsp.user_id as participant_user_id,
    bsp.amount as participant_amount,
    bsp.status as participant_status,
    bsp.paid_at as participant_paid_at,
    bsp.created_at as participant_created_at,
    bsp.updated_at as participant_updated_at,
    payer.first_name as payer_first_name,
    payer.middle_name as payer_middle_name,
    payer.last_name as payer_last_name,
    payer.phone as payer_phone,
    payer.email as payer_email,
    payer.profile_picture as payer_profile_picture
FROM bill_shares bs
JOIN bill_share_participants bsp ON bs.id = bsp.share_id
JOIN ` + fmt.Sprintf("%s.users", q.options.SSODB) + ` payer ON bs.payer_id = payer.id::string
WHERE bsp.user_id = $1 
      AND bs.deleted_at IS NULL 
      AND bsp.deleted_at IS NULL
ORDER BY bs.created_at DESC
`

	rows, err := q.Pool.Query(ctx, getUserBillShareRequests, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []GetUserBillShareRequestsRow

	for rows.Next() {
		var i GetUserBillShareRequestsRow
		if err := rows.Scan(
			&i.ID,
			&i.PayerID,
			&i.Note,
			&i.PaymentIntentID,
			&i.ShareType,
			&i.Status,
			&i.CreatedAt,
			&i.UpdatedAt,
			&i.ParticipantID,
			&i.ParticipantUserID,
			&i.ParticipantAmount,
			&i.ParticipantStatus,
			&i.ParticipantPaidAt,
			&i.ParticipantCreatedAt,
			&i.ParticipantUpdatedAt,
			&i.PayerFirstName,
			&i.PayerMiddleName,
			&i.PayerLastName,
			&i.PayerPhone,
			&i.PayerEmail,
			&i.PayerProfilePicture,
		); err != nil {
			return nil, err
		}

		items = append(items, i)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}

// ListPayerBillShares - For payers: Get bill shares created by the user as payer
func (q *PersistenceDB) ListPayerBillShares(
	ctx context.Context,
	payerID string,
	param pagewave.FilterParams,
) ([]GetBillshareWithParticipantsRow, *response.MetaData, error) {
	// Add payer_id filter to the existing filters
	filterParam := pagewave.GetFilterSQLWithCustomWhere(
		fmt.Sprintf("bs.payer_id = '%s' AND bs.deleted_at IS NULL", payerID), param)

	filterParam.GroupBy = `bs.id,
	 bs.payer_id,
	  bs.note,
	   bs.payment_intent_id,
	    bs.share_type,
		 bs.status,
		  bs.created_at,
		   bs.updated_at,
		    total_count`

	sql := pagewave.GetSelectColumnsQueryWithJoins([]string{
		`bs.id,
		bs.payer_id,
		bs.note,
		bs.payment_intent_id,
		bs.share_type,
		bs.status,
		bs.created_at,
		bs.updated_at,
		COALESCE(json_agg(
			json_build_object(
				'id', bsp.id,
				'share_id', bsp.share_id,
				'paid_at', bsp.paid_at,
				'amount', bsp.amount,
				'status', bsp.status,
				'user_id', bsp.user_id,
				'created_at', bsp.created_at,
				'updated_at', bsp.updated_at,
				'first_name', ssou.first_name,
				'middle_name', ssou.middle_name,
				'last_name', ssou.last_name,
				'phone_number', ssou.phone,
				'email', ssou.email,
				'gender', ssou.gender,
				'profile_picture', ssou.profile_picture
			)
		)filter (where bsp.id is not null),'[]')::json AS bill_share_participants`,
	}, pagewave.Table{
		Name:  "bill_shares",
		Alias: "bs",
	}, []pagewave.JOIN{
		{
			Table: pagewave.Table{
				Name:  "bill_share_participants",
				Alias: "bsp",
			},
			JoinType: "LEFT JOIN",
			On:       "bs.id = bsp.share_id AND bsp.deleted_at IS NULL",
		},
		{
			Table: pagewave.Table{
				Name:  fmt.Sprintf("%s.users", q.options.SSODB),
				Alias: "ssou",
			},
			JoinType: "LEFT JOIN",
			On:       "bsp.user_id = ssou.id::string",
		},
	}, filterParam)

	rows, err := q.Pool.Query(ctx, sql)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var (
		items []GetBillshareWithParticipantsRow
		count int
	)

	for rows.Next() {
		var i GetBillshareWithParticipantsRow
		if err := rows.Scan(
			&i.ID,
			&i.PayerID,
			&i.Note,
			&i.PaymentIntentID,
			&i.ShareType,
			&i.Status,
			&i.CreatedAt,
			&i.UpdatedAt,
			&i.BillShareParticipants,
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

func (q *PersistenceDB) GetUserBillShareRequestsWithFilter(
	ctx context.Context,
	userID string,
	param pagewave.FilterParams,
) ([]GetUserBillShareRequestsRow, *response.MetaData, error) {
	// Add user_id filter to the existing filters
	filterParam := pagewave.GetFilterSQLWithCustomWhere(
		fmt.Sprintf("bsp.user_id = '%s' AND bs.deleted_at IS NULL AND bsp.deleted_at IS NULL", userID), param)

	sql := pagewave.GetSelectColumnsQueryWithJoins([]string{
		`bs.id,
		bs.payer_id,
		bs.note,
		bs.payment_intent_id,
		bs.share_type,
		bs.status,
		bs.created_at,
		bs.updated_at,
		bsp.id as participant_id,
		bsp.user_id as participant_user_id,
		bsp.amount as participant_amount,
		bsp.status as participant_status,
		bsp.paid_at as participant_paid_at,
		bsp.created_at as participant_created_at,
		bsp.updated_at as participant_updated_at,
		payer_u.first_name as payer_first_name,
		payer_u.middle_name as payer_middle_name,
		payer_u.last_name as payer_last_name,
		payer_u.phone as payer_phone,
		payer_u.email as payer_email,
		payer_u.profile_picture as payer_profile_picture`,
	}, pagewave.Table{
		Name:  "bill_shares",
		Alias: "bs",
	}, []pagewave.JOIN{
		{
			Table: pagewave.Table{
				Name:  "bill_share_participants",
				Alias: "bsp",
			},
			JoinType: "JOIN",
			On:       "bs.id = bsp.share_id",
		},
		{
			Table: pagewave.Table{
				Name:  fmt.Sprintf("%s.users", q.options.SSODB),
				Alias: "payer_u",
			},
			JoinType: "JOIN",
			On:       "bs.payer_id = payer_u.id::string",
		},
	}, filterParam)

	rows, err := q.Pool.Query(ctx, sql)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var (
		items []GetUserBillShareRequestsRow
		count int
	)

	for rows.Next() {
		var i GetUserBillShareRequestsRow
		if err := rows.Scan(
			&i.ID,
			&i.PayerID,
			&i.Note,
			&i.PaymentIntentID,
			&i.ShareType,
			&i.Status,
			&i.CreatedAt,
			&i.UpdatedAt,
			&i.ParticipantID,
			&i.ParticipantUserID,
			&i.ParticipantAmount,
			&i.ParticipantStatus,
			&i.ParticipantPaidAt,
			&i.ParticipantCreatedAt,
			&i.ParticipantUpdatedAt,
			&i.PayerFirstName,
			&i.PayerMiddleName,
			&i.PayerLastName,
			&i.PayerPhone,
			&i.PayerEmail,
			&i.PayerProfilePicture,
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
