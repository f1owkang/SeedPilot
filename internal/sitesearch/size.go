package sitesearch

import (
	"fmt"
	"strconv"
	"strings"
)

var unitMultipliers = []struct {
	suffix     string
	multiplier int64
}{
	{"TIB", 1024 * 1024 * 1024 * 1024},
	{"GIB", 1024 * 1024 * 1024},
	{"MIB", 1024 * 1024},
	{"KIB", 1024},
	{"TB", 1000 * 1000 * 1000 * 1000},
	{"GB", 1000 * 1000 * 1000},
	{"MB", 1000 * 1000},
	{"KB", 1000},
	{"B", 1},
}

func ParseSize(s string) (int64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("empty size string")
	}
	upper := strings.ToUpper(s)
	for _, u := range unitMultipliers {
		if !strings.HasSuffix(upper, u.suffix) {
			continue
		}
		numStr := strings.TrimSpace(s[:len(s)-len(u.suffix)])
		if numStr == "" {
			return 0, fmt.Errorf("missing number in %q", s)
		}
		num, err := strconv.ParseFloat(numStr, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid number %q: %w", numStr, err)
		}
		return int64(num * float64(u.multiplier)), nil
	}
	return 0, fmt.Errorf("no known unit in %q", s)
}
