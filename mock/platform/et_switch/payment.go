package etswitch

import (
	"context"
	"paymentgateway/internal/constant/model/dto/BankIntegration/etswitch"
	"paymentgateway/internal/constant/state"
	"time"

	"github.com/shopspring/decimal"
)

func (e *etSwitch) InitPayment(_ context.Context, _ etswitch.PaymentRequest) (*etswitch.Response, error) {
	return &etswitch.Response{
		ErrorCode:    0,
		OrderID:      "",
		FormURL:      "",
		ErrorMessage: "",
	}, nil
}

func (e *etSwitch) GetOrderStatus(
	_ context.Context,
	_ etswitch.GetStatusRequest,
) (*etswitch.GetStatusResponse, error) {
	return &etswitch.GetStatusResponse{
		Expiration:              "",
		CardholderName:          "",
		DepositAmount:           decimal.Decimal{},
		Currency:                "",
		AuthorizationResponseID: "",
		ErrorCode:               "",
		ErrorMessage:            "",
		OrderStatus:             0,
		OrderNumber:             "",
		Pan:                     "",
		Amount:                  decimal.Decimal{},
		IP:                      "",
		Description:             "",
	}, nil
}

func (e *etSwitch) RequestPayment(_ context.Context, _ string) (*etswitch.RecurResponse, error) {
	return &etswitch.RecurResponse{
		ErrorCode:    0,
		Error:        "Successful recurring payment",
		ErrorMessage: "Successful recurring payment",
	}, nil
}

func (e *etSwitch) Cancel(_ context.Context, _ string, _ *state.EtSwitchConfig) error {
	return nil
}

func (e *etSwitch) GetMdOrder(_ context.Context, orderID string) (*etswitch.Transaction, error) {
	return &etswitch.Transaction{
		RecurrenceID:  0,
		TransactionID: 0,
		MdOrder:       orderID,
		Status:        "DEPOSITED",
		Date:          time.Now().String(),
	}, nil
}
