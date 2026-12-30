package utils

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/janimationd/JacuzziBot/constants"
)

const EventIdTimeFormat = "2006-01-02_15-04-05.000000"

// Formats a time for displaying to users, e.g. "2026-12-30 04:50:34 PST". Uses the short name of the time's timezone,
// or its UTC offset (e.g. "UTC-03:00") if it doesn't have one.
func FormatUITime(t time.Time) string {
	zone, _ := t.Zone()
	// Timezones without a short name either have an empty name or a numeric one like "-03".
	if zone == "" || zone[0] == '+' || zone[0] == '-' {
		zone = "UTC" + t.Format("-07:00")
	}
	return t.Format(time.DateTime) + " " + zone
}

// Formats a floating point value with up to a certain amount of decimal precision, as needed.
func FormatUIFloat(f float64) string {
	var result string

	// If the amount would normally just show up as "0" when it actually isn't.
	limit := math.Pow(10, -float64(constants.UIFloatMaxDisplayedDecimalPrecision))
	if f > -limit && f < limit && f != 0 {
		result = fmt.Sprintf("%f", f)
	} else {
		formatStr := fmt.Sprintf("%%.%df", constants.UIFloatMaxDisplayedDecimalPrecision)
		result = fmt.Sprintf(formatStr, f)
	}

	// Trim any trailing zeros or decimal points
	result = strings.TrimRight(result, "0")
	result = strings.TrimRight(result, ".")

	return result
}

// Returns "s" if the amount would warrant it, otherwise returns "".
// For formatting plural nouns, e.g. "0 points", "0.5 points", "1 point", "1.5 points", "2 points"
func Plural[T Number](amount T) string {
	if math.Abs(float64(amount)) != 1 {
		return "s"
	}
	return ""
}

// Roughly describes a duration of time in a human-readable format, e.g. "15 minutes" or "3 months".
func FormatUIDuration(duration time.Duration) string {
	const oneDay = 24 * time.Hour
	// We approximate 1 month as 30 days; sue me.
	const oneMonth = 30 * oneDay
	// Same thing, 365 days are a year.
	const oneYear = 365 * oneDay

	switch {
	case 0 <= duration && duration < time.Minute:
		amount := int64(duration.Seconds())
		return fmt.Sprintf("%d second%s", amount, Plural(float64(amount)))
	case time.Minute <= duration && duration < time.Hour:
		amount := int64(duration.Minutes())
		return fmt.Sprintf("%d minute%s", amount, Plural(float64(amount)))
	case time.Hour <= duration && duration < oneDay:
		amount := int64(duration.Hours())
		return fmt.Sprintf("%d hour%s", amount, Plural(float64(amount)))
	case oneDay <= duration && duration < oneMonth:
		amount := int64(duration.Hours() / 24)
		return fmt.Sprintf("%d day%s", amount, Plural(float64(amount)))
	case oneMonth <= duration && duration < oneYear:
		amount := int64(duration.Hours() / 24 / 30)
		return fmt.Sprintf("%d month%s", amount, Plural(float64(amount)))
	default:
		amount := int64(duration.Hours() / 24 / 365)
		return fmt.Sprintf("%d years%s", amount, Plural(float64(amount)))
	}
}

// Get the sign string of the numeric value ("" for negatives or zero, and "+" for positives).
func SignString[T Number](val T) string {
	if val > 0 {
		return "+"
	}
	// Don't return anything for negatives because they'll be written out with their negative sign already.
	return ""
}

func Atoi(input string) int {
	num, err := strconv.Atoi(input)
	if err != nil {
		panic(err)
	}
	return num
}

func Atof(input string) float64 {
	num, err := strconv.ParseFloat(input, 64)
	if err != nil {
		panic(err)
	}
	return num
}
