package services

import "time"

func CalculateAge(dob time.Time) int {
	now := time.Now()
	if dob.After(now) {
		return 0
	}
	age := now.Year() - dob.Year()
	birthday := time.Date(
		now.Year(),
		dob.Month(),
		dob.Day(),
		0, 0, 0, 0,
		now.Location(),
	)
	if now.Before(birthday) {
		age--
	}
	return age
}
