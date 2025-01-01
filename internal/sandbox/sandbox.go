package sandbox

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/module"
)

type sandbox struct {
	module.Merchant
}

func Init(merchant module.Merchant) module.Merchant {
	return &sandbox{
		Merchant: merchant,
	}
}

func (s *sandbox) CreateMerchant(ctx context.Context,
	param dto.Merchant) (*dto.Merchant, error) {
	fmt.Println("print from sandbox")

	return nil, errors.ErrAuthClient.New("this is test for sandbox")
}
