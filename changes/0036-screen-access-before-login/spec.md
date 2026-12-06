# An optional udev rule that gives the screen to a group, for the service at boot

## Context

With `loginctl enable-linger`, `sensordeck.service` starts at boot, before anyone logs in. `udev/70-sensordeck.rules`
grants access only through `TAG+="uaccess"`, to the user of the active local session, which at boot is the display
manager's greeter. Until the user logs in, the USB device node of the screen is `root:root 0660` with no ACL, so `run`
cannot restart a hung screen and fails with `open /dev/bus/usb/001/005: permission denied`. The service is restarted
every 10 seconds until the login. The README states this limitation at the end of "Running as a service", "Linux",
and gives no way around it.

### What was seen on a real machine

On Ubuntu 26.04 with GNOME, on 2026-12-05 and 2026-12-06, a local rule file `/etc/udev/rules.d/71-sensordeck-local.rules`
held the three rules of `70-sensordeck.rules` with `GROUP="plugdev", MODE="0660"` in place of `MODE="0660",
TAG+="uaccess"`. It was applied with `udevadm control --reload-rules` and
`udevadm trigger --action=change --subsystem-match=usb --subsystem-match=hidraw`, and the user was a member of
`plugdev`. At the boot test of 2026-12-06 the service started at 16:03:20 local time and restarted the hung screen at
16:03:27 with no permission error, 52 minutes before the login. `70-sensordeck.rules` was installed as well, unchanged,
and the two files applied side by side.

This unit ships that rule with the group `sensordeck` in place of `plugdev`. Only the name of the group differs from
what was seen to work.

"The group rule file" below is `udev/71-sensordeck-group.rules`. "The uaccess rule file" is `udev/70-sensordeck.rules`.

## Requirements

- R1: The repository holds the group rule file. It has exactly three rules, one for each device of the uaccess rule
  file and in the same order, matched as there:
    - `SUBSYSTEM=="hidraw", ATTRS{idVendor}=="0483", ATTRS{idProduct}=="0065", GROUP="sensordeck", MODE="0660"`
    - `SUBSYSTEM=="hidraw", ATTRS{idVendor}=="1b1c", ATTRS{idProduct}=="0c2a", GROUP="sensordeck", MODE="0660"`
    - `SUBSYSTEM=="usb", ENV{DEVTYPE}=="usb_device", ATTR{idVendor}=="0483", ATTR{idProduct}=="0065", GROUP="sensordeck", MODE="0660"`
- R2: No line of the group rule file holds `uaccess`, `0666`, `power/control` or `power/autosuspend_delay_ms`
- R3: The comments of the group rule file say that it is optional, that it is installed beside the uaccess rule file and
  not in its place, that it gives the three devices to every member of the group `sensordeck`, and that the group must
  exist for it to have effect
- R4: The uaccess rule file is unchanged
- R5: The release archive holds the group rule file at `udev/71-sensordeck-group.rules`, beside the uaccess rule file,
  and the release test checks it
- R6: A unit test reads the group rule file and fails when R1 or R2 does not hold, checking the rules whole as the test
  of the uaccess rule file does
- R7: The README's "Linux: access to the screen" names the group rule file, says in one or two sentences what it is for
  (access to the screen with no local session, as for the service at boot with lingering), and links to the place in
  "Running as a service", "Linux" that tells how to install it
- R8: In "Running as a service", "Linux", the sentence that the service at boot cannot open the screen until the user
  logs in is replaced by:
    - that the uaccess rule alone gives the screen only after the login, and the group rule file gives it at boot
    - the install steps, in this order: create the group with `sudo groupadd --system sensordeck`, add the user with
      `sudo usermod -aG sensordeck <user>`, copy the group rule file to `/etc/udev/rules.d/`, then reboot
    - that the reboot is needed because the service has the new group from the next start of the user's systemd
      instance, which with lingering is the next boot, and not from a new login, because lingering keeps that instance
      running across logins
    - no `udevadm` command
    - the trade-off: every member of the group `sensordeck` has the screen and the Commander Core XT, and not only the
      person at the seat, and the uaccess rule stays installed for the session's user
- R9: The README's paragraph on the files of the release archive names the group rule file
- R10: The suite of the project passes: the five commands of `AGENTS.md`, end-to-end tests included
- R11: Before the unit is set to `implemented`, the human has checked it on the Ubuntu machine and the outcome is in
  `record.md`. The check removes `/etc/udev/rules.d/71-sensordeck-local.rules` first, follows the steps of R8 with the
  group rule file of the branch, with lingering on and `70-sensordeck.rules` installed, and reboots. Before the user
  logs in, the log of the service shows that it opened the screen, and, when the screen hung at boot, that `run`
  restarted it with no permission error

## Decisions

- D1: **A second, optional file, not a change to the uaccess rule file.** Adding `GROUP=` to the uaccess rule file
  would widen access on every install, for a need only users of lingering have, and would tie the default rule to a
  group that must be created first. The default stays as it is, and the person who wants access before the login takes
  it knowingly.
- D2: **The group is `sensordeck`, which the README has the user create.** The request named `plugdev`, as seen on the
  machine, and the human chose a dedicated group instead. `plugdev` exists on Debian and Ubuntu only, and every member
  of it, often each desktop user, would gain the screen. A dedicated group exists only where it is created and holds
  only those added on purpose. The cost is one more install step, `groupadd`. A rule whose group does not exist leaves
  the node as it was, with an error in the log of udev, so a missed step changes nothing that worked before.
- D3: **The file is named `71-sensordeck-group.rules`.** The human chose a name that says what the file does over one
  that names the use case (`71-sensordeck-linger.rules` was proposed), since access through a group serves more than
  lingering. `71` sorts it after the uaccess rule file; the file sets no tag, so its place relative to
  `73-seat-late.rules` does not matter.
- D4: **The group takes effect at the next boot, not at a new login.** The request said a re-login after `usermod`.
  With lingering the user's systemd instance, and the service it runs, outlives the login, so it keeps the groups it
  had at its start. The README says so rather than promising a re-login that would not work.
- D5: **The install ends with a reboot, and the README names no `udevadm` command.** The reboot is needed anyway for
  the service to have the group (D4), and udev applies the rule at boot, so one step does both. The command seen
  working on the machine, `udevadm trigger --action=change --subsystem-match=usb --subsystem-match=hidraw`, replays
  the events of every USB and hidraw device, as the two filters match either subsystem, and it needs a reload of the
  rules before it. A trigger narrowed to the screen's nodes was rejected too: it adds commands and spares no reboot.
  This keeps D4 of unit `0003-linux-transport-and-command-line`, under which the README tells the reader to replug
  and not to run `udevadm trigger`.
- D6: **The boot behaviour is checked on the device by the human (R11).** The suite's fake screen exercises neither
  udev nor a lingering user manager, and the boot test of 2026-12-06 used `plugdev` and a local file, not the shipped
  file and the group `sensordeck`. The old local rule is removed first, so that access through `plugdev` cannot pass
  the check in place of the shipped file.

## Non-goals

- `sensordeck service install` does not set up lingering, the group or the rule. Each stays the person's choice
- No change to the messages of `run` or of the other commands about permissions
- No rule for Windows, which needs none
- No check of the group rule file on a distribution other than Ubuntu; it uses only what udev offers everywhere

## Beyond the request

1. Declined by the human. A `udevadm verify` of both rule files in the suite. It would catch a syntax error that the whole-line test cannot,
   at the cost of a test that needs `udevadm` on the machine that runs it and is skipped elsewhere. Without it, a
   syntax error shows on a user's machine as a rule with no effect, which the whole-line test makes unlikely since the
   lines are fixed.
