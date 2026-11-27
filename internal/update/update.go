// Package update asks GitHub whether a newer LiteRay release exists.
package update

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const Repo = "abdulrahman-a-dev/LiteRay"

// Check returns the latest release's tag and page when it is newer than
// current, or "" when current is up to date.
func Check(current string) (tag, page string, err error) {
	c := &http.Client{Timeout: 15 * time.Second}
	resp, err := c.Get("https://api.github.com/repos/" + Repo + "/releases/latest")
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("GitHub: %s", resp.Status)
	}
	var rel struct {
		Tag  string `json:"tag_name"`
		Page string `json:"html_url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return "", "", err
	}
	if !Newer(rel.Tag, current) {
		return "", "", nil
	}
	return rel.Tag, rel.Page, nil
}

// Newer reports whether version latest ("v1.2.0") is above current ("1.1.0").
func Newer(latest, current string) bool {
	l, c := parts(latest), parts(current)
	for i := range 3 {
		if l[i] != c[i] {
			return l[i] > c[i]
		}
	}
	return false
}

func parts(v string) [3]int {
	var p [3]int
	v, _, _ = strings.Cut(strings.TrimPrefix(v, "v"), "-") // drop "-beta" etc.
	for i, s := range strings.SplitN(v, ".", 3) {
		p[i], _ = strconv.Atoi(s)
	}
	return p
}
