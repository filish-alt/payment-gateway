package user

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"
	"paymentgateway/platform"
	"strings"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type user struct {
	log             logit.Logger
	opa             opa.Client
	userPersistence storage.Users
	sso             platform.SSO
	sms             platform.SMS
	inviteURL       string
}

func Init(logger logit.Logger, 
	opa opa.Client, 
	userPersistence storage.Users, 
	sso platform.SSO,
	sms platform.SMS,
	inviteURL string,
	) module.User {
	return &user{
		log:             logger,
		opa:             opa,
		userPersistence: userPersistence,
		sso:             sso,
		sms:             sms,
		inviteURL:       inviteURL,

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

func (u *user) GetUserByPhone(ctx context.Context, phone string) (*dto.UserInfo, error) {
	if err := validation.Validate(phone,
		validation.Required.Error("phone is required"),
		validation.By(dto.ValidatePhone)); err != nil {
		err := errors.ErrInvalidUserInput.New(err.Error())
		u.log.Info(ctx, "invalid phone number", zap.Error(err))

		return nil, err
	}

	userInfo, err := u.sso.GetUserByPhone(ctx, phone)
	if err != nil {
		return nil, err
	}

	userID, err := uuid.Parse(userInfo.ID)
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "invalid user id from sso")
		u.log.Error(ctx, "invalid id was found from sso response",
			zap.Error(err),
			zap.Any("user-id", userInfo.Sub))

		return nil, err
	}

	ok, err := u.userPersistence.UserExists(ctx, userID)
	if err != nil {
		return nil, err
	}

	if !ok {
		err := errors.ErrNoRecordFound.New("user not found")
		u.log.Info(ctx, "local user data not found for a valid sso user",
			zap.Error(err),
			zap.Any("user-id", userInfo.ID))

		return nil, err
	}

	return userInfo, nil
}

func (u *user) InviteUser(ctx context.Context, phone string) error {
	if err := validation.Validate(phone,
		validation.Required.Error("phone is required"),
		validation.By(dto.ValidatePhone)); err != nil {
		err := errors.ErrInvalidUserInput.New(err.Error())
		u.log.Info(ctx, "invalid phone number", zap.Error(err))

		return err
	}
	user, err := u.sso.GetUserByPhone(ctx, phone)
	
  if err != nil {
		if strings.Contains(err.Error(), "user not found") {
			u.log.Info(ctx, "User not found, sending invitation", zap.String("phone", phone))

			invitationLink := fmt.Sprintf(u.inviteURL)
			u.log.Info(ctx, "Generated invitation link", zap.String("link", invitationLink))

			msg := dto.Message{
				To:      phone,
				Body:    fmt.Sprintf("You're invited to our platform! Join using this link: %s", invitationLink),
				SmsType: "All",
			}
			err = u.sms.Send(ctx, msg, nil)
			if err != nil {
				return fmt.Errorf("failed to send invitation SMS: %w", err)
			}

			return nil
		}
		return fmt.Errorf("failed to get user by phone: %w", err)
	}
   
	
		err = errors.ErrBadRequest.New("user already exist")
		u.log.Info(ctx, "User Already Exist",
			zap.Error(err),
			zap.Any("user-id", user))

	
	return err
}
