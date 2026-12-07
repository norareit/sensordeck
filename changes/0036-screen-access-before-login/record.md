---
kind: feature
status: implemented
timestamp: 2026-12-06T16:23:24Z
---

# An optional udev rule that gives the screen to a group, for the service at boot

## Log

- 2026-12-06T16:23:24Z [Claude Code, anthropic/claude-opus-5-5] as the specifier, wrote the spec from a request
  written by another session and passed on by the human: ship as an optional second udev rule file the group rule seen
  to let the service at boot with lingering restart the screen before the login. Before writing it the human chose the
  group `sensordeck` over `plugdev` and the name `71-sensordeck-group.rules` over `71-sensordeck-linger.rules`. The
  spec corrects the request on one point, D4: with lingering the new group reaches the service at the next boot and
  not at a re-login. The status is `draft`
- 2026-12-06T16:39:17Z [Claude Code, anthropic/claude-opus-5-5] as the specifier, revised the spec after a spec
  review of `7a2a761`, with the human deciding each finding. S1, the `udevadm trigger` alternative of R8 being broader
  than the device, missing the reload of the rules and going against D4 of unit 0003: taken. R8 now ends the install
  with a reboot and names no `udevadm` command, and D5 gives the reason. S2, nothing checking the boot behaviour with
  the shipped file: taken as R11 and D6, a check on the device by the human before `implemented`, with the old local
  rule removed first. The human declined item 1 of "Beyond the request". The status is `draft`
- 2026-12-06T16:54:18Z [human] approved the spec. The status is `approved`
- 2026-12-06T16:56:11Z [Claude Code, anthropic/claude-opus-5-5] as the planner, wrote the plan against the tree of
  `feature-0036-screen-access-before-login`. The install steps go under a new heading of their own in
  "Running as a service", "Linux", for R7 to link to, and the comments of the group rule file name the uaccess
  rule file by its file name, since R2 bars the word `uaccess` from every line. The status is `approved`
- 2026-12-06T17:20:00Z [Claude Code, anthropic/claude-sonnet-5-5] as the implementer, began the work. The status is
  `in-progress`
- 2026-12-06T17:25:00Z [Claude Code, anthropic/claude-sonnet-5-5] as the implementer, built the group rule file, the
  release archive entry and the README text in three commits, the test of the group rule file written first and seen
  failing for the missing file. On `39187b3`, `go test ./...`, `go vet ./...`, `gofmt -l .` and the windows build and
  vet reported nothing wrong. `git diff` shows `udev/70-sensordeck.rules` unchanged. `grep udevadm README.md` finds
  nothing. `npm run check-changes` is not yet run on the committed record. The check of R11 on the Ubuntu machine is
  not done and is left to the human. The status is `in-progress`
- 2026-12-06T17:00:29Z [OpenCode, openai/gpt-6.1-sol] as the reviewer, performed a full implementation review of
  `0036-screen-access-before-login` at `f06e092cf227cefc2773d08baac4d75daf5f97ac` against merge base `ba66776` with
  `origin/master`. Returned no findings on spec conformance, plan fidelity or code quality. The five project commands,
  an uncached end-to-end run and the committed change check passed. The Ubuntu boot check of R11 and the historical
  test-first execution could not be independently verified. The full review is saved in
  `.reviews/0036-screen-access-before-login/review-round-1-f06e092.md`. The status remains `in-progress`
- 2026-12-07T12:47:30Z [Claude Code, anthropic/claude-opus-5-5] logged the check of R11 that the human made on the
  Ubuntu machine. `71-sensordeck-local.rules` was removed, the group `sensordeck` created with the user in it, the
  group rule file of the branch installed beside `70-sensordeck.rules`, lingering on, and the machine rebooted on
  2026-12-07. The greeter's session began at 12:33:48 local time and the user's at 12:35:14. The service started at
  12:33:48, found the screen hung at boot at 12:33:53, restarted it at string descriptor 12 and recovered it at
  12:33:55, and uploaded the theme at 12:34:15, all before the login, with no permission error in the log of the boot
  and no restart of the service. The hang recovery was exercised. The screen's hidraw node, the two hidraw nodes of the
  Commander Core XT and the screen's USB device node were `root:sensordeck` with mode `0660`, and the process of `run`
  had the group 988, `sensordeck`. R11 holds. The status is `in-progress`
- 2026-12-07T12:47:39Z [Claude Code, anthropic/claude-opus-5-5] set the unit to `implemented` at the request of the
  human. The review of `f06e092` returned no findings, R11 was checked on the device, and every task of `plan.md` is
  ticked. The status is `implemented`

## Amendments
