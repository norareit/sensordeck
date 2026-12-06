---
kind: feature
status: draft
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

## Amendments
