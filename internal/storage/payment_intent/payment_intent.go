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
		ThirdPartyPaymentID:      param.ThirdPartyPaymentID,
		UserSubscriptionMethodID: sql.UUIDOrNull(param.UserSubscriptionMethodID),
		PaymentType:              string(param.PaymentType),
		Amount:                   param.Amount,
		Status:                   db.PaymentStatus(param.Status),
		ReasonFailed:             sql.StringOrNull(param.ReasonFailed),
		CurrencyID:               param.CurrencyID,
		CallbackUrl:              param.CallBackURL,
		ReturnUrl:                param.ReturnURL,
		BranchID:                 sql.UUIDOrNull(param.BranchID),
		Description:              sql.StringOrNull(param.Description),
		Extra:                    utils.MapJSONOrNull(extra),
		CustomerID:               param.CustomerID,
		SplitBill:                db.StatusBool(param.SplitBill),
		BillRefNo:                sql.StringOrNull(param.BillRefNO),
		MerchantID:               param.MerchantID,
		ConfigVersion:            sql.PositiveInt32OrNull(param.ConfigVersion),
		ProviderCut:              sql.DecimalOrNull(param.ProviderCut),
		PaymentMethodList:        param.PaymentMethodList,
		WalletID:                 sql.UUIDOrNull(param.WalletID),
		PaymentLinkID:            sql.UUIDOrNull(param.PaymentLinkID),
		Channel: db.NullPaymentChannel{
			PaymentChannel: db.PaymentChannel(param.Channel),
			Valid:          param.Channel != ""},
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
		ThirdPartyPaymentID:      paymentIntent.ThirdPartyPaymentID,
		UserSubscriptionMethodID: paymentIntent.UserSubscriptionMethodID.UUID,
		PaymentType:              constant.PaymentType(paymentIntent.PaymentType),
		Amount:                   paymentIntent.Amount,
		Status:                   constant.Status(paymentIntent.Status),
		ReasonFailed:             paymentIntent.ReasonFailed.String,
		CurrencyID:               paymentIntent.CurrencyID,
		CallBackURL:              paymentIntent.CallbackUrl,
		ReturnURL:                paymentIntent.ReturnUrl,
		BranchID:                 paymentIntent.BranchID.UUID,
		Description:              paymentIntent.Description.String,
		Extra:                    extraMap,
		Customer:                 &dto.Customer{ID: paymentIntent.CustomerID},
		BillRefNO:                paymentIntent.BillRefNo.String,
		SplitBill:                constant.StatusBool(paymentIntent.SplitBill),
		CreatedAt:                paymentIntent.CreatedAt,
		UpdatedAt:                paymentIntent.UpdatedAt,
		MerchantID:               paymentIntent.MerchantID,
		ConfigVersion:            paymentIntent.ConfigVersion.Int32,
		ProviderCut:              paymentIntent.ProviderCut.Decimal,
		PaymentMethodList:        paymentIntent.PaymentMethodList,
		WalletID:                 paymentIntent.WalletID.UUID,
		Wallet:                   dto.Wallet{ID: paymentIntent.WalletID.UUID},
		PaymentLinkID:            paymentIntent.PaymentLinkID.UUID,
		Channel:                  constant.Channel(paymentIntent.Channel.PaymentChannel),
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

	paymentIntent, err := p.persistenceQueries.UpdatePaymentIntent(ctx, db.UpdatePaymentIntentParams{
		ID:         param.ID,
		DiscountID: sql.UUIDOrNull(param.DiscountID),
		Status: db.NullPaymentStatus{
			PaymentStatus: db.PaymentStatus(param.Status),
			Valid:         param.Status != constant.Status(""),
		},
		ReasonFailed:  sql.StringOrNull(param.ReasonFailed),
		Description:   sql.StringOrNull(param.Description),
		Extra:         utils.MapJSONOrNull(extra),
		ConfigVersion: sql.PositiveInt32OrNull(param.ConfigVersion),
		ProviderCut:   sql.DecimalOrNull(param.ProviderCut),
		Amount:        sql.DecimalOrNull(param.Amount),
	})
	if err != nil {
		err = errors.ErrUnableToUpdate.Wrap(err, "unable to update payment intent")
		p.logger.Error(ctx,
			"unable to update payment intent", zap.Error(err))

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
		ThirdPartyPaymentID:      paymentIntent.ThirdPartyPaymentID,
		UserSubscriptionMethodID: paymentIntent.UserSubscriptionMethodID.UUID,
		PaymentType:              constant.PaymentType(paymentIntent.PaymentType),
		Amount:                   paymentIntent.Amount,
		Status:                   constant.Status(paymentIntent.Status),
		ReasonFailed:             paymentIntent.ReasonFailed.String,
		CurrencyID:               paymentIntent.CurrencyID,
		CallBackURL:              paymentIntent.CallbackUrl,
		ReturnURL:                paymentIntent.ReturnUrl,
		BranchID:                 paymentIntent.BranchID.UUID,
		Description:              paymentIntent.Description.String,
		Extra:                    extraMap,
		Customer:                 &dto.Customer{ID: paymentIntent.CustomerID},
		BillRefNO:                paymentIntent.BillRefNo.String,
		SplitBill:                constant.StatusBool(paymentIntent.SplitBill),
		CreatedAt:                paymentIntent.CreatedAt,
		UpdatedAt:                paymentIntent.UpdatedAt,
		MerchantID:               paymentIntent.MerchantID,
		ConfigVersion:            paymentIntent.ConfigVersion.Int32,
		ProviderCut:              paymentIntent.ProviderCut.Decimal,
		PaymentMethodList:        paymentIntent.PaymentMethodList,
	}, nil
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
		ThirdPartyPaymentID:      paymentIntent.ThirdPartyPaymentID,
		UserSubscriptionMethodID: paymentIntent.UserSubscriptionMethodID.UUID,
		PaymentType:              constant.PaymentType(paymentIntent.PaymentType),
		Amount:                   paymentIntent.Amount,
		Status:                   constant.Status(paymentIntent.Status),
		ReasonFailed:             paymentIntent.ReasonFailed.String,
		CurrencyID:               paymentIntent.CurrencyID,
		CallBackURL:              paymentIntent.CallbackUrl,
		ReturnURL:                paymentIntent.ReturnUrl,
		BranchID:                 paymentIntent.BranchID.UUID,
		Description:              paymentIntent.Description.String,
		PaymentMethodList:        paymentIntent.PaymentMethodList,
		Extra:                    extraMap,
		Customer:                 &customer,
		BillRefNO:                paymentIntent.BillRefNo.String,
		SplitBill:                constant.StatusBool(paymentIntent.SplitBill),
		CreatedAt:                paymentIntent.CreatedAt,
		UpdatedAt:                paymentIntent.UpdatedAt,
		MerchantID:               paymentIntent.MerchantID,
		Merchant:                 merchant,
		Currency:                 currency,
		ConfigVersion:            paymentIntent.ConfigVersion.Int32,
		ProviderCut:              paymentIntent.ProviderCut.Decimal,
		SplitPaymentRule:         splitRule,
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
			MerchantID:               payment.MerchantID,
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
			WalletID:                 payment.WalletID,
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
			MerchantID:  merchantID,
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
		MerchantID:      arg.MerchantID,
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
		MerchantID: merchantID,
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
