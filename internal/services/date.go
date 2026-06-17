package services

import (
	"errors"
	"time"
)

var layouts = []string{
	"2006-01-02",
	"02-01-2006",
	"02/01/2006",
	"2006/01/02",
}

func ParseDOB(input string) (time.Time, error) {
	now := time.Now()
	for _, layout := range layouts {
		dob, err := time.Parse(layout, input)
		if err == nil {
			if dob.After(now) {
				return time.Time{}, errors.New("dob cannot be in future")
			}
			if dob.Year() < 1900 {
				return time.Time{}, errors.New("dob too old")
			}
			return dob, nil
		}
	}
	return time.Time{}, errors.New("invalid dob format (use YYYY-MM-DD or DD/MM/YYYY")
}
