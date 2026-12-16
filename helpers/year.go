package helpers

import "time"

// Year returns the current year (footers, copyright lines): {{ year }}.
func Year() int { return time.Now().Year() }
