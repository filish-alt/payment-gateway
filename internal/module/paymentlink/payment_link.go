package paymentlink

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type paymentlink struct {
	log                logit.Logger
	paymentLinkStorage storage.PaymentLink
	productStorage     storage.Product
	paymentURL         string
}

func InitPaymentLink(log logit.Logger, paymentLinkStorage storage.PaymentLink,
	productStorage storage.Product,
	paymentURL string) module.PaymentLink {
	return &paymentlink{
		log:                log,
		paymentLinkStorage: paymentLinkStorage,
		paymentURL:         paymentURL,
		productStorage:     productStorage,
	}
}

func (p *paymentlink) CreatePaymentLink(ctx context.Context, id string,
	input dto.CreatePaymentLinkInput) (*dto.CreatePaymentLinkResponse, error) {
	mID, err := uuid.Parse(id)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid merchant id")
		p.log.Error(ctx, "invalid merchant id", zap.String("merchant-id", id))
		return nil, err
	}
	if err := input.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid payment link input")
		p.log.Error(ctx,
			"invalid Input", zap.Error(err))

		return nil, err
	}

	for _, item := range input.Items {
		if err := item.Validate(); err != nil {
			err := errors.ErrInvalidUserInput.Wrap(err, "invalid product item")
			p.log.Error(ctx,
				"Invalid Input", zap.Error(err))

			return nil, err
		}
	}
	var totalAmount decimal.Decimal
	var paymentType constant.PaymentType

	products := make([]dto.Product, 0, len(input.Items))
	for i, item := range input.Items {
		product, err := p.productStorage.GetProductByID(ctx, item.ProductID, mID)
		if err != nil {
			return nil, err
		}

		if i == 0 {
			paymentType = product.PaymentType
		} else {
			if product.PaymentType != paymentType {
				err := errors.ErrInvalidUserInput.New("all selected products must have the same payment type")
				p.log.Error(ctx, "products have different type",
					zap.Any("product-id", product.ID), zap.Error(err))

				return nil, err
			}
		}
		var lineTotal decimal.Decimal
		if product.PaymentType == constant.PaymentTypeRecurring {
			if len(product.Prices) == 0 {
				return nil, fmt.Errorf("no price found for recurring product %s", product.ID)
			}
			//	price := product.Prices[0]
			lineTotal = product.Prices[0].Amount

		} else {
			lineTotal = product.Amount
		}
		totalAmount = totalAmount.Add(lineTotal)
		products = append(products, *product)
	}
	input.TotalAmount = totalAmount

	paymentLink, err := p.paymentLinkStorage.CreatePaymentLink(ctx, mID, input)
	if err != nil {
		return nil, err
	}

	paymentUrl := fmt.Sprintf(p.paymentURL, paymentLink.ID.String())
	return &dto.CreatePaymentLinkResponse{
		ID:          paymentLink.ID,
		URL:         paymentUrl,
		MerchantID:  paymentLink.MerchantID,
		Title:       paymentLink.Title,
		ExpiresAt:   paymentLink.ExpiresAt,
		Products:    products,
		TotalAmount: totalAmount,
	}, nil
}

func (p *paymentlink) ValidatePaymentLink(ctx context.Context,
	link *dto.CreatePaymentLinkInput) error {
	now := time.Now().UTC()

	if !link.ExpiresAt.IsZero() && now.After(link.ExpiresAt) {
		err := errors.ErrForbidden.New("payment link is expired")
		p.log.Error(ctx, "payment link is expired",
			zap.Any("link-id", link.ID), zap.Error(err))

		return err

	}

	return nil
}
