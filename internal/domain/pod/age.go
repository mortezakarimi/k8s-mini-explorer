package pod

import "time"

// FormatAge returns a human-readable age string for a resource created at createdAt.
func FormatAge(createdAt, now time.Time) string {
	d := now.Sub(createdAt)
	if d < time.Minute {
		return formatUnit(d, time.Second, "s")
	}
	if d < time.Hour {
		return formatUnit(d, time.Minute, "m")
	}
	if d < 24*time.Hour {
		return formatUnit(d, time.Hour, "h")
	}
	return formatUnit(d, 24*time.Hour, "d")
}

func formatUnit(d, unit time.Duration, suffix string) string {
	return itoa(int(d/unit)) + suffix
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}
