package core

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"literay/internal/link"
)

// FetchSubscription downloads a subscription and returns its share links.
// Accepts base64 or plain text, one link per line.
func FetchSubscription(url string) ([]string, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	// Many panels pick the output format by User-Agent; v2rayN gets plain links.
	req.Header.Set("User-Agent", "v2rayN/7.0")
	c := &http.Client{Timeout: 20 * time.Second}
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("server returned %s", resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return nil, err
	}
	return ParseSubscription(string(body)), nil
}

func ParseSubscription(body string) []string {
	text := strings.TrimSpace(body)
	if !strings.Contains(text, "://") {
		compact := strings.Join(strings.Fields(text), "")
		if dec, err := link.DecodeBase64(compact); err == nil {
			text = string(dec)
		}
	}
	return link.ExtractLinks(text)
}
