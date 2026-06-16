package services

import "time"

func CalculateAge(dob time.Time) int {
	now := time.Now()
	years := now.Year() - dob.Year()
	anniversary := time.Date(
		now.Year(),
		dob.Month(),
		dob.Day(),
		0, 0, 0, 0,
		now.Location(),
	)
	if now.Before(anniversary) {
		years--
	}
	return years
}
