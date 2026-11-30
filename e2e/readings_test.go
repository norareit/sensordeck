//go:build linux

package e2e

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/norareit/sensordeck/internal/fakescreen"
)

const readingsConfig = "interval: 100ms\ntags:\n  cpu.temp: {alarms: [{normal: 4, alarm: 5, above: 40}]}\n  cpu.clock: 2\n  gpu.temp: 3\n"

// readingsSetup gives a fake screen as hidraw3, the environment of the tree of the spec with no nvidia-smi on the PATH
// and with a runtime directory of the test, which it gives too.
func readingsSetup(test *testing.T) (*fakescreen.Fake, *fakescreen.Screen, []string, string) {
	test.Helper()
	fake := fakescreen.New(test)
	screen := fake.Add(3, "name", "")
	tree, _ := runningTree(test, fake)
	runtimeDirectory := test.TempDir()
	return fake, screen, append(environmentFor(test, tree, ""), "XDG_RUNTIME_DIR="+runtimeDirectory), runtimeDirectory
}

// readReadings waits until the readings file exists and holds a time other than the one given, and gives its members.
func readReadings(test *testing.T, path, otherThan string) map[string]json.RawMessage {
	test.Helper()
	deadline := time.Now().Add(reportLimit)
	for time.Now().Before(deadline) {
		var members map[string]json.RawMessage
		if data, err := os.ReadFile(path); err == nil {
			if err := json.Unmarshal(data, &members); err != nil {
				test.Fatalf("%s is not valid JSON: %v: %s", path, err, data)
			}
			if string(members["time"]) != otherThan {
				return members
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	test.Fatalf("%s held no new document within %v", path, reportLimit)
	return nil
}

func expectMembers(test *testing.T, what string, members map[string]json.RawMessage, names ...string) {
	test.Helper()
	if len(members) != len(names) {
		test.Errorf("%s: members %v, want %v", what, members, names)
	}
	for _, name := range names {
		if _, found := members[name]; !found {
			test.Errorf("%s: no member %s in %v", what, name, members)
		}
	}
}

func TestRunWritesTheReadingsFile(test *testing.T) {
	fake, _, environment, runtimeDirectory := readingsSetup(test)
	running := start(test, fake, environment, "run", "--config", writeConfigFile(test, readingsConfig))
	path := filepath.Join(runtimeDirectory, "sensordeck", "readings.json")
	document := readReadings(test, path, "")
	expectMembers(test, "the document", document, "version", "time", "interval_ms", "metrics")
	if string(document["version"]) != "1" || string(document["interval_ms"]) != "100" {
		test.Errorf("version %s, interval_ms %s", document["version"], document["interval_ms"])
	}
	var metrics map[string]map[string]json.RawMessage
	if err := json.Unmarshal(document["metrics"], &metrics); err != nil {
		test.Fatalf("metrics %s: %v", document["metrics"], err)
	}
	if len(metrics) != 3 {
		test.Errorf("metrics %v", metrics)
	}
	for name, member := range metrics {
		expectMembers(test, name, member, "value", "unit", "thresholds", "alarm")
	}
	want := map[string]map[string]string{
		"cpu.temp":  {"value": "42", "unit": `"°C"`, "thresholds": `[{"above":40}]`, "alarm": "true"},
		"cpu.clock": {"value": "1234", "unit": `"MHz"`, "thresholds": "[]", "alarm": "false"},
		"gpu.temp":  {"value": "null", "unit": `"°C"`, "thresholds": "[]", "alarm": "false"},
	}
	for name, members := range want {
		for member, value := range members {
			if got := string(metrics[name][member]); got != value {
				test.Errorf("%s: %s is %s, want %s", name, member, got, value)
			}
		}
	}
	var first time.Time
	if err := json.Unmarshal(document["time"], &first); err != nil {
		test.Fatalf("time %s: %v", document["time"], err)
	}
	var later time.Time
	if err := json.Unmarshal(readReadings(test, path, string(document["time"]))["time"], &later); err != nil || !later.After(first) {
		test.Errorf("the time went from %v to %v, %v", first, later, err)
	}
	if outcome, _ := running.stop(syscall.SIGTERM); outcome.stderr != "" {
		test.Errorf("stderr %q", outcome.stderr)
	}
}

func TestRunWithoutTheRuntimeDirectoryWritesNoReadingsFile(test *testing.T) {
	fake, screen, environment, _ := readingsSetup(test)
	cacheDirectory := test.TempDir()
	environment = append(environment, "XDG_CACHE_HOME="+cacheDirectory)
	running := startWithout(test, fake, "XDG_RUNTIME_DIR", environment, "run", "--config", writeConfigFile(test, readingsConfig))
	if _, reached := waitForReport(screen, 0, reportLimit, func(pairs map[uint8]uint16) bool { return pairs[2] == 1234 }); !reached {
		test.Fatalf("no value report arrived: %v", screen.Reports())
	}
	outcome, _ := running.stop(syscall.SIGTERM)
	line := "readings file: XDG_RUNTIME_DIR is not set to an absolute path, no readings file is written\n"
	if strings.Count(outcome.stderr, line) != 1 {
		test.Errorf("stderr %q", outcome.stderr)
	}
	if _, err := os.Stat(filepath.Join(cacheDirectory, "sensordeck", "readings.json")); !errors.Is(err, os.ErrNotExist) {
		test.Errorf("a readings file in the cache directory: %v", err)
	}
}

func TestRunWithTheReadingsFileOffWritesNone(test *testing.T) {
	fake, screen, environment, runtimeDirectory := readingsSetup(test)
	running := start(test, fake, environment, "run", "--config", writeConfigFile(test, "readings_file: false\n"+readingsConfig))
	if _, reached := waitForReport(screen, 0, reportLimit, func(pairs map[uint8]uint16) bool { return pairs[2] == 1234 }); !reached {
		test.Fatalf("no value report arrived: %v", screen.Reports())
	}
	outcome, _ := running.stop(syscall.SIGTERM)
	for _, line := range strings.Split(outcome.stderr, "\n") {
		if strings.HasPrefix(line, "readings file") {
			test.Errorf("stderr %q", outcome.stderr)
		}
	}
	if _, err := os.Stat(filepath.Join(runtimeDirectory, "sensordeck")); !errors.Is(err, os.ErrNotExist) {
		test.Errorf("the directory sensordeck: %v", err)
	}
}
