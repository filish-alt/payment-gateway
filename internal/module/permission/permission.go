package permission

import (
	"context"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/opa.git"
	"github.com/google/uuid"
	"github.com/joomcode/errorx"
	"go.uber.org/zap"
)

type permission struct {
	log         logit.Logger
	opa         opa.Client
	merchant    storage.Merchant
	authDomains state.AuthDomains
}

func Init(
	log logit.Logger,
	opa opa.Client,
	merchant storage.Merchant,
	authDomains state.AuthDomains,
) module.Permission {
	return &permission{
		log:         log,
		opa:         opa,
		merchant:    merchant,
		authDomains: authDomains,
	}
}

func (p *permission) GetAllPermissions(ctx context.Context, authParam opa.Request) ([]opa.Permission, error) {
	err := authParam.Validate()
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid authorization inputs")
		p.log.Error(ctx, "invalid input", zap.Error(err))

		return nil, err
	}

	permission, err := p.opa.GetPermissions(ctx, authParam)
	if err != nil {
		err := errors.ErrAuthClient.Wrap(err, err.Error())
		p.log.Error(ctx, "error getting the permissions list", zap.Error(err))

		return nil, err
	}

	return permission, nil
}
func (p *permission) ListDomainPermissions(ctx context.Context) ([]dto.UserPermissions, error) {
	userID, ok := ctx.Value("x-user-id").(string)
	if userID == "" || !ok {
		err := errors.ErrInvalidUserInput.New("unable to fetch user ID")
		p.log.Error(ctx, "unable to fetch user ID", zap.Error(err),
			zap.Any("user-id", userID))

		return nil, err
	}

	permissions, err := p.opa.GetUserPermissionWithInTheDomain(ctx, userID, p.authDomains.Merchant.ID)
	if err != nil {
		err := errors.ErrAuthClient.Wrap(err, err.Error())
		p.log.Error(ctx, "error during fetching user permission",
			zap.Error(err),
			zap.Any("user-id", userID))

		return nil, err
	}

	var userPermissions = make([]dto.UserPermissions, 0, len(permissions))

	for _, v := range permissions {
		merchantID, err := uuid.Parse(v.Tenant)
		if err != nil {
			err := errors.ErrInvalidUserInput.Wrap(err, err.Error())
			p.log.Warn(ctx, "invalid merchant ID", zap.Error(err),
				zap.Any("user-id", merchantID.String()))

			return nil, err
		}

		merchant, err := p.merchant.GetMerchantByID(ctx, merchantID)
		if err != nil {
			if errorx.IsOfType(err, errors.ErrNoRecordFound) {
				p.log.Warn(ctx, "merchant not found",
					zap.Any("merchant-id", merchantID.String()))
				continue
			}

			return nil, err
		}

		userPermissions = append(userPermissions, dto.UserPermissions{
			Merchant:    *merchant,
			Permissions: v.Permissions,
		})
	}

	return userPermissions, nil
}

func (p *permission) GetUserPermissionsWithinTenant(ctx context.Context) ([]opa.Permission, error) {
	userID, ok := ctx.Value("x-user-id").(string)
	if userID == "" || !ok {
		err := errors.ErrInvalidUserInput.New("unable to fetch user ID")
		p.log.Error(ctx, "unable to fetch user ID", zap.Error(err),
			zap.Any("user-id", userID))

		return nil, err
	}

	tenant, ok := ctx.Value("x-tenant").(string)
	if !ok {
		err := errors.ErrInvalidUserInput.New("unable to fetch tenant data")

		p.log.Error(ctx, "unable to fetch tenant data", zap.String("tenant data", tenant))

		return nil, err
	}

	permissions, err := p.opa.GetUserPermissionsWithinTenant(ctx, opa.UserTenant{
		UserID:   userID,
		TenantID: tenant,
	})

	if err != nil {
		err := errors.ErrAuthClient.Wrap(err, err.Error())
		p.log.Warn(ctx, "error during fetching user permission", zap.Error(err))

		return nil, err
	}

	return permissions, nil
}
