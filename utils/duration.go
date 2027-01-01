package utils

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var durationUnits = []struct {
	regex *regexp.Regexp
	unit  time.Duration
}{
	{regexp.MustCompile(`^(\d+) ?min(ute)?s?$`), time.Minute},
	{regexp.MustCompile(`^(\d+) ?h(ou)?rs?$`), time.Hour},
	{regexp.MustCompile(`^(\d+) ?days?$`), 24 * time.Hour},
	{regexp.MustCompile(`^(\d+) ?w(ee)?ks?$`), 7 * 24 * time.Hour},
}

// Parse a duration typed by a user, e.g. "15 minutes", "1 hour", "2 days", or "1 week".
func ParseDuration(input string) (time.Duration, error) {
	cleaned := strings.ToLower(strings.TrimSpace(input))
	for _, durationUnit := range durationUnits {
		captures := durationUnit.regex.FindStringSubmatch(cleaned)
		if captures == nil {
			continue
		}
		amount, err := strconv.ParseInt(captures[1], 10, 64)
		if err != nil || amount > math.MaxInt64/int64(durationUnit.unit) {
			return 0, fmt.Errorf("`%s` is too long", input)
		}
		return time.Duration(amount) * durationUnit.unit, nil
	}
	return 0, fmt.Errorf("Couldn't parse time value `%s`", input)
}
