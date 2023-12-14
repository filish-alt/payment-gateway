package user

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"go.uber.org/zap"
)

type user struct {
	log             logit.Logger
	opa             opa.Client
	userPersistence storage.Users
}

func Init(logger logit.Logger, opa opa.Client, userPersistence storage.Users) module.User {
	return &user{
		log:             logger,
		opa:             opa,
		userPersistence: userPersistence,
	}
}

func (u *user) AssignRole(ctx context.Context, authParam opa.Request, role opa.AssignRole) error {
	err := role.Validate()
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid role input")
		u.log.Error(ctx, "invalid input", zap.Error(err))

		return err
	}

	if err := authParam.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid authorization inputs")
		u.log.Error(ctx, "invalid input", zap.Error(err))

		return err
	}

	if err := u.opa.AssignRole(ctx, authParam, role); err != nil {
		err := errors.ErrAuthClient.Wrap(err, err.Error())
		u.log.Error(ctx, "error assigning role", zap.Error(err))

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
		u.log.Error(ctx, "invalid input", zap.Error(err))

		return err
	}

	if err := authParams.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid authorization inputs")
		u.log.Error(ctx, "invalid input", zap.Error(err))

		return err
	}

	if err := u.opa.RevokeRole(ctx, authParams, role); err != nil {
		err := errors.ErrAuthClient.Wrap(err, err.Error())
		u.log.Error(ctx, "error revoking role", zap.Error(err))

		return err
	}

	return nil
}

func (u *user) GetUsers(
	ctx context.Context,
	param pagewave.PgnFltQueryParams,
) ([]dto.Users, *response.MetaData, error) {

	filter, err := param.ToFilterParams([]pagewave.FieldType{
		{
			Name:   "first_name",
			DBName: "ssou.first_name",
			Type:   pagewave.String,
		},
		{
			Name:   "middle_name",
			DBName: "ssou.middle_name",
			Type:   pagewave.String,
		},
		{
			Name:   "last_name",
			DBName: "ssou.last_name",
			Type:   pagewave.String,
		},
		{
			Name:   "phone",
			DBName: "ssou.phone",
			Type:   pagewave.String,
		},
		{
			Name:   "email",
			DBName: "ssou.email",
			Type:   pagewave.String,
		},
		{
			Name:   "gender",
			DBName: "ssou.gender",
			Type:   pagewave.String,
		},
		{
			Name:   "profile_picture",
			DBName: "ssou.profile_picture",
			Type:   pagewave.String,
		},
		{
			Name:   "status",
			DBName: "us.status",
			Type:   pagewave.String,
		},
		{
			Name:   "created_at",
			DBName: "us.created_at",
			Type:   pagewave.Date,
		},
		{
			Name:   "updated_at",
			DBName: "us.updated_at",
			Type:   pagewave.Date,
		},
		{
			Name:   "role_name",
			Type:   pagewave.String,
			DBName: "rl.name",
		},
		{
			Name: "role_status",
			Type: pagewave.Enum,
			Values: []string{
				string(constant.StatusActive),
				string(constant.StatusInactive),
			},
			DBName: "tur.status",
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
		u.log.Error(ctx, "invalid fields provided for filter param", zap.Error(err))
		return nil, nil, errors.ErrInvalidUserInput.Wrap(err, "invalid filter params provided")
	}

	tenant, ok := ctx.Value("x-tenant").(string)
	if !ok {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid merchant id")
		u.log.Error(ctx, "invalid merchant id", zap.Any("merchant-id", ctx.Value("x-tenant")), zap.Error(err))
		return nil, nil, err
	}
	return u.userPersistence.GetUsers(ctx, filter, tenant)
}
