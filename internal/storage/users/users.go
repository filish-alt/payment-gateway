package users

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/errors/sqlcerr"
	"paymentgateway/internal/constant/model/dto"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"go.uber.org/zap"
)

type Users struct {
	logger        logit.Logger
	persistencedb persistencedb.PersistenceDB
}

func InitUsers(logger logit.Logger,
	persistencedb persistencedb.PersistenceDB) storage.Users {
	return &Users{
		logger:        logger,
		persistencedb: persistencedb,
	}
}
func (u *Users) CreateUsers(ctx context.Context, SSOID string) (*dto.Users, error) {
	user, err := u.persistencedb.Queries.CreateUsers(ctx, SSOID)
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create user")
		u.logger.Error(ctx,
			"unable to create user", zap.Error(err), zap.String("user-sso-id", SSOID))
		return nil, err
	}

	return &dto.Users{
		ID:        user.ID,
		SsoID:     user.SsoID,
		Status:    constant.Status(user.Status),
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}, nil
}

func (u *Users) CheckIfUserExists(ctx context.Context, SSOID string) (bool, error) {
	_, err := u.persistencedb.Queries.GetUsersBySSOID(ctx, SSOID)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			u.logger.Info(ctx,
				"user is not found",
				zap.String("user-id", SSOID),
			)
			return false, nil
		}
		err = errors.ErrUnableToGet.Wrap(err, "unable to get the user")
		u.logger.Error(ctx,
			"unable to get the user",
			zap.String("user-sso-id", SSOID),
			zap.Error(err))
		return false, err
	}
	return true, nil
}
func (u *Users) GetUserByID(ctx context.Context, SSOID string) (*dto.Users, error) {
	user, err := u.persistencedb.Queries.GetUsersBySSOID(ctx, SSOID)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "user is not found")
			u.logger.Warn(ctx,
				"user is not found",
				zap.Error(err),
				zap.String("sso-id", SSOID),
			)
			return nil, err
		}
		err = errors.ErrUnableToGet.Wrap(err, "unable to get the user")
		u.logger.Error(ctx,
			"unable to get the user",
			zap.String("user-sso-id", SSOID),
			zap.Error(err))
		return nil, err
	}
	return &dto.Users{
		ID:        user.ID,
		SsoID:     user.SsoID,
		Status:    constant.Status(user.Status),
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}, nil
}
