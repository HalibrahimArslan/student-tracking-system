package api

import (
	"fmt"
	"regexp"
	"time"
)

var isoDate = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

var istanbul = func() *time.Location {
	loc, err := time.LoadLocation("Europe/Istanbul")
	if err != nil {
		return time.FixedZone("TRT", 3*3600) // Turkey has no DST since 2016
	}
	return loc
}()

// today is today's date (YYYY-MM-DD) in Turkey time, whatever the server's time zone.
func today() string { return time.Now().In(istanbul).Format("2006-01-02") }

func isValidDate(s string) bool {
	if !isoDate.MatchString(s) {
		return false
	}
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

func addDays(iso string, days int) string {
	t, _ := time.Parse("2006-01-02", iso)
	return t.AddDate(0, 0, days).Format("2006-01-02")
}

// formatShortDate: 2026-12-10 -> 10.12.2026
func formatShortDate(iso string) string {
	if !isValidDate(iso) {
		return iso
	}
	t, _ := time.Parse("2006-01-02", iso)
	return fmt.Sprintf("%02d.%02d.%d", t.Day(), int(t.Month()), t.Year())
}
