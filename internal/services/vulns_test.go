package services

import (
	"errors"
	"os"
	"testing"
)

// testdata/*.json is real `brew vulns <formula> --json` output (Homebrew 7.0.21).
func TestParseVulnsJSONFindings(t *testing.T) {
	data, err := os.ReadFile("testdata/vulns-libxml2.json")
	if err != nil {
		t.Fatal(err)
	}

	vulns, err := parseVulnsJSON(data, "libxml2")
	if err != nil {
		t.Fatalf("parseVulnsJSON: %v", err)
	}
	if len(vulns) != 2 || vulns[0].ID != "OSV-2021-777" || vulns[0].Severity != "HIGH" {
		t.Fatalf("got %+v, want the 2 HIGH findings for libxml2", vulns)
	}
}

func TestParseVulnsJSONSkippedIsNotClean(t *testing.T) {
	data, err := os.ReadFile("testdata/vulns-hello-skipped.json")
	if err != nil {
		t.Fatal(err)
	}

	vulns, err := parseVulnsJSON(data, "hello")
	if !errors.Is(err, errNotScanned) {
		t.Fatalf("got vulns=%v err=%v, want errNotScanned for a skipped formula", vulns, err)
	}
}

func TestParseVulnsJSONCleanScan(t *testing.T) {
	data := []byte(`{"findings":[],"skipped_formulae":[],"checked":1,"complete":true,"unscanned_formulae":{}}`)

	vulns, err := parseVulnsJSON(data, "vim")
	if err != nil || vulns == nil || len(vulns) != 0 {
		t.Fatalf("got vulns=%v err=%v, want an empty, non-nil list", vulns, err)
	}
}

func TestParseVulnsJSONUnscanned(t *testing.T) {
	data := []byte(`{"findings":[],"skipped_formulae":[],"checked":0,"complete":false,"unscanned_formulae":{"foo":"no source URL"}}`)

	if _, err := parseVulnsJSON(data, "foo"); !errors.Is(err, errNotScanned) {
		t.Fatalf("err = %v, want errNotScanned", err)
	}
}

func TestParseVulnsJSONLegacyArray(t *testing.T) {
	data := []byte(`[{"name":"openssl@3","version":"3.0.0","vulnerabilities":[{"id":"CVE-2026-0001","severity":"CRITICAL","summary":"x"}]}]`)

	vulns, err := parseVulnsJSON(data, "openssl@3")
	if err != nil || len(vulns) != 1 || vulns[0].Severity != "CRITICAL" {
		t.Fatalf("got vulns=%v err=%v, want 1 CRITICAL finding", vulns, err)
	}
}

func TestParseVulnsJSONUnreadable(t *testing.T) {
	for _, data := range []string{"", "  \n", "Error: something went wrong"} {
		if _, err := parseVulnsJSON([]byte(data), "x"); err == nil {
			t.Errorf("parseVulnsJSON(%q) returned no error", data)
		}
	}
}
