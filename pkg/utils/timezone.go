package utils

import (
	"log"
	"time"
)

var appLocation *time.Location

func init() {
	SetTimezone("Asia/Makassar")
}

// SetTimezone configures the global application timezone (default Asia/Makassar / WITA).
func SetTimezone(tz string) {
	if tz == "" {
		tz = "Asia/Makassar"
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		log.Printf("[Timezone] Failed to load %q (%v), falling back to UTC+8", tz, err)
		loc = time.FixedZone("WITA", 8*3600)
	}
	appLocation = loc
	time.Local = loc
}

// Location returns the configured application time.Location.
func Location() *time.Location {
	if appLocation == nil {
		SetTimezone("Asia/Makassar")
	}
	return appLocation
}

// Now returns the current time in the configured application timezone.
func Now() time.Time {
	return time.Now().In(Location())
}

// TodayString returns YYYY-MM-DD in the configured application timezone.
func TodayString() string {
	return Now().Format("2006-01-02")
}
