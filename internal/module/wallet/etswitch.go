package wallet

// func (w *wallet) confirmPaymentWithEtSwitch(ctx context.Context,
// 	paymentIntent dto.PaymentIntent,
// 	_ dto.ConfirmPaymentIntent,
// 	discount decimal.Decimal,
// 	paymentMethod dto.PaymentMethod,
// ) (interface{}, error) {
// 	w.logger.Info(ctx, "Confirm payment with etswitch",
// 		zap.Any("Payment Data:", paymentIntent))

// 	hash, err := utils.GenerateHash("1234567890"+utils.GenerateTimestamp(paymentIntent.CreatedAt), 12)
// 	if err != nil {
// 		return nil, err
// 	}

// 	res, err := w.etSwitch.InitPayment(ctx, etswitch.PaymentRequest{
// 		OrderNumber: hash,
// 		Amount:      paymentIntent.Amount.Sub(discount),
// 		Currency:    "230",
// 		Description: paymentIntent.Description,
// 		PaymentType: constant.PaymentTypeOneTime,
// 	})
// 	if err != nil {
// 		if _, err := w.walletPersistence.UpdateTopupPaymentIntent(ctx,
// 			dto.UpdateTopupPaymentIntent{
// 				ID:           paymentIntent.ID,
// 				Status:       constant.StatusFailed,
// 				ReasonFailed: err.Error(),
// 			}); err != nil {
// 			return nil, err
// 		}

// 		return nil, err
// 	}

// 	sc := dto.WebPaymentConfirmation{
// 		PaymentID:              paymentIntent.ID,
// 		PaymentMethodName:      constant.EtSwitch,
// 		PaymentProviderAccount: w.accountingParams.EtSwitchCashInAccount,
// 		PaymentSucceeded:       constant.StatusBoolYes,
// 		TransTime:              time.Now().Format(time.RFC3339),
// 		UniqueRefNo:            res.OrderID,
// 	}

// 	promise.PushJob(ctx, w.logger, promise.RetryParams{
// 		InitialInterval:     time.Second * 2,
// 		RandomizationFactor: 0,
// 		Multiplier:          5,
// 		MaxInterval:         time.Second * 15,
// 		MaxElapsedTime:      time.Minute * 20,
// 	},
// 		promise.Job[*etswitch.GetStatusResponse]{
// 			Name: fmt.Sprintf("query order status:%v", sc.UniqueRefNo),
// 			Operation: func(ctx context.Context) (*etswitch.GetStatusResponse, error) {
// 				res, err := w.etSwitch.GetOrderStatus(ctx, etswitch.GetStatusRequest{
// 					MDOrderID: sc.UniqueRefNo,
// 				})
// 				if err != nil {
// 					return nil, err
// 				}
// 				if res.OrderStatus == 1 || res.OrderStatus == 0 {
// 					err := errors.ErrEtSwitchClient.New("order is not done")
// 					w.logger.Error(ctx, "order is not done")
// 					return nil, err
// 				} else if res.ErrorCode != "0" {
// 					sc.PaymentSucceeded = constant.StatusBoolNO
// 					sc.ReasonFailed = res.ErrorMessage
// 				}

// 				return res, nil
// 			},
// 			OnSuccess: func(ctx context.Context, _ *etswitch.GetStatusResponse) error {
// 				_, err := w.webPaymentConfirmation(ctx, sc)
// 				return err
// 			},
// 			OnFailure: func(ctx context.Context, err error) error {
// 				sc.ReasonFailed = err.Error()
// 				sc.PaymentSucceeded = constant.StatusBoolNO
// 				_, err = w.webPaymentConfirmation(ctx, sc)
// 				return err
// 			},
// 		})

// 	return res.FormURL, nil
// }
