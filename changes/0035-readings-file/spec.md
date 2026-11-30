# The readings of run in a file for other programs

## Context

`sensordeck run`, usually as the systemd user service of unit `0014-systemd-user-service` or the startup task of unit
`0019-windows-startup-task`, reads the mapped metrics in each round and sends their values to the screen. Nothing else
can see those readings. The human wants a second view of the same dashboard: a panel of the Herdr app, a desktop
terminal app whose panels are small JavaScript mods, showing the tiles of the built-in theme `minimal-dark-probes`
(unit `0023-minimal-dark-probes-theme`) and turning a temperature red past its threshold as that theme does since unit
`0030-probes-theme-alarm-colours`.

Reading the sensors a second time, with a separate program or a poll of `sensordeck sensors`, was rejected: it doubles
the work of reading, `nvidia-smi` included, and the Commander Core XT is used by one sensordeck process at a time (unit
`0029-one-sensordeck-process-per-device`), so while `run` holds it `sensors` leaves the probes out. The process that
already reads the sensors, `run`, therefore also writes what it read to a file that other programs read.

What `run` knows in a round, and what the file can carry from it:

- The mapped metrics are the metrics of the theme of the config file, or of its key `tags`. `run` reads only those, so
  the file carries those and no others
- A reading is a name and a number. The unit of a built-in metric follows from its name, as the table of metrics in the
  README gives it, and the unit of a custom metric is its key `unit`, as `sensordeck sensors` writes it
- A metric with an alarm number has one or more alarm pairs, each with a threshold `above`, `below` or both, whole
  numbers. The screen shows the alarm state when the value as sent, rounded and clamped to 16 bits, is greater than
  `above` or less than `below` (R2 and R19 of unit 0028 and the README). The alarm colour is part of the theme and not
  of the config `run` works with
- The labels of the tiles, such as `GPU CABLE`, are text widgets of the theme, with no link to a metric
- The readings of the Commander Core XT are those of its last reading, made at most once per `commander_interval`
  without `commander_color`, and the screen shows them in every round in between
- A round reads the sensors only when the screen is open and holds the theme of the config. While the screen is lost or
  hung, and before and during an upload of the theme, a round reads nothing

`minimal-dark-probes` maps `cpu.temp`, `cpu.util`, `gpu.temp`, `gpu.util`, `ram.util`, `ram.used`, `gpu.mem.used`,
`nvme.2.temp`, `commander.1.temp`, `commander.2.temp`, `net.up` and `net.down`, with thresholds on the five
temperatures. The tile of `nvme.2.temp`, labelled `DISK`, is part of the theme, under the VRAM; which tiles the panel
draws is the panel's choice, and the file carries every mapped metric.

"R*n* of unit 00*nn*" below names a requirement of the spec of that unit in `changes/`.

## Requirements

"A round" is a round of `run` as the README describes it, once per `interval`. "The mapped metrics" of a round are the
metrics of the plain entries and of the alarm pairs of the config that the round uses, after a reload when the file
changed. "The readings file" is the file of R1. "The file is on" when the key `readings_file` of R13 is `true` or is
not given in the config that `run` started with, and "off" when it is `false`.

### Where the file is

- **R1** On Linux the readings file is `$XDG_RUNTIME_DIR/sensordeck/readings.json`. On Windows it is
  `%LocalAppData%\sensordeck\readings.json`, in the directory `sensordeck` of the cache directory of the user, as
  `os.UserCacheDir` gives it, where the log of the startup task and the lock files are
- **R2** `run` creates the directory `sensordeck` of R1 when it does not exist, on Linux with mode `0700`
- **R3** On Linux, when the file is on and `XDG_RUNTIME_DIR` is not set, is empty or is not an absolute path, `run`
  writes no readings file and writes this line to standard error once, at its start, and otherwise runs as it does
  today:

  `readings file: XDG_RUNTIME_DIR is not set to an absolute path, no readings file is written`

### When it is written

- **R4** While the file is on, `run` writes the readings file in every round that reads the sensors, after the reading,
  with the readings of that round. It writes it whether or not the values were then written to the screen successfully
- **R5** A round that reads no sensors, while the screen is lost or hung, or before or during an upload of the theme,
  does not write the file, which keeps its content of the last round that wrote it. The clock ticks between the rounds
  do not write it
- **R6** Each write replaces the file whole: `run` writes the document into the file `readings.json.tmp` in the same
  directory, replacing that file when it exists, and then renames it over `readings.json`. A reader that opens
  `readings.json` at any moment gets either the previous document or the new one, complete
- **R7** When `run` ends, by Ctrl+C, SIGTERM or the stop of the service or of the task, it leaves the readings file as
  it is
- **R8** A write that fails, as when the directory cannot be created, the disk is full, or on Windows a reader holds
  `readings.json` open in a way that refuses its replacement, does not stop `run` and does not change what it sends to
  the screen. At the first failure of a streak of failed writes `run` writes this line to standard error, and none while
  the streak lasts:

  `readings file <path>: <error>`

  At the first write that succeeds after a streak it writes `readings file <path>: written again`. `<path>` is the path
  of R1

### What it holds

- **R9** The readings file is one JSON object, in UTF-8, with these four members and no others:
    - `version`, the number `1`
    - `time`, the moment the round started, as RFC 3339 in UTC with exactly three digits of fractional seconds, such
      as `2026-11-30T14:03:07.120Z`
    - `interval_ms`, the interval of the rounds that `run` runs with, in whole milliseconds
    - `metrics`, an object with one member for each mapped metric of the round, named by the metric name, and no other
      member. A mapped metric that has no reading in the round is a member too
- **R10** Each member of `metrics` is an object with these four members and no others:
    - `value`: the reading as `run` read it, unrounded, as a JSON number. It is `null` when the metric has no reading in
      the round, and when the reading is not a finite number
    - `unit`: for a built-in metric its unit in the table of metrics of the README, such as `°C`, `%`, `MiB`, `GiB` or
      `KiB/s`; for a custom metric the text of its key `unit`, and the empty string without the key
    - `thresholds`: a list with one object for each alarm pair of the metric, in the order of its normal tag, with the
      member `above`, `below` or both, each the whole number of the pair. It is the empty list for a metric with no
      alarm pair
    - `alarm`: `true` when `value` is not `null` and the value as `run` sends it to the screen, rounded with halves away
      from zero and clamped to -32768 to 32767, is greater than the `above` or less than the `below` of one of the
      thresholds, and `false` otherwise. It is the state in which the screen shows that metric's alarm number in its
      alarm colour
- **R11** The readings of the Commander Core XT in the file are those that the round sends to the screen: those of the
  last reading of the controller, as the README says for `commander_interval` and `commander_color`
- **R12** With the built-in theme `minimal-dark-probes` as the theme of the config, `metrics` holds exactly the twelve
  members `commander.1.temp`, `commander.2.temp`, `cpu.temp`, `cpu.util`, `gpu.mem.used`, `gpu.temp`, `gpu.util`,
  `net.down`, `net.up`, `nvme.2.temp`, `ram.used` and `ram.util`, and the `thresholds` of the five temperatures are
  `[{"above": 90}]` for `cpu.temp`, `[{"above": 85}]` for `gpu.temp`, `[{"above": 70}]` for `nvme.2.temp`,
  `[{"above": 60}]` for `commander.1.temp` and `[{"above": 35}]` for `commander.2.temp`

An example with `minimal-dark-probes`, with the second probe unreadable and the GPU past its threshold. The layout of
the whitespace is not part of the format:

```json
{
  "version": 1,
  "time": "2026-11-30T14:03:07.120Z",
  "interval_ms": 1000,
  "metrics": {
    "commander.1.temp": {"value": 41.2, "unit": "°C", "thresholds": [{"above": 60}], "alarm": false},
    "commander.2.temp": {"value": null, "unit": "°C", "thresholds": [{"above": 35}], "alarm": false},
    "cpu.temp": {"value": 63.75, "unit": "°C", "thresholds": [{"above": 90}], "alarm": false},
    "cpu.util": {"value": 12.4, "unit": "%", "thresholds": [], "alarm": false},
    "gpu.mem.used": {"value": 2315, "unit": "MiB", "thresholds": [], "alarm": false},
    "gpu.temp": {"value": 86, "unit": "°C", "thresholds": [{"above": 85}], "alarm": true},
    "gpu.util": {"value": 97, "unit": "%", "thresholds": [], "alarm": false},
    "net.down": {"value": 182.6, "unit": "KiB/s", "thresholds": [], "alarm": false},
    "net.up": {"value": 14.1, "unit": "KiB/s", "thresholds": [], "alarm": false},
    "nvme.2.temp": {"value": 44.85, "unit": "°C", "thresholds": [{"above": 70}], "alarm": false},
    "ram.used": {"value": 21.8, "unit": "GiB", "thresholds": [], "alarm": false},
    "ram.util": {"value": 34.1, "unit": "%", "thresholds": [], "alarm": false}
  }
}
```

### Turning it off

- **R13** The config file of `run` takes the key `readings_file`, a YAML boolean, `true` or `false` or another
  spelling YAML 1.2 gives a boolean such as `True`, which is `true` without the key. A config file whose
  `readings_file` is another value, such as `no`, `0` or a string, is refused as an invalid config, with this text
  after the prefix that names the file:

  `readings_file: "<value>" is not true or false`

  `<value>` is the value as the file writes it, quoted as the other keys quote a value they refuse. The texts of an
  unknown key at the top of the config and of a config that is not a mapping name `readings_file` among the keys, in
  alphabetical order with the others
- **R14** While the file is off, `run` creates no directory of R2, writes no readings file and no line of R3 or R8,
  and leaves a readings file that exists from an earlier `run` as it is. It drives the screen as it does with the file
  on
- **R15** A reload does not apply a change of `readings_file`. When a reload gives a config whose `readings_file`, as
  R13 reads it with its default, differs from that of the config `run` runs with, `run` writes the line it writes for a
  change of `interval`, with `readings_file` as the key:

  `config file <path>: readings_file changed, restart run to apply it`

  and goes on with the value it runs with. Where a reload changes several of the keys that need a restart, the line of
  `readings_file` comes after those of `interval`, `commander_interval`, `commander_color` and
  `librehardwaremonitor_url`
- **R16** `sensordeck sensors` and every other command that reads the config file accept the key, and only `run` acts
  on it

### The documents

- **R17** The README has a section on the readings file that says: that `run` writes it in every round that reads the
  sensors, in addition to driving the screen, so another program can show the same readings without reading the
  sensors again; its path on Linux and on Windows, and what happens without `XDG_RUNTIME_DIR` (R3); that it is
  replaced whole at each write (R6); its members as R9 and R10 give them, with an example; that a reader tells stale
  data by comparing `time` with the current time and `interval_ms`, since the file is not written while the screen is
  lost or the theme uploads and is left in place when `run` ends (R5, R7); that the probes of the Commander Core XT are
  those of the controller's last reading (R11); the lines of R8; and that two `run` processes, each driving a screen,
  write the same file. It also says that the key `readings_file: false` turns the file off, as R13 and R14 give it,
  and that a change of it needs a restart. The places of the README that list the keys a reload does not apply, in the
  section on the config and in those of the service on Linux and the task on Windows, name `readings_file` too. The
  list of features at the top of the README names the readings file

### Tests

- **R18** Unit tests cover:
    - the document of a round, built from the mapped metrics, the readings, the units, the alarm pairs, the time and
      the interval: a metric with a reading, one with none, a reading that is not finite, a custom metric with and
      without `unit`, a metric with no pair, one with a pair of `above`, of `below` and of both, one with two pairs,
      and `alarm` at a value equal to the threshold (`false`), at a reading that rounds past it (`true`, as 85.5 against
      `above: 85`) and at one that rounds to it (`false`, as 85.4)
    - the path of R1 and the case of R3: `XDG_RUNTIME_DIR` set, unset, empty and relative on Linux, and the cache
      directory on Windows
    - the replacement of R6, and the lines of R8 once per streak and at the first write that succeeds after it
    - the key of R13: given as `true`, as `false`, not given, and refused as `no`, as `0` and as a string, with the text
      of R13; and the texts of an unknown key and of a config that is not a mapping, naming `readings_file`
    - that a file that is off writes nothing and no line (R14), and the line of R15 for a change of `readings_file` in
      either direction, alone and after the line of another key that changed
- **R19** End-to-end tests run `run` against the fake screen with `XDG_RUNTIME_DIR` set to a directory of the test:
    - with a config that maps a metric of the fake tree and one that the fake tree does not have, and an alarm pair:
      the readings file appears, is valid JSON with the members of R9 and R10, gives the readable metric its value and
      unit and the other one `null`, and its `time` advances from one round to a later one
    - with `XDG_RUNTIME_DIR` unset: `run` writes the line of R3, writes no readings file and sends values to the screen
    - with `readings_file: false` and `XDG_RUNTIME_DIR` set to a directory of the test: `run` sends values to the
      screen, writes no line about the readings file, and leaves the directory without a `sensordeck` directory
- **R20** No test of the suite writes into the runtime directory or the cache directory of the user who runs it: every
  test that runs `run` gives it a directory of the test
- **R21** The five commands of the suite in `AGENTS.md` succeed

## Decisions

- **D1 `run` writes the file, nothing reads the sensors a second time.** The request rules out a second reader, for the
  cost of reading twice and because the controller is used by one sensordeck process at a time. `run` already has every
  reading, its unit and its alarm state in hand at the end of a round, so writing them out costs one small file per
  round. The cost was judged negligible with the human: a document of about 1.5 KiB per second, on Linux to a file
  system held in memory, next to starting `nvidia-smi` in every round
- **D2 A file, not a socket or a pipe.** A file needs no listener, no protocol and no connection state, and a reader
  that starts or stops at any time, such as a panel of an app, reads it when it likes. A socket would need `run` to
  serve clients from another goroutine and the panel to speak its protocol. The cost is that a reader polls, which at
  one document per second is cheap
- **D3 On Linux, the runtime directory of the user.** `$XDG_RUNTIME_DIR` is private to the user, held in memory as a
  tmpfs, and emptied when the user's last session ends, which suits a file that is replaced every second and means
  nothing after `run` ends. systemd sets it for the user manager, so the service of unit 0014 has it, and so does a
  login shell. On the developer's machine `systemctl --user show-environment` gives
  `XDG_RUNTIME_DIR=/run/user/1000`
- **D4 No fallback without `XDG_RUNTIME_DIR` (R3).** A fallback to `/tmp` was rejected because `/tmp` is shared by every
  user, so another user could create `/tmp/sensordeck` first and see or replace the readings, and it may be on disk. A
  fallback to the cache directory was rejected because it is on disk, against the point of D3. Without the variable,
  which happens under `sudo`, cron or a login without logind, and not for the service, the file is left out with a
  line that says why, and `run` drives the screen as before. The XDG base directory specification says a relative
  path is to be ignored, so a relative value counts as unset
- **D5 On Windows, the cache directory of the user.** Windows has no runtime directory held in memory for a user. The
  project already keeps the files of `run` on Windows in `%LocalAppData%\sensordeck\`, the log of the startup task and
  the lock files of unit 0029, so the readings file goes there too, and the same reader code finds it under one name
  on both systems. The cost is a write to disk in each round, of about 1.5 KiB and the metadata of a rename, which next
  to the log of the task and the life of a drive is small. This is open question 1 of the approval
- **D6 On by default, with a key to turn it off (R13 to R16).** The file costs a small write per round, is private to
  the user, and does nothing when nobody reads it, so a key to turn it on would be one more step for the one use it
  has. The human took item 1 of "Beyond the request", a key to turn it off, so that a user who reads no file, and on
  Windows one who wants no write to disk in each round, has no cost of D1 or D5. The key is a boolean and not a path,
  because a second path is item 4 and not taken. The value is a YAML boolean and nothing else, as `true` and `false`,
  because YAML 1.2 reads a word such as `no` as a string, and accepting it as false by a rule of
  our own would be one more rule to document for no need. This is open question 2 of the approval
- **D7 Written only in a round that reads (R5).** The sensors are read by the rounds that drive the screen, and only
  when the screen is ready. Writing the file in the other rounds would need a reading of its own, which is a change to
  how `run` reads and is not what the request asks. A reader sees the file go stale while the screen is lost, by its
  `time`, which is the one rule a reader needs anyway for a `run` that was killed. Reading and writing while the screen
  is lost is item 2 of "Beyond the request". This is open question 3 of the approval
- **D8 One time for the document.** `time` is the start of the round, which is the moment the readings of the round
  were taken, and with `interval_ms` it tells a reader whether `run` is still writing. A time per metric, which would
  show that the probes without `commander_color` may be up to `commander_interval` old, is item 3 of "Beyond the
  request". The screen shows those probes the same way, so the panel and the screen agree
- **D9 The value unrounded, the alarm as the screen judges it.** The reading itself is the most a reader can have; a
  panel that shows tenths, or rounds as the screen does, takes it from there. `alarm` is computed by `run` with the rule
  the screen is sent by, on the rounded value, so that a reader does not have to reproduce the rounding to agree with
  the screen at the edge, such as 85.4 against `above: 85`. The thresholds are given too, as the request asks, so a
  reader can say what a threshold is
- **D10 A missing reading is `null`, not left out (R9, R10).** A member for every mapped metric lets a reader tell a
  metric that could not be read from one that is not mapped. A reading that is not a finite number cannot be written in
  JSON, and it is shown as no reading rather than making the whole write fail
- **D11 No labels and no colours in the file.** The labels of the tiles and the alarm colour are drawing of the theme:
  text widgets with no link to a metric, and a colour of a number widget that the config of `run` does not hold. The
  panel draws its own tiles, with its own labels by metric name and its own red. The request asks for the alarm state,
  which `alarm` gives
- **D12 A fixed name for the temporary file (R6).** A write into `readings.json.tmp` and a rename is atomic on both
  systems for a reader of `readings.json`, and a fixed name means a `run` that is killed between the two leaves at most
  that one file, which the next write replaces. A random name would leave a new file at each such kill
- **D13 The file is left in place at the end (R7).** A reader has to judge the age of the file anyway, for a `run` that
  was killed or a screen that is lost, so removing it at a clean end would add a second rule and no information. On
  Linux the runtime directory is emptied at the end of the user's last session
- **D14 The version and the members (R9).** `version` is 1. A later unit that removes a member, renames one or changes
  what one means raises it; a unit that adds a member does not, so a reader ignores members it does not know. The
  members are named in lower case with underscores, and the unit of a duration is in its name, as `interval_ms`
- **D15 The checks outside the sandbox are the human's.** That the file is written by the service on the human's
  machine, and every behaviour on Windows, the path and the replacement with a reader holding the file included, are
  checked by the human. The automated loop does not wait for them
- **D16 A change of `readings_file` needs a restart (R15).** Applying it on a reload would mean starting and stopping
  the writes, and the lines of R3 and R8, in the middle of a run, with tests of each direction, for a key that is set
  once. `run` already treats `interval`, `commander_interval`, `commander_color` and `librehardwaremonitor_url` this
  way, with a line that says a restart applies it, and the key joins them with the same line, last in the order so the
  existing lines keep their order
- **D17 Turning the file off leaves an old file in place (R14).** A file left by an earlier `run` is stale by its
  `time`, which a reader judges anyway (D13). Removing it at the start of a `run` with the file off would be a write by
  a `run` told not to write, and on Linux the runtime directory is emptied at the end of the user's last session

## Non-goals

- The Herdr panel itself, its mod and its configuration, which live in the Herdr setup and not in this project
- Readings of metrics that the config does not map, and a way to name extra metrics for the file
- The labels and the colours of a theme in the file
- A socket, a pipe, an HTTP endpoint or any other way to get the readings than the file
- `sensordeck sensors` taking its readings from the file
- `run` without a screen, and writing the file while `run` refuses to start for lack of one
- Two `run` processes on one Linux machine, each driving a screen, writing two files: both write the same file, and the
  one that wrote last wins
- Keeping the file from other programs of the same user. The file holds readings of the machine, not a secret

## Beyond the request

1. Taken by the human, as R13 to R16 and D6, D16 and D17: a key `readings_file: false` in the config file that turns
   the file off
2. Reading the sensors and writing the file in the rounds in which the screen is lost or hung or the theme uploads. It
   changes the structure of the round, so that reading no longer depends on the screen, with the controller and the
   custom metrics read in those rounds too, and tests of each state. Without it, the panel shows stale data while the
   screen is unplugged or recovering, and for about 10 seconds at each start, which it can tell by `time`
3. A time per metric, the moment of the reading it gives, so a reader can tell that the probes are up to
   `commander_interval` old. It is a member in R10, the time of the controller's last reading and of the last run of a
   command metric carried to the document, and tests. Without it, the probes show the age of their last reading as on
   the screen, unseen
4. A flag of `run`, or a key, that names another path for the file, so two `run` processes write two files. It is a
   flag, its use in the service and the task, and tests. Without it, two `run` processes write one file, a case no one
   has

## Open questions for the approval

The spec decides each of these as stated. Approving the spec takes that answer, and another answer changes the
decision named before the approval.

1. On Windows, is the file to be written to `%LocalAppData%\sensordeck\readings.json` on disk in each round (D5, the
   spec's answer), or is Windows left out of this unit, with no readings file there, until a panel on Windows is wanted?
2. Is the file on by default, with the key `readings_file: false` to turn it off (D6, the spec's answer), or off by
   default, with `readings_file: true` to turn it on?
3. Is the file to be written only in the rounds that read the sensors, and so not while the screen is lost or the theme
   uploads (D7, the spec's answer), or is item 2 of "Beyond the request" taken?
