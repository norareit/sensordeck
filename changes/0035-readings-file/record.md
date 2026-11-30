---
kind: feature
status: in-progress
timestamp: 2026-11-30T16:14:02Z
---

# The readings of run in a file for other programs

## Log

- 2026-11-30T16:14:02Z [Claude Code, anthropic/claude-opus-5-5] as the specifier, wrote the spec from the request of
  the human: `run` writes the readings of each round that reads the sensors to a JSON file, for a panel of the Herdr app
  that shows the tiles of `minimal-dark-probes`. The members of the file follow what `run` has in a round: the mapped
  metrics, their units, the alarm pairs of the config and the rounding the screen is sent. The spec answers three
  points that it lists as open questions for the approval: the place on Windows, the file being on with no key, and no
  writes while the screen is lost. The status is `draft`
- 2026-11-30T16:26:32Z [Claude Code, anthropic/claude-opus-5-5] as the specifier, took item 1 of "Beyond the request"
  into the spec at the request of the human: the key `readings_file` of the config turns the file off. It adds R13 to
  R16, a unit test and an end-to-end test of the key and a sentence of the README, the decisions D16 and D17, and
  changes D6 and open question 2; the requirements that followed are renumbered R17 to R21. The status is `draft`
- 2026-11-30T16:31:02Z [human] approved the spec. The status is `approved`
- 2026-11-30T16:37:16Z [Claude Code, anthropic/claude-opus-5-5] as the planner, wrote the plan against the tree of
  `feature-0035-readings-file`, in seven parts: the harness takes its test, the key `readings_file`, the document of a
  round, the place and the writing of the file, `run` writing it, the end-to-end tests and the README. The spec does
  not name the case of a cache directory that cannot be found on Windows, which happens only when `%LocalAppData%` is
  not defined. The plan reads it as a write that fails under R8, with `<path>` the name R1 gives,
  `%LocalAppData%\sensordeck\readings.json`, and changes no requirement. The status is `approved`
- 2026-11-30T16:37:46Z [Claude Code, anthropic/claude-sonnet-5-5] as the implementer, began the work. The status is `in-progress`

## Amendments
