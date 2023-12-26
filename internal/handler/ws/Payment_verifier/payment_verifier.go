package paymentverifier

import (
	"context"
	"encoding/json"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/handler/ws"
	"paymentgateway/internal/module"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/nexus.git"
	"github.com/google/uuid"
)

type paymentVerifier struct {
	logger           logit.Logger
	WebPayment       module.PaymentIntent
	RecurringPayment module.UserSubscription
	contextTimeout   time.Duration
}

func InitStreetPickUpWs(
	logger logit.Logger, webPayment module.PaymentIntent,
	recurring module.UserSubscription,
	contextTimeout time.Duration) ws.PaymentVerification {
	return &paymentVerifier{
		logger:           logger,
		WebPayment:       webPayment,
		RecurringPayment: recurring,
		contextTimeout:   contextTimeout,
	}
}
func (p *paymentVerifier) GetSubscription(ctx context.Context, msg nexus.Message, c *nexus.Client) {
	var paymentID dto.PaymentVerification
	err := json.Unmarshal(msg.Data, &paymentID)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		response.SendWsErrorResponse(c, err, uuid.Nil)
		return
	}
	res := dto.PaymentVerificationRespnse{}
	switch paymentID.PaymentType {
	case constant.PaymentTypeOneTime:
		paymentDetail, err := p.WebPayment.GetPaymentIntentDetailByID(ctx, paymentID.ID, uuid.Nil.String())
		if err != nil {
			response.SendWsErrorResponse(c, err, uuid.Nil)
			return
		}
		res = dto.PaymentVerificationRespnse{
			PaymentVerification: paymentID,
			Status:              paymentDetail.Status,
		}
	case constant.PaymentTypeRecurring:
		paymentDetail, err := p.RecurringPayment.GetUserSubscription(ctx, paymentID.ID)
		if err != nil {
			response.SendWsErrorResponse(c, err, uuid.Nil)
			return
		}
		res = dto.PaymentVerificationRespnse{
			PaymentVerification: paymentID,
			Status:              paymentDetail.Status,
		}
	}
	data, err := json.Marshal(res)
	if err != nil {
		response.SendWsErrorResponse(c, err, uuid.Nil)
		return
	}
	response.SendWsSuccessResponse(c, nexus.Message{
		ID:   uuid.Nil,
		Type: "checkout:payment_verifier",
		Data: data,
	}, nil, false, uuid.Nil)
}
