package usersubscription

import (
	"paymentgateway/internal/constant"
	"time"
)

func CalculateDurationInHour(frequency constant.Frequency, frequencyinterval int64) time.Duration {
	switch frequency {
	case constant.FrequencyDaily:
		return 1 * time.Duration(frequencyinterval) * 24 * time.Hour
	case constant.FrequencyWeekly:
		return 7 * time.Duration(frequencyinterval) * 24 * time.Hour
	case constant.FrequencyMonthly:
		return 30 * time.Duration(frequencyinterval) * 24 * time.Hour
	case constant.FrequencyYearly:
		return 365 * time.Duration(frequencyinterval) * 24 * time.Hour
	default:
		return 0 * time.Duration(frequencyinterval) * time.Hour
	}

}
