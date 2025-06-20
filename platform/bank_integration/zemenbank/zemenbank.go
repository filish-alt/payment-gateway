package zemenbank

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	zb "paymentgateway/internal/constant/model/dto/BankIntegration/zemen_bank"
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"go.uber.org/zap"
)

type zemenBank struct {
	config state.Zemen
	log    logit.Logger
	client platform.HTTPClient
}

func Init(client platform.HTTPClient, log logit.Logger, config state.Zemen) platform.ZemenBank {
	return &zemenBank{
		config: config,
		log:    log,
		client: client,
	}
}

func (z *zemenBank) ValidateCustomer(ctx context.Context,
	validateCustomer zb.ValidateCustomer) error {
	validateCustomer.User.Username = z.config.Username
	validateCustomer.User.Password = z.config.Password
	validateCustomer.User.ID = z.config.ID

	validateCustomer.Type.Type = constant.ZemenBankTypeAuthenticate

	p, err := json.Marshal(&validateCustomer)
	if err != nil {
		err := errors.ErrZemenBankError.Wrap(err,
			"error occurred on zemen bank customer validation payload marshalling")
		z.log.Error(ctx,
			"error occurred on zemen bank customer validation payload marshalling", zap.Error(err))

		return err
	}

	validateCustomerResponse := zb.ValidateCustomerResponse{}

	res, err := z.client.DoRequest(
		ctx, http.MethodPost,
		z.config.BaseURL+z.config.ValidateCustomerPath,
		"application/json",
		nil,
		bytes.NewBuffer(p),
		&validateCustomerResponse,
	)
	if err != nil {
		err := errors.ErrZemenBankError.Wrap(err,
			"error occurred on zemen bank customer validation request")
		z.log.Error(ctx,
			"error occurred on zemen bank customer validation request", zap.Error(err))

		return err
	}

	defer func() {
		err := res.Body.Close()
		if err != nil {
			z.log.Error(ctx, "Failed to close the response body", zap.Error(err))
		}
	}()

	if validateCustomerResponse.Authenticate != nil {
		err := errors.ErrZemenBankError.New(validateCustomerResponse.Authenticate.Error)
		z.log.Error(ctx,
			"zemen bank reject validate customer request",
			zap.String("Status", validateCustomerResponse.Authenticate.Status),
			zap.String("Error", validateCustomerResponse.Authenticate.Error))

		return err
	}

	return nil
}

func (z *zemenBank) MakeTransaction(ctx context.Context,
	zPReq zb.RequestPayment) (*zb.PaymentResponse, error) {
	zPReq.User.Username = z.config.Username
	zPReq.User.Password = z.config.Password
	zPReq.User.ID = z.config.ID
	zPReq.Type.Type = constant.ZemenBankTypePayment

	p, err := json.Marshal(&zPReq)
	if err != nil {
		err := errors.ErrZemenBankError.Wrap(err,
			"error occurred on zemen bank payment request payload marshalling")
		z.log.Error(ctx,
			"error occurred on zemen bank payment request payload marshalling", zap.Error(err))

		return nil, err
	}

	zPres := zb.PaymentResponse{}
	res, err := z.client.DoRequest(
		ctx, http.MethodPost,
		z.config.BaseURL+z.config.ValidateCustomerPath,
		"application/json",
		nil,
		bytes.NewBuffer(p),
		&zPres,
	)

	if err != nil {
		err := errors.ErrZemenBankError.Wrap(err,
			"error occurred while making web payment with zemen bank")
		z.log.Error(ctx,
			"error occurred while making web payment with zemen bank", zap.Error(err))

		return nil, err
	}

	defer func() {
		err := res.Body.Close()
		if err != nil {
			z.log.Error(ctx, "Failed to close the response body", zap.Error(err))
		}
	}()

	if zPres.PaymentInfo.Status != constant.ZemenBankSuccess {
		err := errors.ErrZemenBankError.New("zemen bank payment request rejected")

		z.log.Error(ctx, "zemen bank payment request rejected",
			zap.Any("response", zPres), zap.String("payload", string(p)))

		return nil, err
	}

	return &zPres, nil
}
