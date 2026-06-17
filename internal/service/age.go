package service

import "time"

// CalculateAge returns the age in completed years as of "now",
// based on the given date of birth.
func CalculateAge(dob time.Time, now time.Time) int {
	age := now.Year() - dob.Year()

	// If birthday hasn't occurred yet this year, subtract 1.
	birthdayThisYear := time.Date(now.Year(), dob.Month(), dob.Day(), 0, 0, 0, 0, now.Location())
	if now.Before(birthdayThisYear) {
		age--
	}

	if age < 0 {
		age = 0
	}

	return age
}