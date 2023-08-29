package dto

import (
	"fmt"
	"paymentgateway/internal/constant/errors"
	"strconv"
	"strings"
	"time"
)

func ConvertTimeFormatToInterval(input string) (string, error) {
	// Split the input by spaces
	parts := strings.Split(input, " ")
	// Validate input format
	if len(parts)%2 != 0 {
		return "", errors.ErrInvalidUserInput.New("invalid input format")
	}
	// Initialize variables to hold the components
	var days, hours, minutes, seconds string

	// Iterate through the parts and extract the components
	for i := 0; i < len(parts); i += 2 {
		value := parts[i]
		unit := parts[i+1]

		switch unit {
		case "day", "days":
			days = value
		case "hour", "hours":
			hours = value
		case "minute", "minutes":
			minutes = value
		case "second", "seconds":
			seconds = value
		}
	}
	if days == "" {
		days = "0"
	}
	if hours == "" {
		hours = "0"
	}
	if minutes == "" {
		minutes = "0"
	}
	if seconds == "" {
		seconds = "0"
	}
	// Construct the formatted time string
	formattedTime := fmt.Sprintf("%s day %s:%s:%s", days, hours, minutes, seconds)
	return formattedTime, nil
}
func ParseMixedDuration(input string) (time.Duration, error) {
	// timein, err := convertTimeFormatToInterval(input)
	// if err != nil {
	// 	return 0, err
	// }
	parts := strings.Fields(input)
	var days, hours, minutes, seconds int

	for i := 0; i < len(parts); i++ {
		part := parts[i]
		if strings.Contains(part, "day") {
			value, err := strconv.Atoi(parts[i-1])
			if err != nil {
				return 0, err
			}
			days = value
		} else if strings.Contains(part, ":") {
			timeParts := strings.Split(part, ":")
			var timeValues []int
			for _, tp := range timeParts {
				value, err := strconv.Atoi(tp)
				if err != nil {
					return 0, err
				}
				timeValues = append(timeValues, value)
			}

			switch len(timeValues) {
			case 2: // Hours and Minutes
				hours = timeValues[0]
				minutes = timeValues[1]
			case 3: // Hours, Minutes, and Seconds
				hours = timeValues[0]
				minutes = timeValues[1]
				seconds = timeValues[2]
			}
		}
	}

	duration := time.Duration(days*24+hours)*time.Hour + time.Duration(minutes)*time.Minute +
		time.Duration(seconds)*time.Second
	return duration, nil

}
