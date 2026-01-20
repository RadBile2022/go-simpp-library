package utils

import (
	"fmt"
	"time"
)

const Plus7Hours = 7 * time.Hour

func DateFormat(t time.Time, f string) string {
	return t.Format(f)
}

func WIBDateFormat(t time.Time, f string) string {
	return DateFormat(t.Add(Plus7Hours), f)
}

var indonesianMonthNames = [...]string{
	"Januari",
	"Februari",
	"Maret",
	"April",
	"Mei",
	"Juni",
	"Juli",
	"Agustus",
	"September",
	"Oktober",
	"November",
	"Desember",
}

func FormatDateWithMonthName(t time.Time) string {
	if t.IsZero() {
		return "-"
	}

	monthIdx := int(t.Month()) - 1
	if monthIdx < 0 || monthIdx >= len(indonesianMonthNames) {
		return t.Format("02/01/2006")
	}

	return fmt.Sprintf("%02d %s %d", t.Day(), indonesianMonthNames[monthIdx], t.Year())
}

func FormatWIBDateWithMonthName(t time.Time) string {
	if t.IsZero() {
		return "-"
	}

	return FormatDateWithMonthName(t.Add(Plus7Hours))
}
