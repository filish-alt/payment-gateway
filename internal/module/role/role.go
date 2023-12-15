package role

import (
	"context"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/module"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/opa.git"
	"go.uber.org/zap"
)

type role struct {
	log logit.Logger
	opa opa.Client
}

func Init(log logit.Logger, opa opa.Client) module.Role {
	return &role{
		log: log,
		opa: opa,
	}
}

func (r *role) CreateRole(ctx context.Context, authParam opa.Request, param opa.CreateRole) (*opa.Role, error) {
	if err := param.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input for role")
		r.log.Error(ctx, "invalid input for role", zap.Error(err))

		return nil, err
	}

	if err := authParam.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid inputs for authorization")
		r.log.Error(ctx, "invalid input", zap.Error(err))

		return nil, err
	}

	role, err := r.opa.CreateRole(ctx, authParam, param)
	if err != nil {
		err := errors.ErrAuthClient.Wrap(err, err.Error())
		r.log.Error(ctx, "error creating the role", zap.Error(err))

		return nil, err
	}

	return role, nil
}

func (r *role) List(ctx context.Context, authParam opa.Request, filter string) (*opa.RoleList, error) {
	err := authParam.Validate()
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid inputs for authorization")
		r.log.Error(ctx, "invalid input", zap.Error(err))

		return nil, err
	}

	list, err := r.opa.GetRoles(ctx, authParam, filter)
	if err != nil {
		err := errors.ErrAuthClient.Wrap(err, err.Error())
		r.log.Error(ctx, "error getting the roles list", zap.Error(err))

		return nil, err
	}

	return list, nil
}

func (r *role) UpdateRole(ctx context.Context, authParam opa.Request, role opa.UpdateRole) error {
	if err := role.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		r.log.Error(ctx, "invalid input", zap.Error(err))

		return err
	}

	if err := authParam.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid authorization inputs")
		r.log.Error(ctx, "invalid input", zap.Error(err))

		return err
	}

	if err := r.opa.UpdateRole(ctx, authParam, role); err != nil {
		err := errors.ErrAuthClient.Wrap(err, err.Error())
		r.log.Error(ctx, "error updating role", zap.Error(err))

		return err
	}

	return nil
}

func (r *role) GetRole(ctx context.Context, authParam opa.Request, roleID string) (*opa.Role, error) {
	err := authParam.Validate()
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid inputs for authorization")
		r.log.Error(ctx, "invalid input", zap.Error(err))

		return nil, err
	}

	role, err := r.opa.GetRole(ctx, authParam, roleID)
	if err != nil {
		err := errors.ErrAuthClient.Wrap(err, err.Error())
		r.log.Error(ctx, "error getting the role detail", zap.Error(err))

		return nil, err
	}

	return role, nil
}

func (r *role) Delete(ctx context.Context, authParam opa.Request, roleID string) error {
	err := authParam.Validate()
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid inputs for authorization")
		r.log.Error(ctx, "invalid input", zap.Error(err))

		return err
	}

	err = r.opa.DeleteRole(ctx, authParam, roleID)
	if err != nil {
		err := errors.ErrAuthClient.Wrap(err, err.Error())
		r.log.Error(ctx, "error deleting the role", zap.Error(err))

		return err
	}

	return nil
}
