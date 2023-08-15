package mpesa

import (
	"context"
	"paymentgateway/internal/constant/model/dto"
	"strconv"
)

func (m *mpesa) Validate(ctx context.Context, param dto.ValidationTransaction) error {

	// TODO: to be implemented
	if m.driver.DriverPhone != param.BillRefNumber {
		return &dto.ValidationCallback{
			ResultCode: "C2B00012",
			ResultDesc: "Invalid Account Number",
		}
	}

	num1, err := strconv.ParseFloat(param.TransAmount, 64)
	if err != nil {
		return &dto.ValidationCallback{
			ResultCode: "C2B00016",
			ResultDesc: "Other Error",
		}
	}

	if m.driver.Amount != num1 {
		return &dto.ValidationCallback{
			ResultCode: "C2B00013",
			ResultDesc: "Invalid Amount",
		}
	}

	if m.driver.ShortCode != param.BusinessShortCode {
		return &dto.ValidationCallback{
			ResultCode: "C2B00015",
			ResultDesc: "Invalid Shortcode",
		}
	}
	m.log.Info(ctx, "no error")
	return nil
}
