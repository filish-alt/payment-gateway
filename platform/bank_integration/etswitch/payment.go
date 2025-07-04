package etswitch

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto/BankIntegration/etswitch"
	"paymentgateway/internal/constant/state"
	"time"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (e *etSwitch) InitPayment(ctx context.Context, ep etswitch.PaymentRequest) (*etswitch.Response, error) {
	eres := &etswitch.Response{}

	res, err := e.httpClient.DoRequest(
		ctx, http.MethodPost,
		e.config.BaseURL+e.config.RegisterOrderPath,
		"",
		func(r *http.Request) {
			q := r.URL.Query()
			q.Add("userName", e.config.UserName)
			q.Add("password", e.config.Password)
			q.Add("orderNumber", ep.OrderNumber)
			q.Add("amount", ep.Amount.Mul(decimal.RequireFromString("100")).StringFixedBank(0))
			q.Add("currency", ep.Currency)
			q.Add("returnUrl", e.config.ReturnURL)
			q.Add("description", ep.Description)

			if ep.PaymentType == constant.PaymentTypeRecurring {
				q.Add("recurrenceType", e.config.RecurrenceType)
			}

			r.URL.RawQuery = q.Encode()
		},
		nil,
		eres,
	)
	if err != nil {
		err := errors.ErrEtSwitchClient.Wrap(err, "error initiating the payment request")
		e.log.Error(ctx, "error initiating the payment request", zap.Error(err))

		return nil, err
	}

	defer func() {
		err := res.Body.Close()
		if err != nil {
			e.log.Error(ctx, "Failed to close the response body", zap.Error(err))
		}
	}()

	if eres.ErrorCode != 0 {
		err := errors.ErrEtSwitchClient.New(eres.ErrorMessage)
		e.log.Error(ctx, "etswitch reject the request", zap.Error(err))

		return nil, err
	}

	return eres, nil
}

func (e *etSwitch) GetOrderStatus(
	ctx context.Context,
	ep etswitch.GetStatusRequest,
) (*etswitch.GetStatusResponse, error) {
	eres := &etswitch.GetStatusResponse{}

	res, err := e.httpClient.DoRequest(
		ctx, http.MethodGet,
		e.config.BaseURL+e.config.GetOrderStatusPath,
		"",
		func(r *http.Request) {
			q := r.URL.Query()
			q.Add("userName", e.config.UserName)
			q.Add("password", e.config.Password)
			q.Add("orderId", ep.MDOrderID)

			r.URL.RawQuery = q.Encode()
		},
		nil,
		eres,
	)
	if err != nil {
		err := errors.ErrEtSwitchClient.Wrap(err, "error initiating the payment request")
		e.log.Error(ctx, "error initiating the payment request", zap.Error(err))

		return nil, err
	}

	defer func() {
		err := res.Body.Close()
		if err != nil {
			e.log.Error(ctx, "Failed to close the response body", zap.Error(err))
		}
	}()

	return eres, nil
}

func (e *etSwitch) RequestPayment(ctx context.Context, recurrenceID string) (*etswitch.RecurResponse, error) {
	eres := &etswitch.RecurResponse{}

	res, err := e.httpClient.DoRequest(
		ctx, http.MethodGet,
		e.config.BaseURL+e.config.RecurringRequestPath,
		"",
		func(r *http.Request) {
			q := r.URL.Query()
			q.Add("userName", e.config.UserName)
			q.Add("password", e.config.Password)
			q.Add("recurrenceId", recurrenceID)

			r.URL.RawQuery = q.Encode()
		},
		nil,
		eres,
	)
	if err != nil {
		err := errors.ErrEtSwitchClient.Wrap(err, "error initiating the payment request")
		e.log.Error(ctx, "error initiating the payment request", zap.Error(err))

		return nil, err
	}

	defer func() {
		err := res.Body.Close()
		if err != nil {
			e.log.Error(ctx, "Failed to close the response body", zap.Error(err))
		}
	}()

	if eres.ErrorCode != 0 {
		err := errors.ErrEtSwitchClient.New(eres.ErrorMessage)
		e.log.Error(ctx, "etswitch reject the request", zap.Error(err))

		return nil, err
	}

	return eres, nil
}

func (e *etSwitch) GetMdOrder(ctx context.Context, orderID string) (*etswitch.Transaction, error) {
	eres := &etswitch.Report{}

	res, err := e.httpClient.DoRequest(
		ctx, http.MethodGet,
		e.config.BaseURL+e.config.GetRecurringReportPath,
		"",
		func(r *http.Request) {
			q := r.URL.Query()
			q.Add("userName", e.config.UserName)
			q.Add("password", e.config.Password)
			q.Add("recurrenceId", orderID)

			r.URL.RawQuery = q.Encode()
		},
		nil,
		eres,
	)
	if err != nil {
		err := errors.ErrEtSwitchClient.Wrap(err, "error initiating the payment request")
		e.log.Error(ctx, "error initiating the payment request", zap.Error(err))

		return nil, err
	}

	defer func() {
		err := res.Body.Close()
		if err != nil {
			e.log.Error(ctx, "Failed to close the response body", zap.Error(err))
		}
	}()

	if eres.ErrorCode != 0 {
		err := errors.ErrEtSwitchClient.New(eres.ErrorMessage)
		e.log.Error(ctx, "etswitch reject the request", zap.Error(err))

		return nil, err
	}

	return e.filter(eres.Report), nil
}
func (e *etSwitch) Cancel(ctx context.Context, orderID string, config *state.EtSwitchConfig) error {
	if config == nil {
		config = &e.config
	}

	eres := &etswitch.CancelResponse{}

	res, err := e.httpClient.DoRequest(
		ctx, http.MethodPost,
		config.BaseURL+config.UpdateRecurringPath,
		"",
		func(r *http.Request) {
			q := r.URL.Query()
			q.Add("userName", config.UserName)
			q.Add("password", config.Password)
			q.Add("recurrenceId", orderID)
			q.Add("recurrenceEndDate", "Now")
			q.Add("recurrenceType", config.RecurrenceType)

			r.URL.RawQuery = q.Encode()
		},
		nil,
		eres,
	)
	if err != nil {
		err := errors.ErrEtSwitchClient.Wrap(err, "error canceling the recurring payment")
		e.log.Error(ctx, "error canceling the recurring payment", zap.Error(err))

		return err
	}

	defer func() {
		err := res.Body.Close()
		if err != nil {
			e.log.Error(ctx, "Failed to close the response body", zap.Error(err))
		}
	}()

	if eres.ErrorCode != 0 {
		err := errors.ErrEtSwitchClient.New(eres.ErrorMessage)
		e.log.Error(ctx, "etswitch reject the request", zap.Error(err))

		return err
	}

	return nil
}

// filter takes a report from the etswitch API and returns the most recent transaction
func (e *etSwitch) filter(transactions []etswitch.Transaction) *etswitch.Transaction {
	highestDate := time.Time{}
	recentTransaction := etswitch.Transaction{}

	for _, transaction := range transactions {
		date, err := time.Parse("2006-01-02 15:04:05", transaction.Date)
		if err != nil {
			continue
		}

		if date.After(highestDate) {
			highestDate = date
			recentTransaction = transaction
		}
	}

	return &recentTransaction
}
