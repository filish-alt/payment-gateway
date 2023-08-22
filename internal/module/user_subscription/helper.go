package usersubscription

import (
	"paymentgateway/internal/constant/model/dto"
	"time"
)

func CalculateDurationInHour(frequency dto.Frequency, frequencyinterval int64) time.Duration {
	switch frequency {
	case dto.FrequencyDaily:
		return 1 * time.Duration(frequencyinterval) * 24 * time.Hour
	case dto.FrequencyWeekly:
		return 7 * time.Duration(frequencyinterval) * 24 * time.Hour
	case dto.FrequencyMonthly:
		return 30 * time.Duration(frequencyinterval) * 24 * time.Hour
	case dto.FrequencyYearly:
		return 365 * time.Duration(frequencyinterval) * 24 * time.Hour
	default:
		return 0 * time.Duration(frequencyinterval) * time.Hour
	}

}
