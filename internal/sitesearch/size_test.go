package sitesearch_test

import (
	"testing"

	"github.com/seedpilot/seedpilot/internal/sitesearch"
)

func TestParseSize(t *testing.T) {
	cases := map[string]int64{
		"1.46GB":      1460000000,
		"768.5MB":     768500000,
		"512KB":       512000,
		"2B":          2,
		"3.5TB":       3500000000000,
		"1.5GiB":      1610612736,
		"256MiB":      268435456,
		"64KiB":       65536,
		"1 TiB":       1099511627776,
		"  12.25 MB ": 12250000,
	}
	for in, want := range cases {
		got, err := sitesearch.ParseSize(in)
		if err != nil || got != want {
			t.Errorf("ParseSize(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
}

func TestParseSizeErrors(t *testing.T) {
	for _, in := range []string{"", "abc", "12", "GB", "1.2.3GB", "5PB"} {
		if _, err := sitesearch.ParseSize(in); err == nil {
			t.Errorf("ParseSize(%q) expected error", in)
		}
	}
}
