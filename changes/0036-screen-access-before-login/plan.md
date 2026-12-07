# Plan: an optional udev rule that gives the screen to a group, for the service at boot

## Approach

The work adds one file and touches no code of the executable. First the group rule file and the unit test that holds
it to its three lines, then the release archive and its test, then the README. The uaccess rule file is not touched.

What the tree on `feature-0036-screen-access-before-login` holds, and what the plan builds on:

* `udev/70-sensordeck.rules` holds three rules, each under a comment of its own, in the order: hidraw of the screen
  `0483:0065`, hidraw of the Commander Core XT `1b1c:0c2a`, USB device node of the screen
* `udev_test.go` at the module root, package `main`, holds `udevRulesPath`,
  `TestTheUdevRuleHoldsTheHidrawRulesAndTheUsbfsRule`, which checks that each wanted line is present whole and that no
  line sets `power/control` or `power/autosuspend_delay_ms`, and the helper `containsLine`
* `.goreleaser.yaml` lists the files of the archive under `archives[0].files`: `README.md`, `LICENSE`,
  `THIRD_PARTY_LICENSES`, `udev/70-sensordeck.rules`. `release_test.go` holds
  `TestTheGoreleaserConfigurationBuildsTheArchivesOfTheSpec`, which compares that list with `wantFiles` by
  `reflect.DeepEqual`
* `README.md` holds, in `### A release archive`, the paragraph that starts "The archive also holds `README.md`,
  `LICENSE`, `THIRD_PARTY_LICENSES` and the udev rule `udev/70-sensordeck.rules`"; the section
  `## Linux: access to the screen`; and, in `## Running as a service`, `### Linux`, a last paragraph on lingering that
  ends with the sentence "The udev rule of [Linux: access to the screen](#linux-access-to-the-screen) gives access to
  the screen to the user of the active local session, so a service that starts at boot by lingering cannot open the
  screen until that user logs in, and is restarted every 10 seconds until then." `### Windows` follows it. The README
  has only one heading `### Linux`, and no heading `#### Access to the screen at boot`

R2 holds for every line of the group rule file, comments included. So the comments name the uaccess rule file by its
file name, `70-sensordeck.rules`, and never write the word `uaccess`.

The install steps go under a new heading `#### Access to the screen at boot` at the end of `### Linux`, so that R7
links to `#access-to-the-screen-at-boot`, a place of its own rather than the whole `### Linux`.

## Tasks

### The group rule file

- [x] In `udev_test.go`, add the constant `groupRulesPath = "udev/71-sensordeck-group.rules"` and the test
  `TestTheGroupRuleFileHoldsExactlyTheThreeGroupRules`. It reads the file, takes as rules the lines that are neither
  empty nor start with `#`, and fails unless they are, in this order and whole, exactly the three lines of R1. It also
  fails for every line, comment lines included, that holds `uaccess`, `0666`, `power/control` or
  `power/autosuspend_delay_ms`, naming the line. A comment on the test says why: the lines are checked whole and in
  full, so that a loosened or added rule fails here and not on a user's machine. The test fails at this point, as the
  file is missing (R6, R1, R2)
- [x] Write `udev/71-sensordeck-group.rules` with the three rules of R1 in that order, each line exactly as R1 gives
  it. A header comment says that the file is optional; that it is installed beside `70-sensordeck.rules` and not in
  its place; that it gives the screen and the Commander Core XT to every member of the group `sensordeck`, which is
  what lets a service that starts at boot open them before anyone logs in; and that the group must exist, created with
  `groupadd`, for the file to have effect. Each rule has a one-line comment naming its device, as in
  `70-sensordeck.rules`. No line holds the word `uaccess`. Run `go test -run 'Udev|Group' .` and see both udev tests
  pass (R1, R2, R3)
- [x] Check with `git diff master -- udev/70-sensordeck.rules` that the uaccess rule file is unchanged (R4)
- [x] Commit: `feature-0036 Add the optional group udev rule file and its test`

### The release archive

- [x] In `release_test.go`, set `wantFiles` to `README.md`, `LICENSE`, `THIRD_PARTY_LICENSES`,
  `udev/70-sensordeck.rules`, `udev/71-sensordeck-group.rules`, and see the test fail (R5)
- [x] In `.goreleaser.yaml`, add `udev/71-sensordeck-group.rules` to `archives[0].files` directly after
  `udev/70-sensordeck.rules`, which puts it at that path in the archive, beside the uaccess rule file. See the test
  pass (R5)
- [x] Commit: `feature-0036 Ship the group udev rule file in the release archive`

### The README

- [x] In `### A release archive`, make the paragraph on the files of the archive name both rule files: it holds
  `README.md`, `LICENSE`, `THIRD_PARTY_LICENSES`, the udev rule `udev/70-sensordeck.rules`, which
  [Linux: access to the screen](#linux-access-to-the-screen) tells how to install, and the optional udev rule
  `udev/71-sensordeck-group.rules`, which [Access to the screen at boot](#access-to-the-screen-at-boot) tells how to
  install (R9)
- [x] In `## Linux: access to the screen`, after the paragraph on `usbhid` at its end, add a paragraph that names
  `udev/71-sensordeck-group.rules` as an optional second rule file, installed beside `70-sensordeck.rules`, that gives
  the screen and the Commander Core XT to the members of a group, so that they are reached with no local session, as
  by the service at boot with lingering, and links to [Access to the screen at boot](#access-to-the-screen-at-boot)
  for how to install it. One or two sentences (R7)
- [x] In `### Linux` of `## Running as a service`, remove the last sentence of the paragraph on lingering, the one
  quoted under Approach, and in its place write that the udev rule of
  [Linux: access to the screen](#linux-access-to-the-screen) gives the screen to the user of the active local session
  only, so a service that starts at boot by lingering cannot open it until that user logs in and is restarted every 10
  seconds until then, and that the group rule file below gives it at boot (R8)
- [x] After that paragraph, still before `### Windows`, add the heading `#### Access to the screen at boot` and under
  it (R8):
    - that `udev/71-sensordeck-group.rules`, from the release archive or the repository, gives the screen and the
      Commander Core XT to the members of the group `sensordeck`, at boot as at any time, and is installed beside
      `70-sensordeck.rules`, which stays installed for the user of the session
    - the steps as a numbered list, in this order, each command in a code block: `sudo groupadd --system sensordeck`;
      `sudo usermod -aG sensordeck <user>`, with `<user>` the user who runs the service;
      `sudo cp udev/71-sensordeck-group.rules /etc/udev/rules.d/`; reboot
    - that the reboot is needed because the service has the new group from the next start of the user's systemd
      instance, which with lingering is the next boot, and not from a new login, since lingering keeps that instance
      running across logins; and that udev applies the rule at that boot as well
    - the trade-off: every member of the group `sensordeck` has the screen and the Commander Core XT, and not only the
      person at the seat
    - no `udevadm` command anywhere in the heading's text
- [x] Check that `grep -n udevadm README.md` shows no line added by this unit, and that each new link resolves to a
  heading of the README (R7, R8)
- [x] Commit: `feature-0036 Tell how to give the screen to a group for the service at boot`

### The suite and the check on the device

- [x] Run the five commands of `AGENTS.md`: `go test ./...`, end-to-end tests included, `go vet ./...`, `gofmt -l .`,
  `GOOS=windows GOARCH=amd64 go build ./...` and `GOOS=windows GOARCH=amd64 go vet ./...`, and see each succeed with
  nothing reported. Run `npm run check-changes` on the committed tree (R10)
- [x] Ask the human for the check of R11 on the Ubuntu machine: remove `/etc/udev/rules.d/71-sensordeck-local.rules`,
  follow the steps of `#### Access to the screen at boot` with the group rule file of the branch, with lingering on and
  `70-sensordeck.rules` installed, reboot, and before logging in read `journalctl --user -u sensordeck` for the
  opening of the screen and, when the screen hung at boot, its restart with no permission error. Log the outcome the
  human gives in `record.md` and commit it alone (R11)

## Trace

| Requirement | Tasks |
|---|---|
| R1 | the test of the group rule file, the group rule file |
| R2 | the test of the group rule file, the group rule file |
| R3 | the group rule file |
| R4 | the check of the uaccess rule file |
| R5 | `wantFiles`, `.goreleaser.yaml` |
| R6 | the test of the group rule file |
| R7 | the paragraph in "Linux: access to the screen", the check of the links |
| R8 | the replaced sentence, `#### Access to the screen at boot`, the check for `udevadm` |
| R9 | the paragraph on the files of the archive |
| R10 | the suite |
| R11 | the check on the device |
