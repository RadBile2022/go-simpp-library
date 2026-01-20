package dateutils

import "time"

func DaysBetween(startDate, endDate time.Time) int {
	// Normalize dates to midnight to ensure proper comparison
	start := time.Date(startDate.Year(), startDate.Month(), startDate.Day(), 0, 0, 0, 0, time.UTC)
	end := time.Date(endDate.Year(), endDate.Month(), endDate.Day(), 0, 0, 0, 0, time.UTC)

	// Handle invalid date range
	if end.Before(start) {
		return -1
	}

	// Calculate the difference in days
	days := int(end.Sub(start).Hours() / 24)

	return days
}
