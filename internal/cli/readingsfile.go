package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/norareit/sensordeck/internal/config"
)

const (
	readingsDirectoryName = "sensordeck"
	readingsFileName      = "readings.json"
	// windowsReadingsPath is the path of the file in the line of a failed write on Windows when the cache directory
	// cannot be found, which happens only when %LocalAppData% is not defined.
	windowsReadingsPath = `%LocalAppData%\sensordeck\readings.json`
	// noRuntimeDirectoryLine is written once at the start of run on Linux, when the file is on and has no place.
	noRuntimeDirectoryLine = "readings file: XDG_RUNTIME_DIR is not set to an absolute path, no readings file is written"
)

// errNoRuntimeDirectory is the error of readingsFilePath on Linux when XDG_RUNTIME_DIR is unset, empty or relative. The
// XDG base directory specification says a relative path is to be ignored.
var errNoRuntimeDirectory = errors.New("XDG_RUNTIME_DIR is not set to an absolute path")

// readingsFilePath gives the path of the readings file: in the cache directory of the user on Windows, and in the
// runtime directory on any other system, which does not ask for the cache directory.
func readingsFilePath(system, runtimeDirectory string, cacheDirectory func() (string, error)) (string, error) {
	if system == "windows" {
		directory, err := cacheDirectory()
		if err != nil {
			return "", err
		}
		return filepath.Join(directory, readingsDirectoryName, readingsFileName), nil
	}
	if !filepath.IsAbs(runtimeDirectory) {
		return "", errNoRuntimeDirectory
	}
	return filepath.Join(runtimeDirectory, readingsDirectoryName, readingsFileName), nil
}

// readingsFile writes the document of each round to the readings file, and a line to standard error at the first
// failure of a streak and at the first write that succeeds after it. A file whose place could not be found holds the
// error as unavailable, and each of its writes fails with it.
type readingsFile struct {
	path        string
	unavailable error
	stderr      io.Writer
	failing     bool
}

// write replaces the file with the document. The document is written to a temporary file beside it and renamed over
// it, so that a reader gets either the previous document or the new one, complete. The temporary file has a fixed
// name, so that a run killed between the two steps leaves at most that one file, which the next write replaces.
func (file *readingsFile) write(document readingsDocument) {
	err := file.replace(document)
	switch {
	case err != nil && !file.failing:
		file.failing = true
		_, _ = fmt.Fprintf(file.stderr, "readings file %s: %v\n", file.path, readingsError(err))
	case err == nil && file.failing:
		file.failing = false
		_, _ = fmt.Fprintf(file.stderr, "readings file %s: written again\n", file.path)
	}
}

func (file *readingsFile) replace(document readingsDocument) error {
	if file.unavailable != nil {
		return file.unavailable
	}
	data, err := json.Marshal(document)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(file.path), 0o700); err != nil {
		return err
	}
	temporary := file.path + ".tmp"
	if err := os.WriteFile(temporary, data, 0o600); err != nil {
		return err
	}
	return os.Rename(temporary, file.path)
}

// readingsError gives the error inside the error of a step on a path, since the line names the path already.
func readingsError(err error) error {
	var linkError *os.LinkError
	if errors.As(err, &linkError) {
		return linkError.Err
	}
	return innerError(err)
}

// newReadingsFile gives the writer of the readings file of a run with the settings it started with, or nil when the
// file is off or, on Linux, has no place, which it says on standard error. On Windows a cache directory that cannot be
// found makes every write fail, with the line of a failed write.
func (current *session) newReadingsFile(settings config.Config) *readingsFile {
	if !settings.ReadingsFile {
		return nil
	}
	path, err := readingsFilePath(current.env.system, current.env.runtimeDirectory(), current.env.userCacheDir)
	switch {
	case errors.Is(err, errNoRuntimeDirectory):
		_, _ = fmt.Fprintln(current.env.stderr, noRuntimeDirectoryLine)
		return nil
	case err != nil:
		return &readingsFile{path: windowsReadingsPath, unavailable: err, stderr: current.env.stderr}
	}
	return &readingsFile{path: path, stderr: current.env.stderr}
}
