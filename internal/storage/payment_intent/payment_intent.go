package paymentintent

import (
	"context"
	"encoding/json"
	"time"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/errors/sqlcerr"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"
	"paymentgateway/platform/utils"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"github.com/google/uuid"

	"go.uber.org/zap"
)

type paymentIntentPersistence struct {
	persistenceQueries persistencedb.PersistenceDB
	logger             logit.Logger
}

func InitPaymentIntent(persistenceQueries persistencedb.PersistenceDB,
	logger logit.Logger) storage.PaymentIntent {
	return &paymentIntentPersistence{
		logger:             logger,
		persistenceQueries: persistenceQueries,
	}
}

func (p *paymentIntentPersistence) CreatePaymentIntent(ctx context.Context,
	param dto.CreatePaymentIntent) (*dto.PaymentIntent, error) {
	extra, err := json.Marshal(param.Extra)
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "error marshalling column extra")
		p.logger.Error(ctx, "error marshalling column extra", zap.Error(err))

		return nil, err
	}

	paymentIntent, err := p.persistenceQueries.CreatePaymentIntent(ctx, db.CreatePaymentIntentParams{
		ThirdPartyPaymentID:      sql.StringOrNull(param.ThirdPartyPaymentID),
		UserSubscriptionMethodID: sql.UUIDOrNull(param.UserSubscriptionMethodID),
		PaymentType:              string(param.PaymentType),
		Amount:                   param.Amount,
		Status:                   db.PaymentStatus(param.Status),
		ReasonFailed:             sql.StringOrNull(param.ReasonFailed),
		CurrencyID:               param.CurrencyID,
		CallbackUrl:              sql.StringOrNull(param.CallBackURL),
		ReturnUrl:                sql.StringOrNull(param.ReturnURL),
		BranchID:                 sql.UUIDOrNull(param.BranchID),
		Description:              sql.StringOrNull(param.Description),
		Extra:                    utils.MapJSONOrNull(extra),
		CustomerID:               sql.UUIDOrNull(param.CustomerID),
		SplitBill:                db.StatusBool(param.SplitBill),
		BillRefNo:                sql.StringOrNull(param.BillRefNO),
		MerchantID:               sql.UUIDOrNull(param.MerchantID),
		ConfigVersion:            sql.PositiveInt32OrNull(param.ConfigVersion),
		ProviderCut:              sql.DecimalOrNull(param.ProviderCut),
		PaymentMethodList:        param.PaymentMethodList,
		WalletID:                 sql.UUIDOrNull(param.WalletID),
		Channel: db.NullPaymentChannel{
			PaymentChannel: db.PaymentChannel(param.Channel),
			Valid:          param.Channel != constant.Channel(""),
		},
		PaymentLinkID:     sql.UUIDOrNull(param.PaymentLinkID),
		PayerUserID:       sql.StringOrNull(param.PayerUserID),
		ParticipantUserID: sql.StringOrNull(param.ParticipantUserID),
		BillShareID:       sql.UUIDOrNull(param.BillShareID),
		ParticipantID:     sql.UUIDOrNull(param.ParticipantID),
	}, param.SplitPaymentRules)
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create payment intent")
		p.logger.Named("Create Payment Intent Storage").Error(ctx,
			"unable to create payment intent", zap.Error(err))

		return nil, err
	}

	extraMap := make(map[string]any)
	if paymentIntent.Extra.Bytes != nil {
		if err := json.Unmarshal(paymentIntent.Extra.Bytes, &extraMap); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal extra fields")
			p.logger.Error(ctx,
				"unable to unmarshal extra fields", zap.Error(err),
				zap.String("extra", string(paymentIntent.Extra.Bytes)))

			return nil, err
		}
	}

	return &dto.PaymentIntent{
		ID:                       paymentIntent.ID,
		ThirdPartyPaymentID:      paymentIntent.ThirdPartyPaymentID.String,
		UserSubscriptionMethodID: paymentIntent.UserSubscriptionMethodID.UUID,
		PaymentType:              constant.PaymentType(paymentIntent.PaymentType),
		Amount:                   paymentIntent.Amount,
		Status:                   constant.Status(paymentIntent.Status),
		ReasonFailed:             paymentIntent.ReasonFailed.String,
		CurrencyID:               paymentIntent.CurrencyID,
		CallBackURL:              paymentIntent.CallbackUrl.String,
		ReturnURL:                paymentIntent.ReturnUrl.String,
		BranchID:                 paymentIntent.BranchID.UUID,
		Description:              paymentIntent.Description.String,
		Extra:                    extraMap,
		Customer:                 &dto.Customer{ID: paymentIntent.CustomerID.UUID},
		BillRefNO:                paymentIntent.BillRefNo.String,
		SplitBill:                constant.StatusBool(paymentIntent.SplitBill),
		CreatedAt:                paymentIntent.CreatedAt,
		UpdatedAt:                paymentIntent.UpdatedAt,
		MerchantID:               paymentIntent.MerchantID.UUID,
		ConfigVersion:            paymentIntent.ConfigVersion.Int32,
		ProviderCut:              paymentIntent.ProviderCut.Decimal,
		PaymentMethodList:        paymentIntent.PaymentMethodList,
		WalletID:                 paymentIntent.WalletID.UUID,
		Wallet:                   dto.Wallet{ID: paymentIntent.WalletID.UUID},
		PaymentLinkID:            paymentIntent.PaymentLinkID.UUID,
		Channel:                  constant.Channel(paymentIntent.Channel.PaymentChannel),
		PayerUserID:              paymentIntent.PayerUserID.String,
		ParticipantUserID:        paymentIntent.ParticipantUserID.String,
		BillShareID:              paymentIntent.BillShareID.UUID,
		ParticipantID:            paymentIntent.ParticipantID.UUID,
	}, nil
}

func (p *paymentIntentPersistence) UpdatePaymentIntent(ctx context.Context,
	param dto.CreatePaymentIntent) (*dto.PaymentIntent, error) {
	extra, err := json.Marshal(param.Extra)
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "error marshalling column extra")
		p.logger.Error(ctx, "error marshalling column extra", zap.Error(err))

		return nil, err
	}

	if _, err := p.persistenceQueries.UpdatePaymentIntent(ctx, db.UpdatePaymentIntentParams{
		ID:         param.ID,
		DiscountID: sql.UUIDOrNull(param.DiscountID),
		Status: db.NullPaymentStatus{
			PaymentStatus: db.PaymentStatus(param.Status),
			Valid:         param.Status != constant.Status(""),
		},
		ReasonFailed:     sql.StringOrNull(param.ReasonFailed),
		Description:      sql.StringOrNull(param.Description),
		Extra:            utils.MapJSONOrNull(extra),
		ConfigVersion:    sql.PositiveInt32OrNull(param.ConfigVersion),
		ProviderCut:      sql.DecimalOrNull(param.ProviderCut),
		Amount:           sql.DecimalOrNull(param.Amount),
		ProviderTransID:  sql.StringOrNull(param.ProviderTransID),
		PaymentMethodID:  sql.UUIDOrNull(param.PaymentMethodID),
		TransTime:        sql.StringOrNull(param.TransTime),
		AccTransactionID: sql.UUIDOrNull(param.AccTransactionID),
	}); err != nil {
		err = errors.ErrUnableToUpdate.Wrap(err, "unable to update payment intent")
		p.logger.Error(ctx,
			"unable to update payment intent", zap.Error(err))

		return nil, err
	}

	return p.GetPaymentIntentDetail(ctx, param.ID, uuid.Nil)
}

func (p *paymentIntentPersistence) GetPaymentIntentDetail(ctx context.Context,
	id, merchantID uuid.UUID) (*dto.PaymentIntent, error) {
	paymentIntent, err := p.persistenceQueries.GetPaymentIntentDetail(ctx, db.GetPaymentIntentDetailParams{
		ID:         id,
		MerchantID: sql.UUIDOrNull(merchantID),
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "payment intent not found")
			p.logger.Error(ctx,
				"payment intent not found",
				zap.Error(err),
				zap.String("payment_intent_id", id.String()),
				zap.String("merchant_id", merchantID.String()),
			)

			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to get payment intent")
		p.logger.Error(ctx, "unable to unable to get payment intent detail",
			zap.String("payment_intent_id", id.String()),
			zap.String("merchant_id", merchantID.String()),
			zap.Error(err))

		return nil, err
	}

	extraMap := make(map[string]any)
	if paymentIntent.Extra.Bytes != nil {
		if err := json.Unmarshal(paymentIntent.Extra.Bytes, &extraMap); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal extra fields")
			p.logger.Error(ctx,
				"unable to unmarshal extra fields", zap.Error(err),
				zap.String("extra", string(paymentIntent.Extra.Bytes)))

			return nil, err
		}
	}

	currency := dto.Currency{}
	if paymentIntent.Currency.Bytes != nil {
		if err := json.Unmarshal(paymentIntent.Currency.Bytes, &currency); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal currency fields")
			p.logger.Error(ctx,
				"unable to unmarshal currency fields", zap.Error(err),
				zap.String("currency", string(paymentIntent.Currency.Bytes)))

			return nil, err
		}
	}

	merchant := dto.Merchant{}
	if paymentIntent.Merchant.Bytes != nil {
		if err := json.Unmarshal(paymentIntent.Merchant.Bytes, &merchant); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal merchant fields")
			p.logger.Error(ctx,
				"unable to unmarshal merchant fields", zap.Error(err),
				zap.String("merchant", string(paymentIntent.Merchant.Bytes)))

			return nil, err
		}
	}

	splitRule := []dto.SplitPaymentRule{}

	if paymentIntent.SplitPaymentRules.Bytes != nil {
		if err := json.Unmarshal(paymentIntent.SplitPaymentRules.Bytes, &splitRule); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal payment split rule field")
			p.logger.Error(ctx,
				"unable to unmarshal payment split rule field", zap.Error(err),
				zap.String("split rule", string(paymentIntent.SplitPaymentRules.Bytes)))

			return nil, err
		}
	}

	customer := dto.Customer{}
	if paymentIntent.Customer.Bytes != nil {
		if err := json.Unmarshal(paymentIntent.Customer.Bytes, &customer); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal customer fields")
			p.logger.Error(ctx,
				"unable to unmarshal customer fields", zap.Error(err),
				zap.String("customer", string(paymentIntent.Customer.Bytes)))

			return nil, err
		}
	}

	return &dto.PaymentIntent{
		ID:                       paymentIntent.ID,
		DiscountID:               paymentIntent.DiscountID.UUID,
		ThirdPartyPaymentID:      paymentIntent.ThirdPartyPaymentID.String,
		UserSubscriptionMethodID: paymentIntent.UserSubscriptionMethodID.UUID,
		PaymentType:              constant.PaymentType(paymentIntent.PaymentType),
		Amount:                   paymentIntent.Amount,
		Status:                   constant.Status(paymentIntent.Status),
		ReasonFailed:             paymentIntent.ReasonFailed.String,
		CurrencyID:               paymentIntent.CurrencyID,
		CallBackURL:              paymentIntent.CallbackUrl.String,
		ReturnURL:                paymentIntent.ReturnUrl.String,
		BranchID:                 paymentIntent.BranchID.UUID,
		Description:              paymentIntent.Description.String,
		PaymentMethodList:        paymentIntent.PaymentMethodList,
		Extra:                    extraMap,
		Customer:                 &customer,
		BillRefNO:                paymentIntent.BillRefNo.String,
		SplitBill:                constant.StatusBool(paymentIntent.SplitBill),
		CreatedAt:                paymentIntent.CreatedAt,
		UpdatedAt:                paymentIntent.UpdatedAt,
		MerchantID:               paymentIntent.MerchantID.UUID,
		Merchant:                 merchant,
		Currency:                 currency,
		ConfigVersion:            paymentIntent.ConfigVersion.Int32,
		ProviderCut:              paymentIntent.ProviderCut.Decimal,
		SplitPaymentRule:         splitRule,
		WalletID:                 paymentIntent.WalletID.UUID,
		PaymentLinkID:            paymentIntent.PaymentLinkID.UUID,
		Channel:                  constant.Channel(paymentIntent.Channel.PaymentChannel),
		PayerUserID:              paymentIntent.PayerUserID.String,
		ParticipantUserID:        paymentIntent.ParticipantUserID.String,
		BillShareID:              paymentIntent.BillShareID.UUID,
		ParticipantID:            paymentIntent.ParticipantID.UUID,
		// Transaction fields (consolidated from transactions table)
		ProviderTransID:  paymentIntent.ProviderTransID.String,
		PaymentMethodID:  paymentIntent.PaymentMethodID.UUID,
		TransTime:        paymentIntent.TransTime.String,
		AccTransactionID: paymentIntent.AccTransactionID.UUID,
	}, nil
}

func (p *paymentIntentPersistence) GetPaymentList(
	ctx context.Context,
	param pagewave.FilterParams) ([]dto.PaymentIntent, *response.MetaData, error) {
	payments, metadata, err := p.persistenceQueries.GetPaymentList(ctx, param)
	if err != nil {
		return nil, nil, err
	}

	res := []dto.PaymentIntent{}

	for _, payment := range payments {
		cus := dto.Customer{}
		if payment.Customer.Bytes != nil {
			if err := json.Unmarshal(payment.Customer.Bytes, &cus); err != nil {
				err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal customer fields")
				p.logger.Error(ctx,
					"unable to unmarshal customer fields", zap.Error(err),
					zap.String("extra", string(payment.Customer.Bytes)))

				return nil, nil, err
			}
		}

		currency := dto.Currency{}
		if payment.Currency.Bytes != nil {
			if err := json.Unmarshal(payment.Currency.Bytes, &currency); err != nil {
				err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal currency fields")
				p.logger.Error(ctx,
					"unable to unmarshal currency fields", zap.Error(err),
					zap.String("currency", string(payment.Currency.Bytes)))

				return nil, nil, err
			}
		}

		merchant := dto.Merchant{}
		if payment.Merchant.Bytes != nil {
			if err := json.Unmarshal(payment.Merchant.Bytes, &merchant); err != nil {
				err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal merchant fields")
				p.logger.Error(ctx,
					"unable to unmarshal merchant fields", zap.Error(err),
					zap.String("merchant", string(payment.Merchant.Bytes)))

				return nil, nil, err
			}
		}

		extraMap := make(map[string]any)
		if payment.Extra.Bytes != nil {
			if err := json.Unmarshal(payment.Extra.Bytes, &extraMap); err != nil {
				err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal extra fields")
				p.logger.Error(ctx,
					"unable to unmarshal extra fields", zap.Error(err),
					zap.String("extra", string(payment.Extra.Bytes)))

				return nil, nil, err
			}
		}

		wallet := dto.Wallet{}
		if payment.Extra.Bytes != nil {
			if err := json.Unmarshal(payment.Wallet.Bytes, &wallet); err != nil {
				err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal wallet fields")
				p.logger.Error(ctx,
					"unable to unmarshal wallet fields", zap.Error(err),
					zap.String("wallet", string(payment.Wallet.Bytes)))

				return nil, nil, err
			}
		}

		res = append(res, dto.PaymentIntent{
			ID:                       payment.ID,
			DiscountID:               payment.DiscountID.UUID,
			ThirdPartyPaymentID:      payment.ThirdPartyPaymentID.String,
			UserSubscriptionMethodID: payment.UserSubscriptionMethodID.UUID,
			PaymentType:              constant.PaymentType(payment.PaymentType),
			Amount:                   payment.Amount,
			Status:                   constant.Status(payment.Status.String),
			ReasonFailed:             payment.ReasonFailed.String,
			CurrencyID:               payment.CurrencyID,
			CallBackURL:              payment.CallbackURL.String,
			ReturnURL:                payment.ReturnURL.String,
			BranchID:                 payment.BranchID.UUID,
			MerchantID:               payment.MerchantID.UUID,
			Description:              payment.Description.String,
			Extra:                    extraMap,
			Customer:                 &cus,
			BillRefNO:                payment.BillRefNo.String,
			SplitBill:                constant.StatusBool(payment.SplitBill),
			CreatedAt:                payment.CreatedAt,
			UpdatedAt:                payment.UpdatedAt,
			Merchant:                 merchant,
			Currency:                 currency,
			ConfigVersion:            payment.ConfigVersion.Int32,
			ProviderCut:              payment.ProviderCut.Decimal,
			PaymentMethodList:        payment.PaymentMethodList,
			Wallet:                   wallet,
			WalletID:                 payment.WalletID.UUID,
			PaymentLinkID:            payment.PaymentLinkID.UUID,
			Channel:                  constant.Channel(payment.Channel.PaymentChannel),
			PayerUserID:              payment.PayerUserID.String,
			ParticipantUserID:        payment.ParticipantUserID.String,
			BillShareID:              payment.BillShareID.UUID,
			ParticipantID:            payment.ParticipantID.UUID,
		})
	}

	return res, metadata, nil
}
func (p *paymentIntentPersistence) CheckWebDiscountUsage(ctx context.Context,
	req dto.CheckWebDiscountUsageParams) (bool, error) {
	res, err := p.persistenceQueries.CheckWebDiscountUsage(ctx,
		db.CheckWebDiscountUsageParams{
			ID:         req.ID,
			DiscountID: req.DiscountID,
			CustomerID: req.CustomerID,
		})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err,
				"Discount may not be applicable due to expiration or reaching maximum usage")
			p.logger.Error(ctx,
				"Discount may not be applicable due to expiration or reaching maximum usage",
				zap.Error(err),
				zap.String("discount-id", req.DiscountID.String()))

			return false, nil
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to check discount usage")
		p.logger.Error(ctx,
			"unable to check discount usage",
			zap.String("discount-id", req.DiscountID.String()),
			zap.Error(err))

		return false, err
	}

	return res != 0, nil
}
func (p *paymentIntentPersistence) GetTransactionSummary(
	ctx context.Context,
	comparedBy constant.Frequency,
	paymentType constant.PaymentType,
	startTime, endTime time.Time,
	merchantID uuid.UUID) ([]dto.TransactionSummaryRow, error) {
	rows, err := p.persistenceQueries.GetTransactionSummaryWithPeriod(ctx,
		db.GetTransactionSummaryWithPeriodParams{
			ComparedBy:  string(comparedBy),
			MerchantID:  sql.UUIDOrNull(merchantID),
			StartTime:   startTime,
			EndTime:     endTime,
			PaymentType: sql.StringOrNull(string(paymentType)),
		})
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "unable to get transaction summary with given period")
		p.logger.Error(ctx,
			"unable to get transaction", zap.Error(err))

		return nil, err
	}

	result := make([]dto.TransactionSummaryRow, 0, len(rows))

	for _, row := range rows {
		result = append(result, dto.TransactionSummaryRow{
			Period:           row.Period,
			TransactionCount: row.TransactionCount,
			TotalAmount:      row.TotalAmount,
		})
	}

	return result, nil
}

func (p *paymentIntentPersistence) CreateSplitPaymentRule(
	ctx context.Context,
	params dto.CreateSplitPaymentRule,
	paymentID uuid.UUID,
) (*dto.SplitPaymentRule, error) {
	spr, err := p.persistenceQueries.CreateSplitPaymentRule(ctx, db.CreateSplitPaymentRuleParams{
		PaymentIntentID: paymentID,
		MerchantID:      params.MerchantID,
		SplitRatio:      params.SplitRatio,
		SplitType:       db.AmountType(params.SplitType),
	})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create split payment rule")
		p.logger.Error(ctx,
			"unable to create split payment rule", zap.Error(err))

		return nil, err
	}

	return &dto.SplitPaymentRule{
		ID: spr.ID,
		Merchant: dto.Merchant{
			ID: spr.MerchantID,
		},
		SplitRatio: spr.SplitRatio,
		SplitType:  constant.AmountType(spr.SplitType),
		CreatedAt:  spr.CreatedAt,
		Status:     constant.Status(spr.Status),
	}, nil
}

func (p *paymentIntentPersistence) PaymentTypeSummaryByMerchant(ctx context.Context,
	arg dto.PaymentTypeSummaryByMerchantParams) (*dto.PaymentTypeSummary, error) {
	dbSummary, err := p.persistenceQueries.PaymentTypeSummaryByMerchant(ctx, db.PaymentTypeSummaryByMerchantParams{
		MerchantID:      sql.UUIDOrNull(arg.MerchantID),
		CurrWindowStart: arg.StartDate,
		CurrWindowEnd:   arg.EndDate,
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err = errors.ErrNoRecordFound.Wrap(err, "summary not found")
			p.logger.Error(ctx, "summary not found", zap.Error(err))

			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to get summary")
		p.logger.Error(ctx, "unable to get summary", zap.Error(err))

		return nil, err
	}

	paymentMethods := []dto.PaymentMethodSummary{}
	if dbSummary.PaymentMethods.Bytes != nil {
		if err := json.Unmarshal(dbSummary.PaymentMethods.Bytes, &paymentMethods); err != nil {
			p.logger.Error(ctx,
				"failed to unmarshal payment methods",
				zap.String("payment methods", string(dbSummary.PaymentMethods.Bytes)),
				zap.Error(err),
			)

			return nil, errors.ErrInternalServerError.Wrap(err, "invalid payment methods data")
		}
	}

	return &dto.PaymentTypeSummary{
		SubscriptionTotal: dbSummary.SubscriptionTotal,
		OnetimeTotal:      dbSummary.OnetimeTotal,
		BillerTotal:       dbSummary.BillerTotal,
		SubscriptionPct:   dbSummary.SubscriptionPct,
		OnetimePct:        dbSummary.OnetimePct,
		BillerPct:         dbSummary.BillerPct,
		PaymentMethods:    paymentMethods,
	}, nil
}

func (p *paymentIntentPersistence) GetSplitDashboard(
	ctx context.Context,
	merchantID uuid.UUID,
	q dto.SplitDashboardQuery,
) (*dto.SplitDashboardResponse, error) {
	graphRows, err := p.persistenceQueries.GetSplitGraphData(ctx, db.GetSplitGraphDataParams{
		MerchantID: sql.UUIDOrNull(merchantID),
		StartDate:  q.CurrentStartDate,
		EndDate:    q.CurrentEndDate,
		GroupBy:    q.PeriodType,
	})
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "unable to get graph data")
		p.logger.Error(ctx,
			"unable to get split payment graph data", zap.Error(err))

		return nil, err
	}

	graph := make([]dto.SplitGraphEntry, 0, len(graphRows))
	for _, row := range graphRows {
		graph = append(graph, dto.SplitGraphEntry{
			Period:      row.Period,
			MainEarning: row.MainEarning,
		})
	}

	//  Comparison Summary
	summaryRow, err := p.persistenceQueries.GetSplitComparisonSummary(ctx,
		db.GetSplitComparisonSummaryParams{
			MerchantID:        merchantID,
			CurrentStartDate:  q.CurrentStartDate,
			CurrentEndDate:    q.CurrentEndDate,
			PreviousStartDate: q.PreviousStartDate,
			PreviousEndDate:   q.PreviousEndDate,
		})
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "unable to get summary comparison")
		p.logger.Error(ctx,
			"unable to get summary comparison", zap.Error(err))

		return nil, err
	}

	summary := dto.SplitComparisonSummary{
		CurrentEarning:  summaryRow.CurrentEarning,
		PreviousEarning: summaryRow.PreviousEarning,
		Diff:            summaryRow.Diff,
		PercentGrowth:   summaryRow.PercentGrowth,
	}

	// Sub-merchants
	subs, err := p.persistenceQueries.GetActiveSubMerchantsWithCount(ctx, merchantID)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "unable to get sub-merchants")
		p.logger.Error(ctx,
			"unable to get sub-merchants", zap.Error(err))

		return nil, err
	}

	subMerchants := make([]dto.ActiveSubMerchant, 0, len(subs))

	var count int64
	for _, sm := range subs {
		count = sm.ActiveSubMerchantsCount
		subMerchants = append(subMerchants, dto.ActiveSubMerchant{
			MerchantID:   sm.MerchantID,
			Name:         sm.Name,
			Email:        sm.Email,
			PhoneNumber:  sm.PhoneNumber,
			MerchantName: sm.MerchantName.String,
		})
	}

	return &dto.SplitDashboardResponse{
		GraphEntries:            graph,
		Summary:                 summary,
		ActiveSubMerchantsCount: count,
		ActiveSubMerchants:      subMerchants,
	}, nil
}

// ListUserMoneyRequests gets P2P transfers for a user with filtering
func (p *paymentIntentPersistence) ListUserMoneyRequests(
	ctx context.Context,
	userID string,
	query dto.ListMoneyRequestsQuery,
) ([]dto.MoneyRequest, error) {
	limit := 50
	if query.Limit > 0 {
		limit = query.Limit
	}

	params := db.ListUserMoneyRequestsParams{
		UserID:    sql.StringOrNull(userID),
		Limit:     limit,
		Offset:    query.Offset,
		UserType:  sql.StringOrNull(string(query.UserType)),
		Status:    utils.PaymentStatusOrNull(string(query.Status)),
		StartDate: sql.TimeOrNull(query.StartDate),
		EndDate:   sql.TimeOrNull(query.EndDate),
	}

	rows, err := p.persistenceQueries.ListUserMoneyRequests(ctx, params)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "unable to get user P2P transfers")
		p.logger.Error(ctx, "unable to get user P2P transfers", zap.Error(err))

		return nil, err
	}

	result := make([]dto.MoneyRequest, 0, len(rows))

	for _, row := range rows {
		p, err := p.convertPaymentIntentToMoneyRequest(ctx, row)
		if err != nil {
			return nil, err
		}

		result = append(result, *p)
	}

	return result, nil
}

func (p *paymentIntentPersistence) convertPaymentIntentToMoneyRequest(
	ctx context.Context,
	pi db.PaymentIntent,
) (*dto.MoneyRequest, error) {
	senderUser, err := p.persistenceQueries.GetUserByID(ctx, pi.ParticipantUserID.String)
	if err != nil {
		return nil, err
	}

	recipientUser, err := p.persistenceQueries.GetUserByID(ctx, pi.PayerUserID.String)
	if err != nil {
		return nil, err
	}

	return &dto.MoneyRequest{
		ID:          pi.ID,
		RequesterID: pi.ParticipantUserID.String,
		FromUserID:  pi.PayerUserID.String,
		Amount:      pi.Amount,
		Note:        pi.Description.String,
		Status:      constant.Status(pi.Status),
		CreatedAt:   pi.CreatedAt,
		UpdatedAt:   pi.UpdatedAt,
		Requester: &dto.UserInfo{
			ID:             senderUser.SsoID,
			FirstName:      senderUser.FirstName.String,
			MiddleName:     senderUser.MiddleName.String,
			LastName:       senderUser.LastName.String,
			Phone:          senderUser.Phone.String,
			Email:          senderUser.Email.String,
			ProfilePicture: senderUser.ProfilePicture.String,
		},
		FromUser: &dto.UserInfo{
			ID:             recipientUser.SsoID,
			FirstName:      recipientUser.FirstName.String,
			LastName:       recipientUser.LastName.String,
			MiddleName:     recipientUser.MiddleName.String,
			Phone:          recipientUser.Phone.String,
			Email:          recipientUser.Email.String,
			ProfilePicture: recipientUser.ProfilePicture.String,
		},
	}, nil
}

func (p *paymentIntentPersistence) CheckTransactionExists(ctx context.Context,
	providerTransID string, paymentMethodID uuid.UUID) (bool, error) {
	exists, err := p.persistenceQueries.CheckTransactionExists(ctx, db.CheckTransactionExistsParams{
		ProviderTransID: sql.StringOrNull(providerTransID),
		PaymentMethodID: sql.UUIDOrNull(paymentMethodID),
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			return false, nil
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to check provider transaction status")
		p.logger.Error(ctx,
			"unable to check provider transaction status", zap.Error(err))

		return false, err
	}

	return exists, nil
}

// ListPaymentIntentsWithDetails retrieves comprehensive payment intent data for a specific user
func (p *paymentIntentPersistence) ListPaymentIntentsWithDetails(
	ctx context.Context,
	userPhone string,
	param pagewave.FilterParams,
) ([]dto.PaymentIntentWithDetails, *response.MetaData, error) {
	// Call persistence layer with user phone
	rows, metadata, err := p.persistenceQueries.ListPaymentIntentsWithDetails(ctx, userPhone, param)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "unable to get payment intents with details")
		p.logger.Error(ctx, "unable to get payment intents with details", zap.Error(err))

		return nil, nil, err
	}

	// Convert persistence rows to DTOs
	result := make([]dto.PaymentIntentWithDetails, 0, len(rows))

	for _, row := range rows {
		paymentIntent, err := p.convertPaymentIntentWithDetailsRow(ctx, row)
		if err != nil {
			p.logger.Error(ctx, "failed to convert payment intent row", zap.Error(err))
			return nil, nil, err
		}

		result = append(result, *paymentIntent)
	}

	return result, metadata, nil
}

// convertPaymentIntentWithDetailsRow converts persistence row to DTO
func (p *paymentIntentPersistence) convertPaymentIntentWithDetailsRow(
	ctx context.Context,
	row persistencedb.PaymentIntentWithDetailsRow,
) (*dto.PaymentIntentWithDetails, error) {
	// Unmarshal extra fields
	extraMap := make(map[string]any)
	if row.Extra.Bytes != nil {
		if err := json.Unmarshal(row.Extra.Bytes, &extraMap); err != nil {
			p.logger.Error(ctx, "failed to unmarshal extra fields", zap.Error(err))
			return nil, errors.ErrInternalServerError.Wrap(err, "failed to unmarshal extra fields")
		}
	}

	var merchant *dto.Merchant
	if row.Merchant.Bytes != nil {
		merchant = &dto.Merchant{}
		if err := json.Unmarshal(row.Merchant.Bytes, merchant); err != nil {
			p.logger.Error(ctx, "failed to unmarshal merchant", zap.Error(err))
			return nil, errors.ErrInternalServerError.Wrap(err, "failed to unmarshal merchant")
		}
	}

	var paymentMethod *dto.PaymentMethod
	if row.PaymentMethod.Bytes != nil {
		paymentMethod = &dto.PaymentMethod{}
		if err := json.Unmarshal(row.PaymentMethod.Bytes, paymentMethod); err != nil {
			p.logger.Error(ctx, "failed to unmarshal payment method", zap.Error(err))
			return nil, errors.ErrInternalServerError.Wrap(err, "failed to unmarshal payment method")
		}
	}

	var subscription *dto.SubscriptionWithPlan
	if row.Subscription.Bytes != nil {
		subscription = &dto.SubscriptionWithPlan{}
		if err := json.Unmarshal(row.Subscription.Bytes, subscription); err != nil {
			p.logger.Error(ctx, "failed to unmarshal subscription", zap.Error(err))
			return nil, errors.ErrInternalServerError.Wrap(err, "failed to unmarshal subscription")
		}
	}

	var billShare *dto.BillShare
	if row.BillShare.Bytes != nil {
		billShare = &dto.BillShare{}
		if err := json.Unmarshal(row.BillShare.Bytes, billShare); err != nil {
			p.logger.Error(ctx, "failed to unmarshal bill share", zap.Error(err))
			return nil, errors.ErrInternalServerError.Wrap(err, "failed to unmarshal bill share")
		}
	}

	var paymentLink *dto.PaymentLink
	if row.PaymentLink.Bytes != nil {
		paymentLink = &dto.PaymentLink{}
		if err := json.Unmarshal(row.PaymentLink.Bytes, paymentLink); err != nil {
			p.logger.Error(ctx, "failed to unmarshal payment link", zap.Error(err))
			return nil, errors.ErrInternalServerError.Wrap(err, "failed to unmarshal payment link")
		}
	}

	var payerUser *dto.UserInfo
	if row.PayerUser.Bytes != nil {
		payerUser = &dto.UserInfo{}
		if err := json.Unmarshal(row.PayerUser.Bytes, payerUser); err != nil {
			p.logger.Error(ctx, "failed to unmarshal payer user", zap.Error(err))
			return nil, errors.ErrInternalServerError.Wrap(err, "failed to unmarshal payer user")
		}
	}

	var participantUser *dto.UserInfo
	if row.ParticipantUser.Bytes != nil {
		participantUser = &dto.UserInfo{}
		if err := json.Unmarshal(row.ParticipantUser.Bytes, participantUser); err != nil {
			p.logger.Error(ctx, "failed to unmarshal participant user", zap.Error(err))
			return nil, errors.ErrInternalServerError.Wrap(err, "failed to unmarshal participant user")
		}
	}

	var customer *dto.Customer
	if row.Customer.Bytes != nil {
		customer = &dto.Customer{}
		if err := json.Unmarshal(row.Customer.Bytes, customer); err != nil {
			p.logger.Error(ctx, "failed to unmarshal customer", zap.Error(err))
			return nil, errors.ErrInternalServerError.Wrap(err, "failed to unmarshal customer")
		}
	}

	return &dto.PaymentIntentWithDetails{
		PaymentIntent: dto.PaymentIntent{

			ID:                       row.ID,
			ThirdPartyPaymentID:      row.ThirdPartyPaymentID.String,
			UserSubscriptionMethodID: row.UserSubscriptionMethodID.UUID,
			PaymentType:              constant.PaymentType(row.PaymentType),
			Amount:                   row.Amount,
			Status:                   constant.Status(row.Status.String),
			ReasonFailed:             row.ReasonFailed.String,
			CurrencyID:               row.CurrencyID,
			CallBackURL:              row.CallbackURL.String,
			ReturnURL:                row.ReturnURL.String,
			BranchID:                 row.BranchID.UUID,
			Description:              row.Description.String,
			Extra:                    extraMap,
			SplitBill:                constant.StatusBool(row.SplitBill),
			BillRefNO:                row.BillRefNo.String,
			MerchantID:               row.MerchantID.UUID,
			CreatedAt:                row.CreatedAt,
			UpdatedAt:                row.UpdatedAt,
			ProviderCut:              row.ProviderCut.Decimal,
			ConfigVersion:            row.ConfigVersion.Int32,
			PaymentMethodList:        row.PaymentMethodList,
			WalletID:                 row.WalletID.UUID,
			Channel:                  constant.Channel(row.Channel.PaymentChannel),
			PaymentLinkID:            row.PaymentLinkID.UUID,
			PayerUserID:              row.PayerUserID.String,
			ParticipantUserID:        row.ParticipantUserID.String,
			BillShareID:              row.BillShareID.UUID,
			ParticipantID:            row.ParticipantID.UUID,
			ProviderTransID:          row.ProviderTransID.String,
			PaymentMethodID:          row.PaymentMethodID.UUID,
			TransTime:                row.TransTime.String,
			AccTransactionID:         row.AccTransactionID.UUID,
			// Set merchant, customer, currency, and wallet if available
			Merchant: func() dto.Merchant {
				if merchant != nil {
					return *merchant
				}
				return dto.Merchant{}
			}(),
			Customer: customer,
		},
		PaymentMethod:   paymentMethod,
		Subscription:    subscription,
		BillShare:       billShare,
		PaymentLink:     paymentLink,
		PayerUser:       payerUser,
		ParticipantUser: participantUser,
	}, nil
}

func (p *paymentIntentPersistence) GetExpiredPaymentIntents(ctx context.Context,
	timeoutDays int32) ([]dto.PaymentIntent, error) {
	paymentIntents, err := p.persistenceQueries.GetExpiredPaymentIntents(ctx, timeoutDays)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "unable to get expired payment intents")
		p.logger.Error(ctx, "unable to get expired payment intents",
			zap.Error(err),
			zap.Int32("timeout_minutes", timeoutDays))

		return nil, err
	}

	results := make([]dto.PaymentIntent, 0, len(paymentIntents)	)
	for _, paymentIntent := range paymentIntents {
		extraMap := make(map[string]any)
		if paymentIntent.Extra.Bytes != nil {
			if err := json.Unmarshal(paymentIntent.Extra.Bytes, &extraMap); err != nil {
				p.logger.Warn(ctx, "unable to unmarshal extra fields, skipping",
					zap.Error(err),
					zap.String("payment_intent_id", paymentIntent.ID.String()))
				extraMap = make(map[string]any)
			}
		}

		results = append(results, dto.PaymentIntent{
			ID:                       paymentIntent.ID,
			ThirdPartyPaymentID:      paymentIntent.ThirdPartyPaymentID.String,
			UserSubscriptionMethodID: paymentIntent.UserSubscriptionMethodID.UUID,
			PaymentType:              constant.PaymentType(paymentIntent.PaymentType),
			Amount:                   paymentIntent.Amount,
			Status:                   constant.Status(paymentIntent.Status),
			ReasonFailed:             paymentIntent.ReasonFailed.String,
			CurrencyID:               paymentIntent.CurrencyID,
			CallBackURL:              paymentIntent.CallbackUrl.String,
			ReturnURL:                paymentIntent.ReturnUrl.String,
			BranchID:                 paymentIntent.BranchID.UUID,
			Description:              paymentIntent.Description.String,
			Extra:                    extraMap,
			Customer:                 &dto.Customer{ID: paymentIntent.CustomerID.UUID},
			BillRefNO:                paymentIntent.BillRefNo.String,
			SplitBill:                constant.StatusBool(paymentIntent.SplitBill),
			CreatedAt:                paymentIntent.CreatedAt,
			UpdatedAt:                paymentIntent.UpdatedAt,
			MerchantID:               paymentIntent.MerchantID.UUID,
			ConfigVersion:            paymentIntent.ConfigVersion.Int32,
			ProviderCut:              paymentIntent.ProviderCut.Decimal,
			PaymentMethodList:        paymentIntent.PaymentMethodList,
			WalletID:                 paymentIntent.WalletID.UUID,
			Wallet:                   dto.Wallet{ID: paymentIntent.WalletID.UUID},
			PaymentLinkID:            paymentIntent.PaymentLinkID.UUID,
			Channel:                  constant.Channel(paymentIntent.Channel.PaymentChannel),
			PayerUserID:              paymentIntent.PayerUserID.String,
			ParticipantUserID:        paymentIntent.ParticipantUserID.String,
			BillShareID:              paymentIntent.BillShareID.UUID,
			ParticipantID:            paymentIntent.ParticipantID.UUID,
			ProviderTransID:          paymentIntent.ProviderTransID.String,
			PaymentMethodID:          paymentIntent.PaymentMethodID.UUID,
			TransTime:                paymentIntent.TransTime.String,
			AccTransactionID:         paymentIntent.AccTransactionID.UUID,
		})
	}

	return results, nil
}
