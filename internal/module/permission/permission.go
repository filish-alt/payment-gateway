package permission

import (
	"context"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/module"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/opa.git"
	"go.uber.org/zap"
)

type permission struct {
	log logit.Logger
	opa opa.Client
}

func Init(log logit.Logger, opa opa.Client) module.Permission {
	return &permission{
		log: log,
		opa: opa,
	}
}

func (p *permission) GetAllPermissions(ctx context.Context, authParam opa.Request) (*[]opa.Permission, error) {
	err := authParam.Validate()
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid authorization inputs")
		p.log.Info(ctx, "invalid input", zap.Error(err))

		return nil, err
	}

	permission, err := p.opa.GetPermissions(ctx, authParam)
	if err != nil {
		err := errors.ErrAuthorizationClientError.Wrap(err, err.Error())
		p.log.Warn(ctx, "error getting the permissions list", zap.Error(err))

		return nil, err
	}

	return &permission, nil
}
