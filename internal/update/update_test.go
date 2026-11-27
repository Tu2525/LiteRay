package update

import "testing"

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		latest, current string
		want            bool
	}{
		{"v1.2.0", "1.1.0", true},
		{"v1.10.0", "1.9.3", true},
		{"v1.1.0", "1.1.0", false},
		{"v1.0.9", "1.1.0", false},
		{"v2.0.0-beta", "1.9.0", true},
		{"", "1.1.0", false},
	} {
		if got := Newer(c.latest, c.current); got != c.want {
			t.Errorf("Newer(%q, %q) = %v", c.latest, c.current, got)
		}
	}
}
