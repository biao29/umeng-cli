package dateutil

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

const DateFormat = "2006-01-02"

// Parse parses a date string with smart defaults.
// Supported formats: "2006-01-02", "today", "yesterday", "-7d", "-30d".
func Parse(input string) (string, error) {
	if input == "" {
		return Yesterday(), nil
	}

	switch strings.ToLower(input) {
	case "today":
		return Today(), nil
	case "yesterday":
		return Yesterday(), nil
	}

	// Relative: -Nd
	if strings.HasPrefix(input, "-") && strings.HasSuffix(input, "d") {
		days, err := strconv.Atoi(input[1 : len(input)-1])
		if err != nil {
			return "", fmt.Errorf("无效的日期格式: %s", input)
		}
		return time.Now().AddDate(0, 0, -days).Format(DateFormat), nil
	}

	// Try YYYY-MM-DD
	if _, err := time.Parse(DateFormat, input); err != nil {
		return "", fmt.Errorf("无效的日期格式: %s (支持: YYYY-MM-DD, today, yesterday, -Nd)", input)
	}
	return input, nil
}

// Today returns today's date.
func Today() string {
	return time.Now().Format(DateFormat)
}

// Yesterday returns yesterday's date.
func Yesterday() string {
	return time.Now().AddDate(0, 0, -1).Format(DateFormat)
}

// DefaultRange returns a date range (startDate, endDate) spanning the given number of days.
func DefaultRange(days int) (string, string) {
	end := time.Now().AddDate(0, 0, -1)
	start := end.AddDate(0, 0, -(days - 1))
	return start.Format(DateFormat), end.Format(DateFormat)
}

// RetentionDate returns a date 8 days ago for complete 7-day retention data.
func RetentionDate() string {
	return time.Now().AddDate(0, 0, -8).Format(DateFormat)
}
