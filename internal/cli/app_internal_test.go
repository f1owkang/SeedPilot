package cli

import "testing"

func TestJoinNonEmpty(t *testing.T) {
	cases := []struct {
		parts []string
		want  string
	}{
		{nil, ""},
		{[]string{"", ""}, ""},
		{[]string{"acquired via site-a"}, "acquired via site-a"},
		{[]string{"acquired via site-a", "state probe: unknown"}, "acquired via site-a; state probe: unknown"},
		{[]string{"", "state probe: unknown"}, "state probe: unknown"},
	}
	for _, c := range cases {
		if got := joinNonEmpty(c.parts...); got != c.want {
			t.Fatalf("joinNonEmpty(%v) = %q, want %q", c.parts, got, c.want)
		}
	}
}
