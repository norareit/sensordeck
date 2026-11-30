# Plan: the readings of run in a file for other programs

## Approach

The work follows a reading from the config file to the disk. First the key `readings_file` of the config, which every
command that reads the config takes. Then the document of a round, built without input or output from what `run`
holds at the end of its reading. Then the file: where it is, and how a document replaces it. Then `run`, which makes
the file at its start and writes it in each round that reads. Then the end-to-end tests and the README.

What the tree on `feature-0035-readings-file` holds, and what the plan builds on:

* `internal/config/config.go` holds `Config` with `Interval`, `CommanderInterval`, `CommanderColour`, `Theme`,
  `LibreHardwareMonitorURL`, `Mappings`, `Alarms` and `Metrics`, and `Parse`, whose `switch` on the keys at the top
  ends in the text `unknown key %q, the keys are commander_color, commander_interval, interval,
  librehardwaremonitor_url, metrics, tags and theme`. `errNotAMapping` holds the same list. `parseCommanderColour`
  and `parseMonitorURL` quote a refused value with `%q`
* `internal/config/alarms.go` holds `Threshold{Above, Below int16; HasAbove, HasBelow bool}` with `Alarm(int16) bool`,
  `AlarmPair{Name; Threshold; Normal; Alarm}` and `Config.MetricNames()`, the distinct names of `Mappings` and
  `Alarms`, sorted. `Config.Alarms` is ordered by normal tag. `internal/config/metrics.go` holds `Metric.Unit`, and a
  custom metric cannot have the name of a built-in one
* `internal/sensors` holds `Unit(name)`, the unit of the table of metrics of the README, and `ToValue(float64) int16`,
  which rounds with halves away from zero and clamps to -32768 to 32767
* `internal/cli/run.go` holds `serveRun`, which writes `running: ...` and builds the `feeder`; `feeder.round`, which
  reloads, reopens a lost screen, ensures the theme, writes the clock, and then sends
  `smartmonitor.EncodeUnits(feeding.read(stop, start))`; `feeder.read`, which gathers the readings of the mapped
  metrics into a `map[string]float64`, those of the controller included, and gives `roundUnits(feeding.config,
  readings)`; and `feeder.reload`, which writes `config file %s: %s changed, restart run to apply it` for each key of
  `restartKeys` and copies only `Mappings`, `Alarms` and `Metrics`. So `feeding.config.Interval` stays the interval
  `run` started with, and the mapped metrics are those of the reloaded config
* `internal/cli/runconfig.go` holds `restartKeys(running, reloaded config.Config) []string`, in the order `interval`,
  `commander_interval`, `commander_color`, `librehardwaremonitor_url`
* `internal/cli/main.go` holds `environment`, with `userCacheDir` and `system`, and `Main`, which fills it. Nothing in
  it reads `XDG_RUNTIME_DIR`. `internal/cli/commands.go` holds `innerError`, which gives the error inside an
  `fs.PathError`
* `internal/cli/commands_test.go` holds `harness` and `newHarness()`, which takes no test. The harness gives an error
  for the cache directory unless a test sets `cacheDir`, and `TestRunWithAThemeNeedsNoCacheDirectory` checks that
  `run` on Linux never asks for it
* `e2e/main_test.go` holds `environmentOf`, which adds `XDG_CACHE_HOME` and `XDG_CONFIG_HOME` of the test to
  `os.Environ()` and the given variables after them, and `start` and `runIn`, which use it

The design decisions the spec leaves to the plan:

* **The key is a field of `Config`.** `Config.ReadingsFile bool`, `true` without the key, read by
  `parseReadingsFile(node *yaml.Node) (bool, error)`: a nil node gives `true`; a scalar node whose `ShortTag()` is
  `!!bool` is decoded into a `bool`; any other node gives `readings_file: %q is not true or false` with `node.Value`.
  A quoted `"true"` is a string to YAML and so refused, as R13 asks of a string
* **The document is a value, built by a pure function.** `newReadingsDocument(settings config.Config, readings
  map[string]float64, start time.Time) readingsDocument` in `internal/cli/readingsdocument.go`. The types carry the
  JSON form with struct tags: `readingsDocument{Version int "version"; Time string "time"; IntervalMS int64
  "interval_ms"; Metrics map[string]metricReading "metrics"}`, `metricReading{Value *float64 "value"; Unit string
  "unit"; Thresholds []readingThreshold "thresholds"; Alarm bool "alarm"}` and `readingThreshold{Above *int16
  "above,omitempty"; Below *int16 "below,omitempty"}`. `encoding/json` writes the members of a map sorted by name,
  `nil` pointers as `null`, and `°` as itself. `Thresholds` is made non-nil, so that a metric with no pair gives `[]`.
  `Time` is `start.UTC().Format("2006-01-02T15:04:05.000Z")` and `IntervalMS` is `settings.Interval.Milliseconds()`
* **One rule for the alarm.** `alarm` is `pair.Threshold.Alarm(sensors.ToValue(value))` over the pairs of the metric,
  the call `roundUnits` makes, so the file and the screen cannot disagree. A value that is NaN or infinite is `null`
  and its `alarm` is `false`
* **One rule for the unit.** The unit of a name defined under `metrics` is its `Unit`, and of any other name
  `sensors.Unit(name)`
* **The place is computed apart from the writing.** `readingsFilePath(system, runtimeDirectory string, cacheDirectory
  func() (string, error)) (string, error)` in `internal/cli/readingsfile.go`. On `windows` it calls `cacheDirectory`
  and gives `<cache>/sensordeck/readings.json`; on any other system it does not call it, and gives
  `<runtime>/sensordeck/readings.json` when `filepath.IsAbs(runtimeDirectory)`, and `errNoRuntimeDirectory` otherwise.
  The empty value covers both an unset and an empty variable, which `os.Getenv` cannot tell apart and R3 treats alike
* **The environment gives the variable.** `environment` gains `runtimeDirectory func() string`, which `Main` fills
  with `os.Getenv("XDG_RUNTIME_DIR")`. `newHarness` takes the test and sets the runtime directory of the harness to
  `test.TempDir()`, so that no unit test that runs `run` can write outside a directory of its own (R20)
* **The writer keeps the streak.** `readingsFile{path string; unavailable error; stderr io.Writer; failing bool}` with
  `write(document readingsDocument)`: it marshals the document, creates the directory with `os.MkdirAll(directory,
  0o700)`, writes `readings.json.tmp` with `os.WriteFile(temporary, data, 0o600)`, which replaces a file there, and
  renames it over `readings.json` with `os.Rename`, which replaces the target on Linux and on Windows. Any error of
  these steps, or `unavailable`, is a failed write. The first failed write of a streak writes `readings file <path>:
  <error>`, the error being the one inside an `fs.PathError` or an `os.LinkError` and itself otherwise; the first
  write that succeeds after a streak writes `readings file <path>: written again`
* **The cache directory that cannot be found, on Windows.** The spec does not name this case. `os.UserCacheDir` fails
  on Windows only when `%LocalAppData%` is not defined. The plan reads it as a write that fails under R8, whose
  examples include a directory that cannot be created: the writer is made with `unavailable` set to the error, every
  write fails, and the line of R8 is written once, with `<path>` the name R1 gives, `%LocalAppData%\sensordeck\readings.json`.
  This is recorded in `record.md` so that the review sees it
* **The file is made once, at the start of the feeding.** `(current *session) newReadingsFile(settings config.Config)
  *readingsFile` gives `nil` when `settings.ReadingsFile` is false (R14), and on Linux without an absolute runtime
  directory writes the line of R3 to standard error and gives `nil`. `serveRun` calls it after the line `running:`,
  so the line of R3 is written once, at the start, and a background run, which calls `serveRun` at each start, writes
  it at each start of `run`. The `feeder` gains `readings *readingsFile`
* **A round writes the file between the reading and the screen.** `feeder.read` gives the readings by name, and
  `feeder.round` writes the document of those readings when `feeding.readings` is not `nil`, and then sends
  `roundUnits(feeding.config, readings)`. A round that returns before the reading, for a lost screen, a theme that is
  not ready or a clock that could not be written, writes nothing (R5), and the ticks never read (R5). A failure of a
  value report comes after the write (R4). The document uses `feeding.config`, whose mappings are those of the last
  reload and whose interval is that of the start
* **A change of the key is reported, never applied.** `restartKeys` adds `readings_file` last. `feeder.reload` does not
  copy `ReadingsFile`, and `feeding.readings` is not rebuilt (R15)
* **The end-to-end environment sets the runtime directory.** `environmentOf` drops `XDG_RUNTIME_DIR` from
  `os.Environ()` and adds `XDG_RUNTIME_DIR=<test.TempDir()>` with the other two directories, before the given variables
  (R20). A test that needs the variable unset uses a new `startWithout(test, fake, name, environment, args...)`, which
  is `start` with every entry of that name removed from the list `environmentOf` gives. `start` and the new function
  share a `startWithEnvironment(test, args, variables)`

## Files

- `internal/config/config.go`: `Config.ReadingsFile`, the case `readings_file` of `Parse`, `parseReadingsFile`, and
  `readings_file` in the two lists of keys
- `internal/config/config_test.go`: the key and the two texts
- `internal/cli/readingsdocument.go` (new): the types of the document and `newReadingsDocument`
- `internal/cli/readingsdocument_test.go` (new): the document of a round, and that of `minimal-dark-probes`
- `internal/cli/readingsfile.go` (new): `readingsFilePath`, `errNoRuntimeDirectory`, the line of R3, `readingsFile`
  and its `write`, and `newReadingsFile`
- `internal/cli/readingsfile_test.go` (new): the path on both systems and the cases of R3
- `internal/cli/readingsfile_linux_test.go` (new): the replacement of R6, the mode of R2 and the lines of R8
- `internal/cli/main.go`: `environment.runtimeDirectory` and its value in `Main`
- `internal/cli/run.go`: `feeder.readings`, `serveRun`, `feeder.round` and `feeder.read`
- `internal/cli/runconfig.go`: `readings_file` in `restartKeys`
- `internal/cli/commands_test.go`: `newHarness(test)`, the field `runtimeDir` of the harness and the environment
  that gives it
- every test file of `internal/cli` that calls `newHarness()`: the test passed in
- `internal/cli/runreadings_test.go` (new): `run` and the file, through the harness
- `internal/cli/runconfig_test.go`, `internal/cli/runreload_test.go`: the key in `restartKeys` and in the lines of a
  reload
- `e2e/main_test.go`: `XDG_RUNTIME_DIR` in `environmentOf`, `startWithEnvironment` and `startWithout`
- `e2e/readings_test.go` (new): the three runs of R19
- `README.md`: the list of features, a section on the readings file, and `readings_file` among the keys a reload does
  not apply, in the three places that list them

## Tasks

### 1. The harness takes the test

- [x] Change `newHarness()` in `internal/cli/commands_test.go` to `newHarness(test testing.TB)`, and pass the test at
  each call in `internal/cli`. A helper that calls it with no test in scope, as `runWith(source, stopAfterWaits)` in
  `run_test.go`, takes the test as its first parameter and its callers pass theirs. Nothing else changes, and the
  suite passes as before (R20)
- [x] Run the five commands of the suite. Commit: `feature-0035 Give the harness of the command line its test`

### 2. The key `readings_file` (R13, R16)

- [x] Add tests, failing, to `internal/config/config_test.go`: `Parse` of a config with `readings_file: true`, with
  `readings_file: True` and without the key gives `ReadingsFile` true, and with `readings_file: false` gives false;
  `readings_file: no`, `readings_file: 0` and `readings_file: "true"` are refused with
  `readings_file: "no" is not true or false`, `readings_file: "0" is not true or false` and
  `readings_file: "true" is not true or false`; and the four texts of `TestParseErrors` that list the keys list
  `commander_color, commander_interval, interval, librehardwaremonitor_url, metrics, readings_file, tags and theme`
  (R13)
- [x] In `internal/config/config.go`, add `ReadingsFile bool` to `Config` with its comment, the case
  `readings_file` to `Parse`, `parseReadingsFile` as the approach gives it, called after `parseMonitorURL`, and
  `readings_file` between `metrics` and `tags` in the text of an unknown key and in `errNotAMapping` (R13)
- [x] Add a test to `internal/cli/sensors_test.go`: `sensordeck sensors --config` with a config file holding
  `readings_file: false` lists the readings as it does without the key (R16)

### 3. The document of a round (R9, R10, R11, R12)

- [x] Write `internal/cli/readingsdocument_test.go` with tests, failing, of `newReadingsDocument` (R18):
    - with mappings of `cpu.temp`, `cpu.clock` and `gpu.temp`, readings of the first two only, a `start` of
      `2026-11-30T15:03:07.12+01:00` and an interval of 1 second: `Version` 1, `Time` `2026-11-30T14:03:07.120Z`,
      `IntervalMS` 1000, three members, `cpu.temp` with its value and `°C`, `cpu.clock` with `MHz`, `gpu.temp` with a
      nil value and `alarm` false; and an interval of 250 milliseconds gives 250
    - a reading of `math.NaN()` and one of `math.Inf(1)` give a nil value and `alarm` false
    - a custom metric with `Unit: "rpm"` gives `rpm`, and one with no unit the empty string
    - a metric with no pair gives a non-nil empty `Thresholds`; pairs of `above: 85`, of `below: 10` and of both give
      the one object each with the members they have; a metric with two pairs gives two objects in the order of
      their normal tags
    - `alarm` of `above: 85` is false at 85, true at 85.5 and false at 85.4; of `below: 10` true at 9.4 and false at
      9.5; and with two pairs true when only the second is past its threshold
    - `json.Marshal` of a document with one metric with no reading and no pair gives
      `{"version":1,"time":"...","interval_ms":1000,"metrics":{"gpu.temp":{"value":null,"unit":"°C","thresholds":[],"alarm":false}}}`,
      and of a metric with a pair of `above: 85` gives `"thresholds":[{"above":85}]`
    - R12: `loadConfig` of `theme: minimal-dark-probes`, with the session of `runconfig_test.go`, and no readings
      give exactly the twelve members of R12, and the `thresholds` of the five temperatures that R12 gives, and the
      other seven `[]`
- [x] Add `internal/cli/readingsdocument.go` with the types, `newReadingsDocument`, its unit and alarm rules as the
  approach gives them, reusing `config.Threshold.Alarm` and `sensors.ToValue` (R9, R10)

### 4. The place and the writing of the file (R1, R2, R3, R6, R8)

- [x] Write `internal/cli/readingsfile_test.go` with tests, failing, of `readingsFilePath` (R18): on `linux` with
  `/run/user/1000` it gives `/run/user/1000/sensordeck/readings.json` and does not call the cache directory; with
  `""` and with `run/user/1000` it gives `errNoRuntimeDirectory`; on `windows` with a cache directory `C:/cache` it
  gives `filepath.Join("C:/cache", "sensordeck", "readings.json")` whatever the runtime directory, and with a cache
  directory that fails it gives that error
- [x] Write `internal/cli/readingsfile_linux_test.go` with tests, failing, of `readingsFile.write`, in a temporary
  directory (R18):
    - the first write creates `sensordeck` with mode `0700` and `readings.json` holding the marshalled document, and
      leaves no `readings.json.tmp` (R2, R6)
    - a second write with another `Time` replaces the content whole, and a `readings.json.tmp` that exists before a
      write is replaced and gone after it (R6)
    - with `sensordeck` made a regular file, two writes write the one line
      `readings file <path>: not a directory` and nothing more; after its removal a write writes
      `readings file <path>: written again`, and a further write writes nothing (R8)
    - a writer with `unavailable` set writes `readings file <path>: <error>` once over two writes and creates nothing
- [x] Add `internal/cli/readingsfile.go` with `readingsFilePath`, `errNoRuntimeDirectory`, the line of R3 as a
  constant, `readingsFile` and `write` as the approach gives them (R1, R2, R6, R8)
- [x] Run the five commands of the suite. Commit: `feature-0035 Read the key readings_file and build and write the
  readings document`

### 5. `run` writes the file (R3, R4, R5, R7, R11, R14, R15)

- [x] Add the field `runtimeDir string` to the harness, set to `test.TempDir()` by `newHarness`, and give it as
  `runtimeDirectory` in the environment of `harness.run`
- [x] Write `internal/cli/runreadings_test.go` with tests, failing, through the harness and `twoTags` (R18):
    - `run` with `twoMetrics()` for two rounds leaves `<runtimeDir>/sensordeck/readings.json` with `cpu.temp` 42 and
      `cpu.clock` 1234.4, `interval_ms` 1000 and the `time` of the second round, writes nothing on standard error,
      and sends the values as without the file (R4, R7)
    - with `readings_file: false` in the config, `run` sends the same reports, writes nothing on standard error and
      leaves the runtime directory without `sensordeck` (R14)
    - with the harness runtime directory `""` and with `relative`, `run` writes the line of R3 once on standard
      error over three rounds, creates no file, and sends the values (R3)
    - with the harness on `windows` and `cacheDir` a temporary directory, the file is
      `<cacheDir>/sensordeck/readings.json` and the runtime directory stays empty (R1)
    - a round whose value report fails still writes the file of that round, and with the reopening failing after it,
      the rounds that follow leave its `time` as it was (R4, R5)
    - with `commander.1.temp` mapped through `tags` and the controller of the harness giving 30, changed to 50 after
      the first round: the file of the second round, which reads no controller within `commander_interval`, gives
      30, the value the screen is sent in that round (R11)
- [x] Add tests, failing, to `internal/cli/runconfig_test.go`: `restartKeys` of `ReadingsFile` true to false and false
  to true gives `[readings_file]`, and with `Interval` changed too gives `[interval readings_file]` (R15)
- [x] Add a test, failing, to `internal/cli/runreload_test.go`: a reload of a config that adds `readings_file: false`
  writes `config file <path>: readings_file changed, restart run to apply it` and the file is still written in the
  next round; and extend the test of all the keys so that the line of `readings_file` comes after the four others
  (R15)
- [x] Add `runtimeDirectory func() string` to `environment` in `internal/cli/main.go` and fill it in `Main` with
  `os.Getenv("XDG_RUNTIME_DIR")`. Add `newReadingsFile` to `internal/cli/readingsfile.go`, with the case of a cache
  directory that fails on Windows as the approach gives it (R1, R3, R14)
- [x] In `internal/cli/run.go`, add `readings *readingsFile` to `feeder` and set it in `serveRun` after the line
  `running:`; make `feeder.read` give the readings by name; in `feeder.round`, write the document of the readings when
  `feeding.readings` is not nil, and then send `smartmonitor.EncodeUnits(roundUnits(feeding.config, readings))`.
  Update the comments of `feeder`, `read` and `round` (R4, R5, R11)
- [x] In `internal/cli/runconfig.go`, add `readings_file` last in `restartKeys` and in its comment (R15)
- [x] Where a test of `internal/cli` runs `run` with the harness on `windows` and no `cacheDir`, give it
  `test.TempDir()` as `cacheDir`, so that its standard error is not changed by the line of R8 (R20)
- [x] Run the five commands of the suite. Commit: `feature-0035 Write the readings file in each round of run that
  reads the sensors`

### 6. The end-to-end tests (R19, R20)

- [x] In `e2e/main_test.go`, make `environmentOf` drop `XDG_RUNTIME_DIR` from `os.Environ()` and add
  `XDG_RUNTIME_DIR=<test.TempDir()>` beside `XDG_CACHE_HOME` and `XDG_CONFIG_HOME`, and update its comment; add
  `startWithEnvironment` and `startWithout` as the approach gives them, and make `start` call the first (R20)
- [x] Write `e2e/readings_test.go`, with the fake screen and the tree of `runningTree`, no `nvidia-smi` on the `PATH`,
  and `XDG_RUNTIME_DIR` given as a directory of the test (R19):
    - a config of `interval: 100ms` with `tags` mapping `cpu.temp` with a pair `{normal: 4, alarm: 5, above: 40}`,
      `cpu.clock: 2` and `gpu.temp: 3`: wait until `<dir>/sensordeck/readings.json` exists, decode it into a
      `map[string]json.RawMessage` and check the four members of R9, `version` 1, `interval_ms` 100; then each member
      of `metrics` has the four members of R10; `cpu.temp` has 42, `°C`, `[{"above":40}]` and `alarm` true;
      `cpu.clock` has 1234 and `MHz`; `gpu.temp` has `null` and `alarm` false. Read it again after a later round and
      check that its `time` is later
    - with `XDG_RUNTIME_DIR` unset by `startWithout`: standard error holds the line of R3 once, a value report reaches
      the screen, and the directory given as `XDG_CACHE_HOME` holds no `sensordeck/readings.json`, so that no
      fallback wrote it
    - with `readings_file: false`: a value report reaches the screen, standard error holds no line beginning with
      `readings file`, and the directory given as `XDG_RUNTIME_DIR` has no `sensordeck`
- [x] Run the five commands of the suite. Commit: `feature-0035 Test the readings file end to end`

### 7. The README (R17)

- [ ] In the list of features at the top of `README.md`, add a line that `run` also writes its readings to a JSON file
  that other programs can show
- [ ] Add a section `## The readings file`, after `## The Corsair iCUE Commander Core XT` and before
  `## Running as a service`, that says each point of R17: written in every round that reads the sensors, besides
  driving the screen, so that another program shows the same readings without reading the sensors again; the path on
  Linux, `$XDG_RUNTIME_DIR/sensordeck/readings.json`, and on Windows, `%LocalAppData%\sensordeck\readings.json`, and
  the line of R3 without `XDG_RUNTIME_DIR`; the replacement whole through `readings.json.tmp`; the members of R9 and
  R10 with the example of the spec; how a reader tells stale data from `time` and `interval_ms`, since the file is
  not written while the screen is lost, hung or takes a theme, and stays when `run` ends; the probes of the Commander
  Core XT as of the last reading of the controller; the two lines of R8; that two `run` processes write the same
  file; and that `readings_file: false` turns it off, writes nothing and leaves an old file in place, and that a
  change of it needs a restart
- [ ] Add `readings_file` to the keys a reload does not apply in "Showing sensor values on the screen", and to the
  keys that need a restart in "Running as a service", in "Linux" and in "Windows"
- [ ] Check that every point of R17 is in the README, and that the text has no em dash
- [ ] Commit: `feature-0035 Document the readings file`

## Verification

- [ ] `go test ./...` passes, which runs the end-to-end tests (R18, R19, R20, R21)
- [ ] `go vet ./...` reports nothing (R21)
- [ ] `gofmt -l .` prints no file name (R21)
- [ ] `GOOS=windows GOARCH=amd64 go build ./...` succeeds and reports nothing (R21)
- [ ] `GOOS=windows GOARCH=amd64 go vet ./...` succeeds and reports nothing (R21)
- [ ] `npm run check-changes` passes
- [ ] Each requirement R1 to R21 traces to a task above: R1 (4, 5), R2 (4), R3 (4, 5, 6), R4 (5), R5 (5), R6 (4),
  R7 (5), R8 (4), R9 (3), R10 (3), R11 (3, 5), R12 (3), R13 (2), R14 (5, 6), R15 (5), R16 (2), R17 (7), R18 (2 to 5),
  R19 (6), R20 (1, 5, 6), R21 (verification)
- [ ] The checks of D15 are the human's: the file written by the service on the human's machine, and on Windows the
  path, the replacement, and a reader holding the file open

## Commit Points

- [x] `feature-0035 Write the plan`
- [x] `feature-0035 Give the harness of the command line its test`
- [x] `feature-0035 Read the key readings_file and build and write the readings document`
- [x] `feature-0035 Write the readings file in each round of run that reads the sensors`
- [x] `feature-0035 Test the readings file end to end`
- [ ] `feature-0035 Document the readings file`
