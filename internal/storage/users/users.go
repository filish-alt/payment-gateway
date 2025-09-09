package users

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/errors/sqlcerr"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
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
	user, err := u.db.CreateUsers(ctx, SSOID)
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create user")
		u.logger.Error(ctx,
			"unable to create user", zap.Error(err), zap.String("user-sso-id", SSOID))

		return nil, err
	}

	return &dto.Users{
		ID:                   user.ID,
		SsoID:                user.SsoID,
		Status:               constant.Status(user.Status),
		CreatedAt:            user.CreatedAt,
		WalletID:             user.WalletID.String,
		PGReceivableWalletID: user.PgReceivableWalletID.String,
		UpdatedAt:            user.UpdatedAt,
	}, nil
}

func (u *Users) CheckIfUserExists(ctx context.Context, SSOID string) (bool, error) {
	_, err := u.db.GetUsersBySSOID(ctx, SSOID)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			u.logger.Error(ctx,
				"user not found",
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
func (u *Users) GetUsers(ctx context.Context, param pagewave.FilterParams, tenant string) ([]dto.UserDetail,
	*response.MetaData, error) {
	data, metadata, err := u.db.GetUsers(ctx, tenant, param)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "could not get list of users")
		u.logger.Error(ctx, "unable to get users list", zap.Error(err))

		return nil, nil, err
	}

	var users = make([]dto.UserDetail, 0, len(data))
	for _, user := range data {
		users = append(users, dto.UserDetail{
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

func (u *Users) UserExists(ctx context.Context, userID string) (bool, error) {
	_, err := u.db.GetUserByID(ctx, userID)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			return false, nil
		}

		err := errors.ErrUnableToGet.Wrap(err, "error while getting user")
		u.logger.Error(ctx, "error while getting a user by id",
			zap.Error(err),
			zap.String("user-id", userID))

		return false, err
	}

	return true, nil
}
func (u *Users) UpdateUsers(ctx context.Context, req dto.UpdateUser) (*dto.Users, error) {
	user, err := u.db.UpdateUser(ctx, db.UpdateUserParams{
		SsoID: req.SsoID,
		Status: db.NullStatus{
			Valid:  req.Status != constant.Status(""),
			Status: db.Status(req.Status),
		},
		WalletID:             sql.StringOrNull(req.WalletID),
		PGReceivableWalletID: sql.StringOrNull(req.PGReceivableWalletID),
	})
	if err != nil {
		err = errors.ErrUnableToUpdate.Wrap(err, "unable to update user")
		u.logger.Error(ctx,
			"unable to update user", zap.Error(err), zap.String("user-id", req.SsoID))

		return nil, err
	}

	return &dto.Users{
		ID:                   user.ID,
		SsoID:                user.SsoID,
		Status:               constant.Status(user.Status),
		WalletID:             user.WalletID.String,
		PGReceivableWalletID: user.PgReceivableWalletID.String,
		CreatedAt:            user.CreatedAt,
		UpdatedAt:            user.UpdatedAt,
	}, nil
}

func (u *Users) SetUserPin(ctx context.Context, ssoID string, pinHash string) error {
	err := u.db.SetUserPin(ctx, db.SetUserPinParams{
		SsoID:   ssoID,
		PinHash: sql.StringOrNull(pinHash),
	})
	if err != nil {
		err = errors.ErrUnableToUpdate.Wrap(err, "unable to set user pin")
		u.logger.Error(ctx, "unable to set user pin",
			zap.Error(err),
			zap.String("sso-id", ssoID))

		return err
	}

	return nil
}

func (u *Users) GetUserPinData(ctx context.Context, ssoID string) (*dto.PinData, error) {
	pinData, err := u.db.GetUserPin(ctx, ssoID)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "user not found")
			u.logger.Error(ctx, "user not found",
				zap.Error(err),
				zap.String("sso-id", ssoID))

			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to get user pin data")
		u.logger.Error(ctx, "unable to get user pin data",
			zap.Error(err),
			zap.String("sso-id", ssoID))

		return nil, err
	}

	return &dto.PinData{
		HasPin:    pinData.PinHash.Valid,
		PinSetAt:  pinData.PinSetAt.Time,
		HashedPin: pinData.PinHash.String,
	}, nil
}

func (u *Users) AddPinToHistory(ctx context.Context, ssoID, pinHash string, limit int32) error {
	err := u.db.AddPinToHistory(ctx, ssoID, pinHash, limit)
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to add pin to history")
		u.logger.Error(ctx, "unable to add pin to history",
			zap.Error(err),
			zap.String("sso-id", ssoID))

		return err
	}

	return nil
}

func (u *Users) GetPinHistory(ctx context.Context, ssoID string) ([]dto.PinHistoryRow, error) {
	historyRows, err := u.db.GetPinHistory(ctx, ssoID)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "unable to get pin history")
		u.logger.Error(ctx, "unable to get pin history",
			zap.Error(err),
			zap.String("sso-id", ssoID))

		return nil, err
	}

	pinHistory := []dto.PinHistoryRow{}
	for _, row := range historyRows {
		pinHistory = append(pinHistory, dto.PinHistoryRow{
			PinHash:   row.PinHash,
			CreatedAt: row.CreatedAt,
		})
	}

	return pinHistory, nil
}
func (u *Users) UpsertBiometricDevice(ctx context.Context, ssoID string,
	clientInfo dto.ClientInfo, param dto.EnrollBiometricRequest) (*dto.BiometricDevice, error) {
	biometricDevice, err := u.db.UpsertBiometricDevice(ctx, ssoID,
		db.UpsertBiometricDeviceParams{
			UserSsoID:           ssoID,
			DeviceID:            clientInfo.DeviceFingerprint,
			DeviceName:          param.DeviceName,
			PublicKey:           param.PublicKey,
			CredentialID:        param.CredentialID,
			SignCount:           int32(param.SignCount),
			Aaguid:              sql.StringOrNull(param.AAGUID),
			AttestationType:     param.AttestationType,
			UserPresent:         param.UserPresent,
			UserVerified:        param.UserVerified,
			BackupEligible:      param.BackupEligible,
			BackupState:         param.BackupState,
			CredentialCreatedAt: sql.TimeOrNull(param.CredentialCreatedAt),
		})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "failed to upsert biometric device")
		u.logger.Error(ctx, "unable to upsert biometric device",
			zap.String("user_sso_id", ssoID),
			zap.String("device_id", clientInfo.DeviceFingerprint),
			zap.String("device_name", param.DeviceName),
			zap.Error(err))

		return nil, err
	}

	return &dto.BiometricDevice{
		ID:                  biometricDevice.ID,
		UserSSOID:           biometricDevice.UserSsoID,
		DeviceID:            biometricDevice.DeviceID,
		DeviceName:          biometricDevice.DeviceName,
		PublicKey:           biometricDevice.PublicKey,
		Status:              constant.Status(biometricDevice.Status),
		BiometricSetAt:      biometricDevice.BiometricSetAt.Time,
		CredentialID:        biometricDevice.CredentialID,
		SignCount:           biometricDevice.SignCount,
		AAGUID:              biometricDevice.Aaguid.String,
		AttestationType:     biometricDevice.AttestationType,
		UserPresent:         biometricDevice.UserPresent,
		UserVerified:        biometricDevice.UserVerified,
		BackupEligible:      biometricDevice.BackupEligible,
		BackupState:         biometricDevice.BackupState,
		CredentialCreatedAt: biometricDevice.CredentialCreatedAt.Time,
		CreatedAt:           biometricDevice.CreatedAt,
		UpdatedAt:           biometricDevice.UpdatedAt,
	}, nil
}

func (u *Users) GetUserBiometricData(ctx context.Context, ssoID string) (*dto.BiometricDevice, error) {
	biometricDevice, err := u.db.GetUserBiometricData(ctx, ssoID)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "failed to get user biometric data")
		u.logger.Error(ctx, "unable to get user biometric data",
			zap.String("user_sso_id", ssoID),
			zap.Error(err))

		return nil, err
	}

	return &dto.BiometricDevice{
		ID:                  biometricDevice.ID,
		UserSSOID:           biometricDevice.UserSsoID,
		DeviceID:            biometricDevice.DeviceID,
		DeviceName:          biometricDevice.DeviceName,
		PublicKey:           biometricDevice.PublicKey,
		Status:              constant.Status(biometricDevice.Status),
		BiometricSetAt:      biometricDevice.BiometricSetAt.Time,
		CredentialID:        biometricDevice.CredentialID,
		SignCount:           biometricDevice.SignCount,
		AAGUID:              biometricDevice.Aaguid.String,
		AttestationType:     biometricDevice.AttestationType,
		UserPresent:         biometricDevice.UserPresent,
		UserVerified:        biometricDevice.UserVerified,
		BackupEligible:      biometricDevice.BackupEligible,
		BackupState:         biometricDevice.BackupState,
		CredentialCreatedAt: biometricDevice.CredentialCreatedAt.Time,
		CreatedAt:           biometricDevice.CreatedAt,
		UpdatedAt:           biometricDevice.UpdatedAt,
	}, nil
}

func (u *Users) UpdateBiometricDeviceSignCount(ctx context.Context, ssoID, deviceID string, signCount int32) error {
	err := u.db.UpdateBiometricDeviceSignCount(ctx, db.UpdateBiometricDeviceSignCountParams{
		UserSsoID: ssoID,
		DeviceID:  deviceID,
		SignCount: signCount,
	})
	if err != nil {
		err = errors.ErrUnableToUpdate.Wrap(err, "unable to update biometric device sign count")
		u.logger.Error(ctx, "unable to update biometric device sign count",
			zap.String("sso-id", ssoID),
			zap.String("device-id", deviceID),
			zap.Int32("sign-count", signCount),
			zap.Error(err))

		return err
	}

	return nil
}

func (u *Users) GetUserByID(ctx context.Context, ssoID string) (*dto.UserDetail, error) {
	userWithInfo, err := u.db.GetUserByID(ctx, ssoID)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			u.logger.Error(ctx,
				"user not found",
				zap.String("user-id", ssoID),
			)

			return nil, errors.ErrNoRecordFound.Wrap(err, "user not found")
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to get the user")
		u.logger.Error(ctx,
			"unable to get the user",
			zap.String("user-sso-id", ssoID),
			zap.Error(err))

		return nil, err
	}

	return &dto.UserDetail{
		ID:                   userWithInfo.ID,
		SsoID:                userWithInfo.SsoID,
		Status:               constant.Status(userWithInfo.Status),
		CreatedAt:            userWithInfo.CreatedAt,
		UpdatedAt:            userWithInfo.UpdatedAt.Time,
		WalletID:             userWithInfo.WalletID.String,
		PGReceivableWalletID: userWithInfo.PGReceivableWalletID.String,
		UserInfo: dto.UserInfo{
			ID:             userWithInfo.ID.String(),
			Sub:            userWithInfo.SsoID,
			FirstName:      userWithInfo.FirstName.String,
			MiddleName:     userWithInfo.MiddleName.String,
			LastName:       userWithInfo.LastName.String,
			Email:          userWithInfo.Email.String,
			Phone:          userWithInfo.Phone.String,
			Gender:         userWithInfo.Gender.String,
			ProfilePicture: userWithInfo.ProfilePicture.String,
			Status:         userWithInfo.Status,
		},
	}, nil
}
