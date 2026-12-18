package services

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// writeTestCacheFile creates filename in the (temporary) cache directory.
func writeTestCacheFile(t *testing.T, dir, filename string, content []byte) string {
	t.Helper()
	cacheFile := filepath.Join(dir, filename)
	if err := os.WriteFile(cacheFile, content, 0600); err != nil {
		t.Fatal(err)
	}
	return cacheFile
}

func TestReadCacheFileWithTTL_ValidCache(t *testing.T) {
	dir := useTempCacheDir(t)
	if err := ensureCacheDir(); err != nil {
		t.Fatal(err)
	}
	content := []byte(`{"test": true}`)
	writeTestCacheFile(t, dir, "test_valid.json", content)

	got := readCacheFileWithTTL("test_valid.json", 5, 24*time.Hour)
	if string(got) != string(content) {
		t.Errorf("readCacheFileWithTTL() = %q, want %q", got, content)
	}
}

func TestReadCacheFileWithTTL_ExpiredCache(t *testing.T) {
	dir := useTempCacheDir(t)
	if err := ensureCacheDir(); err != nil {
		t.Fatal(err)
	}
	cacheFile := writeTestCacheFile(t, dir, "test_expired.json", []byte(`{"test": true}`))

	// Set mod time to 25 hours ago
	oldTime := time.Now().Add(-25 * time.Hour)
	if err := os.Chtimes(cacheFile, oldTime, oldTime); err != nil {
		t.Fatal(err)
	}

	if got := readCacheFileWithTTL("test_expired.json", 5, 24*time.Hour); got != nil {
		t.Errorf("readCacheFileWithTTL() = %q, want nil for an expired file", got)
	}
}

func TestReadCacheFileWithTTL_FileTooSmall(t *testing.T) {
	dir := useTempCacheDir(t)
	if err := ensureCacheDir(); err != nil {
		t.Fatal(err)
	}
	writeTestCacheFile(t, dir, "test_small.json", []byte(`{}`))

	if got := readCacheFileWithTTL("test_small.json", 100, 24*time.Hour); got != nil {
		t.Errorf("readCacheFileWithTTL() = %q, want nil for a file below minSize", got)
	}
}

func TestReadCacheFileWithTTL_FileNotExists(t *testing.T) {
	useTempCacheDir(t)

	if got := readCacheFileWithTTL("nonexistent.json", 0, 24*time.Hour); got != nil {
		t.Errorf("readCacheFileWithTTL() = %q, want nil for a missing file", got)
	}
}

func TestWriteCacheFile_Integration(t *testing.T) {
	useTempCacheDir(t)

	// Test that ensureCacheDir + writeCacheFile + readCacheFile round-trips
	if err := ensureCacheDir(); err != nil {
		t.Fatalf("ensureCacheDir() error: %v", err)
	}

	testFile := "bold_brew_test_cache.json"
	testData := []byte(`{"packages": ["wget", "curl"]}`)

	writeCacheFile(testFile, testData)

	got := readCacheFileWithTTL(testFile, 10, 1*time.Hour)
	if got == nil {
		t.Fatal("readCacheFileWithTTL returned nil, expected data")
	}
	if string(got) != string(testData) {
		t.Errorf("got %q, want %q", string(got), string(testData))
	}
}

func TestCacheDirIsIsolated(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home directory")
	}
	dir := getCacheDir()
	for _, real := range []string{
		filepath.Join(home, "Library", "Caches", "bbrew"),
		filepath.Join(home, ".cache", "bbrew"),
	} {
		if dir == real {
			t.Fatalf("getCacheDir() = %q, tests must not use the real cache", dir)
		}
	}
}
