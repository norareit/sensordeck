package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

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

// readingsOf reads the readings file in the directory, where run puts it.
func readingsOf(test *testing.T, directory string) readingsDocument {
	test.Helper()
	return readDocument(test, filepath.Join(directory, "sensordeck", "readings.json"))
}

func TestRunWritesTheReadingsOfEachRoundToTheReadingsFile(test *testing.T) {
	harness := runWith(test, twoMetrics(), 2)
	if status := harness.run("run", "--config", writeConfig(test, twoTags)); status != 0 {
		test.Fatalf("status %d, stderr %q", status, harness.stderr.String())
	}
	document := readingsOf(test, harness.runtimeDir)
	if document.Time != "2026-11-14T15:04:06.000Z" || document.IntervalMS != 1000 || document.Version != 1 {
		test.Errorf("got version %d, time %q, interval %d", document.Version, document.Time, document.IntervalMS)
	}
	temperature, clock := document.Metrics["cpu.temp"], document.Metrics["cpu.clock"]
	if len(document.Metrics) != 2 || temperature.Value == nil || *temperature.Value != 42 || clock.Value == nil || *clock.Value != 1234.4 {
		test.Errorf("metrics %+v", document.Metrics)
	}
	if harness.stderr.Len() != 0 {
		test.Errorf("stderr %q", harness.stderr.String())
	}
	without := runWith(test, twoMetrics(), 2)
	without.run("run", "--config", writeConfig(test, "readings_file: false\n"+twoTags))
	if !reflect.DeepEqual(harness.transport.writes, without.transport.writes) {
		test.Errorf("the file changed what was sent: %s against %s", kinds(test, harness.transport.writes), kinds(test, without.transport.writes))
	}
}

func TestRunWithTheReadingsFileOffWritesNothingAndSendsTheValues(test *testing.T) {
	harness := runWith(test, twoMetrics(), 2)
	if status := harness.run("run", "--config", writeConfig(test, "readings_file: false\n"+twoTags)); status != 0 {
		test.Fatalf("status %d, stderr %q", status, harness.stderr.String())
	}
	if len(valueReports(harness)) != 2 || harness.stderr.Len() != 0 {
		test.Errorf("%d value reports, stderr %q", len(valueReports(harness)), harness.stderr.String())
	}
	if _, err := os.Stat(filepath.Join(harness.runtimeDir, "sensordeck")); !errors.Is(err, os.ErrNotExist) {
		test.Errorf("the directory: %v", err)
	}
}

func TestRunWithoutAnAbsoluteRuntimeDirectorySaysSoOnceAndSendsTheValues(test *testing.T) {
	for _, runtimeDirectory := range []string{"", "relative"} {
		harness := runWith(test, twoMetrics(), 3)
		harness.runtimeDir = runtimeDirectory
		if status := harness.run("run", "--config", writeConfig(test, twoTags)); status != 0 {
			test.Fatalf("%q: status %d, stderr %q", runtimeDirectory, status, harness.stderr.String())
		}
		if want := noRuntimeDirectoryLine + "\n"; harness.stderr.String() != want {
			test.Errorf("%q: stderr %q", runtimeDirectory, harness.stderr.String())
		}
		if len(valueReports(harness)) != 3 {
			test.Errorf("%q: %d value reports", runtimeDirectory, len(valueReports(harness)))
		}
	}
	if _, err := os.Stat("relative"); !errors.Is(err, os.ErrNotExist) {
		test.Errorf("a relative directory was written: %v", err)
	}
}

func TestRunOnWindowsWritesTheReadingsFileInTheCacheDirectory(test *testing.T) {
	harness := runWith(test, twoMetrics(), 1)
	harness.system = "windows"
	harness.cacheDir, harness.cacheDirErr = test.TempDir(), nil
	if status := harness.run("run", "--config", writeConfig(test, twoTags)); status != 0 {
		test.Fatalf("status %d, stderr %q", status, harness.stderr.String())
	}
	if document := readingsOf(test, harness.cacheDir); len(document.Metrics) != 2 {
		test.Errorf("metrics %+v", document.Metrics)
	}
	if entries, err := os.ReadDir(harness.runtimeDir); err != nil || len(entries) != 0 {
		test.Errorf("the runtime directory holds %v, %v", entries, err)
	}
}

func TestRunOnWindowsWithoutACacheDirectorySaysSoOnceAndSendsTheValues(test *testing.T) {
	harness := runWith(test, twoMetrics(), 3)
	harness.system = "windows"
	if status := harness.run("run", "--config", writeConfig(test, twoTags)); status != 0 {
		test.Fatalf("status %d, stderr %q", status, harness.stderr.String())
	}
	want := `readings file %LocalAppData%\sensordeck\readings.json: no cache directory in this test` + "\n"
	if harness.stderr.String() != want {
		test.Errorf("stderr %q, want %q", harness.stderr.String(), want)
	}
	if len(valueReports(harness)) != 3 {
		test.Errorf("%d value reports", len(valueReports(harness)))
	}
}

func TestRunWritesTheReadingsFileOfARoundWhoseValuesFailAndNotWhileTheScreenIsLost(test *testing.T) {
	harness := runWith(test, twoMetrics(), 3)
	harness.transport.failWrites = []bool{false, true}
	harness.transport.reopenErr = errFake
	harness.run("run", "--config", writeConfig(test, twoTags))
	if got := kinds(test, harness.transport.writes); got != "C" {
		test.Errorf("writes %s", got)
	}
	if document := readingsOf(test, harness.runtimeDir); document.Time != "2026-11-14T15:04:05.000Z" {
		test.Errorf("time %q, want that of the first round", document.Time)
	}
}

func TestRunWritesTheControllerReadingsTheRoundSends(test *testing.T) {
	controller := twoProbes()
	controller.values["commander.1.temp"] = 30
	harness := runWithController(test, twoMetrics(), controller, 2)
	changeAtWait(harness, 1, 2, func() { controller.values["commander.1.temp"] = 50 })
	harness.run("run", "--config", writeConfig(test, controllerTags))
	document := readingsOf(test, harness.runtimeDir)
	if probe := document.Metrics["commander.1.temp"]; document.Time != "2026-11-14T15:04:06.000Z" || probe.Value == nil || *probe.Value != 30 {
		test.Errorf("time %q, probe %+v", document.Time, probe)
	}
	if controller.readsAt != 1 {
		test.Errorf("%d reads of the controller", controller.readsAt)
	}
}
