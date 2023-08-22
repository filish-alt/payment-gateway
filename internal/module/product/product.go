package product

import (
	"context"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type product struct {
	log            logit.Logger
	productStorage storage.Product
}

func Init(log logit.Logger, productStorage storage.Product) module.Product {
	return &product{
		log:            log,
		productStorage: productStorage,
	}
}

func (p *product) CreateProduct(ctx context.Context, id string, param dto.CreateProduct) (*dto.Product, error) {

	if err := param.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		p.log.Error(ctx,
			"Invalid Input", zap.Error(err))
		return nil, err
	}

	mID, err := uuid.Parse(id)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid merchant id")
		p.log.Error(ctx, "invalid merchant id", zap.String("merchant-id", id))
		return nil, err
	}
	exist, err := p.productStorage.CheckIfProductExists(ctx, param.Name, mID, param.BranchID)
	if err != nil {
		return nil, err
	}

	if exist {
		err := errors.ErrNoRecordFound.New("product already exists")
		p.log.Info(ctx, "product already exists", zap.Any("product", param))
		return nil, err
	}

	return p.productStorage.CreateProduct(ctx, dto.Product{
		Name:        param.Name,
		BranchID:    param.BranchID,
		MerchantID:  mID,
		Description: param.Description,
	})
}
