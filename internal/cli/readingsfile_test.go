package cli

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestReadingsFilePathOnLinuxIsInTheRuntimeDirectory(test *testing.T) {
	calls := 0
	cacheDirectory := func() (string, error) {
		calls++
		return "/home/user/.cache", nil
	}
	path, err := readingsFilePath("linux", "/run/user/1000", cacheDirectory)
	if err != nil || path != "/run/user/1000/sensordeck/readings.json" {
		test.Errorf("got %q, %v", path, err)
	}
	for _, runtimeDirectory := range []string{"", "run/user/1000"} {
		if path, err := readingsFilePath("linux", runtimeDirectory, cacheDirectory); !errors.Is(err, errNoRuntimeDirectory) {
			test.Errorf("%q: got %q, %v", runtimeDirectory, path, err)
		}
	}
	if calls != 0 {
		test.Errorf("the cache directory was asked %d times on Linux", calls)
	}
}

func TestReadingsFilePathOnWindowsIsInTheCacheDirectory(test *testing.T) {
	for _, runtimeDirectory := range []string{"", "/run/user/1000"} {
		path, err := readingsFilePath("windows", runtimeDirectory, func() (string, error) { return "C:/cache", nil })
		if want := filepath.Join("C:/cache", "sensordeck", "readings.json"); err != nil || path != want {
			test.Errorf("%q: got %q, %v, want %q", runtimeDirectory, path, err, want)
		}
	}
	failure := errors.New("%LocalAppData% is not defined")
	if _, err := readingsFilePath("windows", "", func() (string, error) { return "", failure }); !errors.Is(err, failure) {
		test.Errorf("got %v", err)
	}
}
