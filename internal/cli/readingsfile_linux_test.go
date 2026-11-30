package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// newTestReadingsFile gives a writer of the readings file in a directory of the test, and its standard error.
func newTestReadingsFile(test *testing.T) (*readingsFile, *bytes.Buffer) {
	stderr := &bytes.Buffer{}
	path := filepath.Join(test.TempDir(), "sensordeck", "readings.json")
	return &readingsFile{path: path, stderr: stderr}, stderr
}

func documentAt(time string) readingsDocument {
	return readingsDocument{Version: 1, Time: time, IntervalMS: 1000, Metrics: map[string]metricReading{}}
}

func readDocument(test *testing.T, path string) readingsDocument {
	test.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		test.Fatal(err)
	}
	var document readingsDocument
	if err := json.Unmarshal(data, &document); err != nil {
		test.Fatalf("%s: %v", data, err)
	}
	return document
}

func TestReadingsFileWriteCreatesThePrivateDirectoryAndLeavesNoTemporaryFile(test *testing.T) {
	file, stderr := newTestReadingsFile(test)
	file.write(documentAt("2026-11-30T14:03:07.120Z"))
	info, err := os.Stat(filepath.Dir(file.path))
	if err != nil || !info.IsDir() || info.Mode().Perm() != 0o700 {
		test.Fatalf("directory %v, %v", info, err)
	}
	if got := readDocument(test, file.path); got.Time != "2026-11-30T14:03:07.120Z" || got.Version != 1 {
		test.Errorf("got %+v", got)
	}
	if _, err := os.Stat(file.path + ".tmp"); !errors.Is(err, os.ErrNotExist) {
		test.Errorf("the temporary file: %v", err)
	}
	if stderr.Len() != 0 {
		test.Errorf("stderr %q", stderr.String())
	}
}

func TestReadingsFileWriteReplacesTheFileAndATemporaryFileWhole(test *testing.T) {
	file, _ := newTestReadingsFile(test)
	file.write(documentAt("2026-11-30T14:03:07.120Z"))
	if err := os.WriteFile(file.path+".tmp", bytes.Repeat([]byte("x"), 4096), 0o600); err != nil {
		test.Fatal(err)
	}
	file.write(documentAt("2026-11-30T14:03:08.120Z"))
	if got := readDocument(test, file.path); got.Time != "2026-11-30T14:03:08.120Z" {
		test.Errorf("got %+v", got)
	}
	if _, err := os.Stat(file.path + ".tmp"); !errors.Is(err, os.ErrNotExist) {
		test.Errorf("the temporary file: %v", err)
	}
}

func TestReadingsFileWritesALineOncePerStreakOfFailuresAndWhenWrittenAgain(test *testing.T) {
	file, stderr := newTestReadingsFile(test)
	directory := filepath.Dir(file.path)
	if err := os.WriteFile(directory, nil, 0o600); err != nil {
		test.Fatal(err)
	}
	file.write(documentAt("2026-11-30T14:03:07.120Z"))
	file.write(documentAt("2026-11-30T14:03:08.120Z"))
	if want := "readings file " + file.path + ": not a directory\n"; stderr.String() != want {
		test.Errorf("stderr %q, want %q", stderr.String(), want)
	}
	stderr.Reset()
	if err := os.Remove(directory); err != nil {
		test.Fatal(err)
	}
	file.write(documentAt("2026-11-30T14:03:09.120Z"))
	if want := "readings file " + file.path + ": written again\n"; stderr.String() != want {
		test.Errorf("stderr %q, want %q", stderr.String(), want)
	}
	stderr.Reset()
	file.write(documentAt("2026-11-30T14:03:10.120Z"))
	if stderr.Len() != 0 {
		test.Errorf("stderr %q", stderr.String())
	}
}

func TestReadingsFileThatIsUnavailableWritesItsLineOnceAndCreatesNothing(test *testing.T) {
	file, stderr := newTestReadingsFile(test)
	file.unavailable = errors.New("%LocalAppData% is not defined")
	file.write(documentAt("2026-11-30T14:03:07.120Z"))
	file.write(documentAt("2026-11-30T14:03:08.120Z"))
	if want := "readings file " + file.path + ": %LocalAppData% is not defined\n"; stderr.String() != want {
		test.Errorf("stderr %q, want %q", stderr.String(), want)
	}
	if _, err := os.Stat(filepath.Dir(file.path)); !errors.Is(err, os.ErrNotExist) {
		test.Errorf("the directory: %v", err)
	}
}
