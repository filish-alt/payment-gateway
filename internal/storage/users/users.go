package users

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/errors/sqlcerr"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type Users struct {
	logger logit.Logger
	db     persistencedb.PersistenceDB
}

func InitUsers(logger logit.Logger,
	db persistencedb.PersistenceDB) storage.Users {
	return &Users{
		logger: logger,
		db:     db,
	}
}
func (u *Users) CreateUsers(ctx context.Context, SSOID string) (*dto.Users, error) {
	user, err := u.db.Queries.CreateUsers(ctx, SSOID)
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
	_, err := u.db.Queries.GetUsersBySSOID(ctx, SSOID)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			u.logger.Error(ctx,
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
	user, err := u.db.Queries.GetUsersBySSOID(ctx, SSOID)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "user is not found")
			u.logger.Error(ctx,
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
func (u *Users) GetUsers(ctx context.Context, param pagewave.FilterParams, tenant string) ([]dto.Users,
	*response.MetaData, error) {
	data, metadata, err := u.db.GetUsers(ctx, tenant, param)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "could not get list of users")
		u.logger.Error(ctx, "unable to get users list", zap.Error(err))
		return nil, nil, err
	}
	var users = make([]dto.Users, 0, len(data))
	for _, user := range data {
		users = append(users, dto.Users{
			ID:    user.ID,
			SsoID: user.SsoID.String(),
			UserInfo: dto.UserInfo{
				FirstName:      user.FirstName.String,
				MiddleName:     user.MiddleName.String,
				LastName:       user.LastName.String,
				Phone:          user.Phone.String,
				Email:          user.Email.String,
				Gender:         user.Gender.String,
				ProfilePicture: user.ProfilePicture.String,
			},
			Roles:     user.Roles,
			Status:    constant.Status(user.Status),
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt.Time,
		})
	}
	return users, metadata, nil
}

func (u *Users) UserExists(ctx context.Context, userID uuid.UUID) (bool, error) {
	_, err := u.db.GetUserByID(ctx, userID)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			return false, nil
		}

		err := errors.ErrUnableToGet.Wrap(err, "error while getting user")
		u.logger.Error(ctx, "error while getting a user by id",
			zap.Error(err),
			zap.String("user-id", userID.String()))
		return false, err
	}

	return true, nil
}
