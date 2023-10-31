package user

import (
	"context"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/module"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/opa.git"
	"go.uber.org/zap"
)

type user struct {
	log logit.Logger
	opa opa.Client
}

func Init(logger logit.Logger, opa opa.Client) module.User {
	return &user{
		log: logger,
		opa: opa,
	}
}

func (u *user) AssignRole(ctx context.Context, authParam opa.Request, role opa.AssignRole) error {
	err := role.Validate()
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid role input")
		u.log.Info(ctx, "invalid input", zap.Error(err))

		return err
	}

	if err := authParam.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid authorization inputs")
		u.log.Info(ctx, "invalid input", zap.Error(err))

		return err
	}

	if err := u.opa.AssignRole(ctx, authParam, role); err != nil {
		err := errors.ErrAuthClient.Wrap(err, err.Error())
		u.log.Warn(ctx, "error assigning role", zap.Error(err))

		return err
	}

	return nil
}

func (u *user) RevokeUserRole(
	ctx context.Context,
	authParams opa.Request,
	role opa.RevokeUserRole) error {
	if err := role.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		u.log.Info(ctx, "invalid input", zap.Error(err))

		return err
	}

	if err := authParams.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid authorization inputs")
		u.log.Info(ctx, "invalid input", zap.Error(err))

		return err
	}

	if err := u.opa.RevokeRole(ctx, authParams, role); err != nil {
		err := errors.ErrAuthClient.Wrap(err, err.Error())
		u.log.Warn(ctx, "error revoking role", zap.Error(err))

		return err
	}

	return nil
}
