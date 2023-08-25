package usersubscription

import (
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"time"
)

func CalculateDurationInHour(frequency dto.Frequency, frequencyinterval int64) (time.Duration, error) {
	switch frequency {
	case dto.FrequencyDaily:
		return 1 * time.Duration(frequencyinterval) * 24 * time.Hour, nil
	case dto.FrequencyWeekly:
		return 7 * time.Duration(frequencyinterval) * 24 * time.Hour, nil
	case dto.FrequencyMonthly:
		return 30 * time.Duration(frequencyinterval) * 24 * time.Hour, nil
	case dto.FrequencyYearly:
		return 365 * time.Duration(frequencyinterval) * 24 * time.Hour, nil
	}

	err := errors.ErrBadRequest.New("invalid payment duration provided")
	return 0, err

}
