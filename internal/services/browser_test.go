package services

import "testing"

func TestValidateHomepage(t *testing.T) {
	for url, ok := range map[string]bool{
		"https://brew.sh":    true,
		"http://example.com": true,
		"file:///etc/passwd": false,
		"--help":             false,
		"":                   false,
	} {
		if err := validateHomepage(url); (err == nil) != ok {
			t.Errorf("validateHomepage(%q) error = %v, want ok=%v", url, err, ok)
		}
	}
}
