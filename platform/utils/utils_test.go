// revive:disable-next-line var-naming
package utils

import (
	"fmt"
	"testing"
	"time"
)

func TestEATTime(t *testing.T) {
	expectedLocation := "Africa/Nairobi"
	expectedLayout := "2006-01-02 15:04:05"

	// Set the expected location
	expectedLoc, err := time.LoadLocation(expectedLocation)
	if err != nil {
		t.Errorf("Error loading location: %v", err)
	}

	// Get the current time in the expected location
	extime := time.Now().In(expectedLoc)
	extstring := extime.Format("2006-01-02 15:04:05")

	expectedTime, err := time.Parse(expectedLayout, extstring)
	if err != nil {
		t.Errorf("Error parsing time: %v", err)
	}
	// Call the EATTime function
	actualTime, err := EATTime()
	if err != nil {
		t.Errorf("Error calling EATTime: %v", err)
	}

	fmt.Println("expectedTime", actualTime)
	// Parse the actual time string using the expected layout
	parsedTime, err := time.Parse(expectedLayout, actualTime)
	if err != nil {
		t.Errorf("Error parsing time: %v", err)
	}

	fmt.Println("expectedTime", expectedTime)
	// Compare the parsed time with the expected time
	if parsedTime.Equal(expectedTime) != true {
		t.Errorf("Expected time: %v, but got: %v", expectedTime, parsedTime)
	}
}
