package services

import (
	"testing"
	"time"
)

func TestCalculateAge(t *testing.T) {
	dob := time.Date(
		2000, 11, 11,
		0, 0, 0, 0,
		time.UTC,
	)
	age := CalculateAge(dob)
	if age < 0 {
		t.Error("age should not be negative")
	}
	if age > 200 {
		t.Error("invalid age")
	}
}
