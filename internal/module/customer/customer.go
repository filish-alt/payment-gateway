package customer

import (
	"context"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"
	"paymentgateway/platform"
	"paymentgateway/platform/utils"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type customer struct {
	log             logit.Logger
	customerStorage storage.Customer
	merchantStorage storage.Merchant
	sso             platform.SSO
	acc             accounting_client.AccountingClient
}

func Init(log logit.Logger, customerStorage storage.Customer,
	merchantStorage storage.Merchant,
	sso platform.SSO,
	acc accounting_client.AccountingClient) module.Customer {
	return &customer{
		log:             log,
		customerStorage: customerStorage,
		merchantStorage: merchantStorage,
		sso:             sso,
		acc:             acc,
	}
}

func (c *customer) GetAllCustomers(ctx context.Context,
	param pagewave.PgnFltQueryParams) ([]dto.CustomerList, *response.MetaData, error) {
	filter, err := param.ToFilterParams([]pagewave.FieldType{
		{
			Name:   "full_name",
			Type:   pagewave.String,
			DBName: "c.full_name",
		},
		{
			Name:   "email",
			Type:   pagewave.String,
			DBName: "c.email",
		},
		{
			Name:   "phone_number",
			Type:   pagewave.String,
			DBName: "c.phone_number",
		},
		{
			Name: "status",
			Type: pagewave.Enum,
			Values: []string{
				string(constant.StatusActive),
				string(constant.StatusInactive),
				string(constant.StatusPending),
			},
			DBName: "c.status",
		},
		{
			Name:   "updated_at",
			Type:   pagewave.Date,
			DBName: "c.updated_at",
		},
		{
			Name:   "created_at",
			Type:   pagewave.Date,
			DBName: "c.created_at",
		},
		{
			Name: "merchant_status",
			Type: pagewave.Enum,
			Values: []string{string(constant.StatusActive),
				string(constant.StatusInactive),
				string(constant.StatusPending),
			},
			DBName: "m.status",
		},
		{
			Name:          "merchant_id",
			Type:          pagewave.String,
			DBName:        "m.id",
			DisableSearch: true,
		},
		{
			Name:   "merchant_updated_at",
			Type:   pagewave.Date,
			DBName: "m.updated_at",
		},
		{
			Name:   "merchant_created_at",
			Type:   pagewave.Date,
			DBName: "m.created_at",
		},
		{
			Name:   "merchant_email",
			Type:   pagewave.String,
			DBName: "m.email",
		},
		{
			Name:   "merchant_phone_number",
			Type:   pagewave.String,
			DBName: "m.phone_number",
		},
		{
			Name:   "merchant_name",
			Type:   pagewave.String,
			DBName: "m.merchant_name",
		},
		{
			Name:   "tin_number",
			Type:   pagewave.String,
			DBName: "m.tin_number",
		},
	}, pagewave.Defaults{
		Sort: []pagewave.Sort{
			{
				Field: "created_at",
				Sort:  pagewave.SortDesc,
			},
		},
		PerPage: 10,
	})
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid filter params provided")
		c.log.Error(ctx, "invalid filed provided for filter param", zap.Error(err))

		return nil, nil, err
	}

	return c.customerStorage.GetAllCustomers(ctx, filter)
}

func (c *customer) GetActiveSubscribersMetrics(
	ctx context.Context,
	merchantID string,
	req dto.GetActiveSubscribersMetricsRequest,
) (*dto.GetActiveSubscribersMetricsResponse, error) {
	if err := req.Validate(); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, err.Error())
		c.log.Error(ctx, "invalid active subscribers metrics request",
			zap.Error(err),
			zap.Int("interval", req.Interval),
			zap.Time("curr_window_start", req.Current.Start),
			zap.Time("curr_window_end", req.Current.End),
			zap.Time("prev_window_start", req.Previous.Start),
			zap.Time("prev_window_end", req.Previous.End),
		)

		return nil, err
	}

	ID, err := uuid.Parse(merchantID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid merchant id")

		c.log.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID))

		return nil, err
	}

	params := dto.GetActiveSubscribersMetricsParams{
		MerchantID:      ID,
		CurrWindowStart: req.Current.Start,
		CurrWindowEnd:   req.Current.End,
		PrevWindowStart: req.Previous.Start,
		PrevWindowEnd:   req.Previous.End,
	}

	row, err := c.customerStorage.GetActiveSubscribersMetrics(ctx, params)
	if err != nil {
		return nil, err
	}

	return &dto.GetActiveSubscribersMetricsResponse{
		CountCurrent:  row.CountCurrent,
		CountPrevious: row.CountPrevious,
		Diff:          int64(row.Diff),
		PctDiff:       row.PctDiff,
		Interval:      req.Interval,
		Current:       req.Current,
		Previous:      req.Previous,
	}, nil
}

func (c *customer) GetIncomingCustomerMetrics(
	ctx context.Context,
	merchantID string,
	req dto.GetIncomingCustomerMetricsRequest,
) (*dto.GetIncomingCustomerMetricsResponse, error) {
	if err := req.Validate(); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, err.Error())
		c.log.Error(ctx, "invalid incoming customer metrics request",
			zap.Error(err),
			zap.Int("interval", req.Interval),
			zap.Time("curr_window_start", req.Current.Start),
			zap.Time("curr_window_end", req.Current.End),
			zap.Time("prev_window_start", req.Previous.Start),
			zap.Time("prev_window_end", req.Previous.End),
		)

		return nil, err
	}

	ID, err := uuid.Parse(merchantID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid merchant id")

		c.log.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID))

		return nil, err
	}

	params := dto.GetIncomingCustomerMetricsParams{
		MerchantID:      ID,
		CurrWindowStart: req.Current.Start,
		CurrWindowEnd:   req.Current.End,
		PrevWindowStart: req.Previous.Start,
		PrevWindowEnd:   req.Previous.End,
	}

	row, err := c.customerStorage.GetIncomingCustomerMetrics(ctx, params)
	if err != nil {
		return nil, err
	}

	return &dto.GetIncomingCustomerMetricsResponse{
		CountCurrent:  row.CountCurrent,
		CountPrevious: row.CountPrevious,
		Diff:          int64(row.Diff),
		PctDiff:       row.PctDiff,
		Interval:      req.Interval,
		Current:       req.Current,
		Previous:      req.Previous,
	}, nil
}

func (c *customer) GetTopSpendingCustomers(ctx context.Context, mID string,
	param dto.TopSpendingCustomersQueryParams) ([]dto.GetTopSpendingCustomersRow, *response.MetaData, error) {
	merchantID, err := uuid.Parse(mID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid merchant id")

		c.log.Error(ctx, "invalid merchant id", zap.String("merchant-id", mID))

		return nil, nil, err
	}

	if err := param.Validate(); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, err.Error())
		c.log.Error(ctx, err.Error(),
			zap.Error(err),
			zap.String("payment_type", param.PaymentType),
			zap.Int("page", param.Page),
			zap.Int("per_page", param.PerPage),
			zap.Time("start_time", param.StartTime),
			zap.Time("end_time", param.EndTime),
		)

		return nil, nil, err
	}

	// Set default values
	if param.Page <= 0 {
		param.Page = 0
	}

	if param.PerPage <= 0 {
		param.PerPage = 10
	}

	return c.customerStorage.GetTopSpendingCustomers(ctx, merchantID, param)
}

func (c *customer) GetCustomerTransactions(ctx context.Context,
	ssoID string, param pagewave.PgnFltQueryParams) ([]dto.GetCustomerTransactionsRow, *response.MetaData, error) {
	filter, err := param.ToFilterParams([]pagewave.FieldType{
		{
			Name:   "payment_type",
			Type:   pagewave.String,
			DBName: "p.payment_type",
		},
		{
			Name:   "amount",
			Type:   pagewave.Number,
			DBName: "p.amount",
		},
		{
			Name: "status",
			Type: pagewave.Enum,
			Values: []string{
				string(constant.StatusProcessing),
				string(constant.StatusPending),
				string(constant.StatusSucceeded),
				string(constant.StatusFailed),
			},
			DBName: "p.status",
		},
		{
			Name:   "created_at",
			Type:   pagewave.Date,
			DBName: "p.created_at",
		},
		{
			Name:   "merchant_id",
			Type:   pagewave.String,
			DBName: "p.merchant_id",
		},
	}, pagewave.Defaults{
		Sort: []pagewave.Sort{
			{
				Field: "created_at",
				Sort:  pagewave.SortDesc,
			},
		},
		PerPage: 10,
	})
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid filter params provided")
		c.log.Error(ctx, "invalid filed provided for filter param", zap.Error(err))

		return nil, nil, err
	}

	id, err := uuid.Parse(ssoID)
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "invalid id")
		c.log.Error(ctx, "error while parese user id", zap.Error(err),
			zap.Any("user-id", id))

		return nil, nil, err
	}

	user, ok := utils.GetUserFromContext(ctx)
	if !ok {
		err := errors.ErrAuthError.New("user not authorized")
		c.log.Error(ctx, "user not authorized", zap.Error(err))

		return nil, nil, err
	}

	return c.customerStorage.GetCustomerTransactions(ctx, user.Phone, filter)
}

func (c *customer) ListAllTransactionsCustomer(ctx context.Context,
	param pagewave.PgnFltQueryParams, ssoID string) (*response.Response, error) {
	id, err := uuid.Parse(ssoID)
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "invalid id")
		c.log.Error(ctx, "error while parese user id", zap.Error(err),
			zap.Any("user-id", id))

		return nil, err
	}

	user, ok := utils.GetUserFromContext(ctx)
	if !ok {
		err := errors.ErrAuthError.New("user not authorized")
		c.log.Error(ctx, "user not authorized", zap.Error(err))

		return nil, err
	}

	if param.Filter != "" {
		param.Filter = pagewave.AddFilter(param.Filter, "detail", "@>", `"{\"customer_phone\":\"`+
			user.Phone+`\"}"`)
	} else {
		param.Filter = pagewave.CreateFilter("detail", "@>", `{\"customer_phone\":\"`+
			user.Phone+`\"}`)
	}

	param.Filter = pagewave.AddFilter(param.Filter, "detail", "@>", `"{\"payer_user_id\":\"`+
		user.SsoID+`\"}"`)
	param.Filter = pagewave.AddFilter(param.Filter, "detail", "@>", `"{\"participant_user_id\":\"`+
		user.SsoID+`\"}"`)

	resp, err := c.acc.GetTransactions(ctx, param)
	if err != nil {
		err = errors.ErrAccountingError.Wrap(err, "unable to get transactions")
		c.log.Error(context.Background(),
			"Error Transaction Module, unable to get accounting transactions", zap.Error(err))

		return nil, err
	}

	var transactions = []accounting_client.Transactions{}

	for _, v := range resp.Data {
		schemaVersion, ok := v.Transaction.Detail["detail_schema_version"].(string)
		if !ok {
			continue
		}

		if schemaVersion == "v2.0" {
			continue
		}

		merchantIDStr, ok := v.Transaction.Detail["merchant_id"].(string)
		if !ok {
			continue
		}

		if merchantIDStr == "" || merchantIDStr == uuid.Nil.String() {
			transactions = append(transactions, *v.Transaction)
			continue
		}

		merchantID, err := uuid.Parse(merchantIDStr)
		if err != nil {
			continue
		}

		merchant, err := c.merchantStorage.GetMerchantByID(ctx, merchantID)
		if err != nil {
			continue
		}

		v.Transaction.Detail["merchant_name"] = merchant.MerchantName
		v.Transaction.Detail["merchant_logo"] = merchant.Logo
		transactions = append(transactions, *v.Transaction)
	}

	return &response.Response{
		OK:       true,
		MetaData: (*response.MetaData)(resp.MetaData),
		Data:     transactions,
	}, nil
}
