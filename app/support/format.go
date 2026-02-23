package support

import (
	"strconv"
	"strings"
	"time"
)

// Rupiah formats integer value into Indonesian Rupiah currency.
func Rupiah(value int64) string {
	negative := value < 0
	if negative {
		value = -value
	}

	raw := strconv.FormatInt(value, 10)
	if len(raw) <= 3 {
		if negative {
			return "-Rp " + raw
		}

		return "Rp " + raw
	}

	var parts []string
	for len(raw) > 3 {
		parts = append([]string{raw[len(raw)-3:]}, parts...)
		raw = raw[:len(raw)-3]
	}
	if raw != "" {
		parts = append([]string{raw}, parts...)
	}

	result := "Rp " + strings.Join(parts, ".")
	if negative {
		return "-" + result
	}

	return result
}

// DateTimeID formats time to Indonesian-friendly datetime layout.
func DateTimeID(t time.Time) string {
	return t.Format("02 Jan 2006 15:04")
}

// DateOnly formats time to date only.
func DateOnly(t time.Time) string {
	return t.Format("2006-01-02")
}
