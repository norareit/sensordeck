---
kind: task
status: implemented
timestamp: 2026-12-07T01:03:26Z
---

# 0037 Move to AgentRite 9.0.0

## Log

- 2026-12-07T01:03:26Z [human] asked for every AgentRite project to move to 9.0.0, the release that supports OpenCode 2
  only, as the host moves to OpenCode 2
- 2026-12-07T01:03:26Z [Claude Code, anthropic/claude-opus-5-5] as the specifier, wrote this record. A task: the release
  is named and its "Worth knowing when you update" sections say what a project does. The project is on 8.5.0, so the
  move also takes in the sections of 9.0.0. The work is:
    - `npm install --save-dev agentrite@9.0.0`, which moves the devDependency from 8.5.0 to 9.0.0 (with a caret, as now)
      and changes `package-lock.json`
    - `npx agentrite refresh`, committing what it rewrites with the move. In 9.0.0 it also writes the `pre-commit` hook
      in `.git/hooks/`, which is not tracked
    - `npm run check-changes`, after the move
    - A start of the sandbox, which the human runs: the first start after the update builds the image again, now on
      Debian 13. OpenCode 2 in this project's sandbox is logged in to once, at that first start, since each project's
      sandbox keeps its own login
  What the release changes for this project, as read from `agentrite.json`, `sandbox/` and `changes/` before writing:
    - `agentrite.json` names `opencode`, so 9.0.0 needs OpenCode 2 on the host. The host runs OpenCode 2.4.5 since its
      change 0013. `sandbox/compose.project.yml` gives no `OPENCODE_VERSION`, so no version of 1 is refused
    - The host's local model providers stay in OpenCode 1's shape, which 9.0.0 still reads
    - `sandbox/Dockerfile` downloads a pinned Go archive with `curl` and installs no package with apt, so Debian 13
      lacking a package does not concern it. It sets no `ENV PATH`
    - Every role `agentrite.json` names is the kit's own, so no role of the project's own has a name 9.0.0 reserves or a
      `parallelizable` it refuses
    - No unit is `in-progress`, so no review or proposed decline in the old words waits for `npx agentrite complete`
    - From the refresh on, a commit that stages a Markdown file with a line of prose over 120 characters is refused
      until `npx agentrite wrap` has wrapped it
    - `./sandbox.sh <unit>` refuses a unit that is `draft` on the default branch, so this unit is approved before it is
      run in the sandbox
  Not checked: what the refresh of 9.0.0 rewrites here, the image build on Debian 13, and the OpenCode 2 login in the
  sandbox. Status left at `draft` for the human's approval
- 2026-12-07T12:09:29Z [human] asked for the local model server to be available in every project, `"modelServer": true`,
  and for every project to support every harness of the kit, adding Codex, `codex`, Junie, `junie`, and Antigravity CLI,
  `agy`, to `harnesses`, as part of this move
- 2026-12-07T12:09:29Z [Claude Code, anthropic/claude-opus-5-5] as the specifier, widened the work to the request.
  agentrite-gui took in Junie and Antigravity CLI the same way in its unit 0001. The work gains:
    - `"modelServer": false` in `agentrite.json` becomes `true`
    - `harnesses` in `agentrite.json` becomes `["claude", "opencode", "codex", "junie", "agy"]`, the five harnesses
      9.0.0 knows, and `npx agentrite init` of 9.0.0 writes the `.codex/config.toml`, `.junie/AGENTS.md` and
      `.agents/AGENTS.md` that go with them. The refresh writes the role wrappers in `.codex/agents/`, `.junie/agents/`
      and `.agents/agents/`. None of `.codex/`, `.junie/` and `.agents/` exists here yet
    - `.codex/agents/`, `.junie/agents/` and `.agents/agents/` added to the list of wrapper directories in `AGENTS.md`,
      after `.opencode/agents/` on line 23
  What this changes for the project, as read from `agentrite.json`, `AGENTS.md`, the kit's `SETUP.md` and `SANDBOX.md`
  of 9.0.0 and the host before writing:
    - Each start admits the local model server at `host.docker.internal:11434`, and gives OpenCode in the sandbox the
      host's local providers: `llamacpp`, from `~/.config/opencode/opencode.jsonc`, in OpenCode 1's shape. The server
      listens on `0.0.0.0:11434`. The container reaches the server's whole API, as any program on the host does
    - Codex is logged in once per log directory, with `codex login --device-auth` in the sandbox for a ChatGPT account,
      which the human runs. On the host, Codex reads `.codex/config.toml` and `.codex/agents/` only once the developer
      has marked the project trusted in Codex; in the sandbox it is trusted for every run. The host has Codex 0.167.0
    - Junie is given the token of `~/.config/agentrite/junie-token`, which exists with mode 600, at each start, so there
      is no login in the sandbox. A run of Junie rings no bell
    - Antigravity CLI is logged in once per log directory, with `./sandbox.sh --in-place agy`, which the human runs. Its
      telemetry is turned off in the account, with `/config` in an interactive `agy`
    - The image holds the harnesses `harnesses` names, so the first start after the move also installs Codex, Junie and
      Antigravity CLI
    - Every role `agentrite.json` names is the kit's own, so none has a name 9.0.0 reserves for an agent of Codex, Junie
      or Antigravity CLI
  Not checked: whether the host's firewall lets the networks Compose makes reach port 11434, and a run of Codex, Junie
  or Antigravity CLI, on the host or in the sandbox. Status left at `draft` for the human's approval
- 2026-12-07T12:38:33Z [human] asked for the review-merger to be added to the project's roles as part of this move,
  since the update does not add it to an existing project by itself
- 2026-12-07T12:38:33Z [Claude Code, anthropic/claude-opus-5-5] as the specifier, widened the work to the request. The
  work gains:
    - `roles` in `agentrite.json` gains `"review-merger": "node_modules/agentrite/roles/review-merger.md"` after the
      four, as "Updating a project to a newer kit" of the kit's `SETUP.md` gives it. `roles` holds only the kit's four
      now
    - The refresh, after that line, writes the review-merger's wrapper for each of the five harnesses, in
      `.claude/agents/`, `.opencode/agents/`, `.codex/agents/`, `.junie/agents/` and `.agents/agents/`, committed with
      the move
  The review-merger merges the reviews of several reviewers into one. No command requires it, and `AGENTS.md` holds no
  list of roles, so nothing else changes. Not checked: a run of the review-merger. Status left at `draft` for the
  human's approval
- 2026-12-07T16:05:15Z [human] approved the record. The status is `approved`
- 2026-12-07T16:05:39Z [Claude Code, anthropic/claude-sonnet-5-5] as the implementer, began the work. The status is
  `in-progress`
- 2026-12-07T16:07:08Z [Claude Code, anthropic/claude-sonnet-5-5] as the implementer, did the work of the record on
  `6afc66a`. `npm install --save-dev agentrite@9.0.0`; `agentrite.json` names the five harnesses, `"modelServer": true`
  and the review-merger; `npx agentrite init` wrote the wrappers of the new harnesses, the review-merger's for all five,
  `.codex/config.toml`, `.junie/AGENTS.md`, `.agents/AGENTS.md` and the `pre-commit` hook; `npx agentrite refresh` then
  rewrote `.agentrite/instructions.md` and reported the rest up to date; `AGENTS.md` lists the three new wrapper
  directories. `npx agentrite wrap` also rewrapped one line of the end-to-end paragraph of `AGENTS.md` that was over 120
  characters. On `6afc66a`, on the host, `go test ./...`, `go vet ./...`, `gofmt -l .`, the Windows build and the
  Windows vet succeeded with no finding, and `npm run check-changes` exited 0. Not checked: a start of the sandbox,
  which is the human's, with the image build on Debian 13 and the logins of OpenCode 2, Codex and Antigravity CLI;
  whether the host firewall lets the container reach port 11434; a run of any new harness or of the review-merger.
  Noticed and left as they are: `AGENTS.md` still says four roles, as the template of 9.0.0 does, while
  `.agentrite/instructions.md` now names five; the introduction of `AGENTS.md` still calls every role file required
  reading, which the template of 9.0.0 no longer does; a comment in `sandbox/Dockerfile` speaks of Debian bookworm,
  while the image is now built on Debian 13
- 2026-12-07T16:08:40Z [Claude Code, anthropic/claude-sonnet-5-5] as the implementer, fixed, as the human asked, the
  three points the entry of the implementation left as they were, on `b88b2d1`: `AGENTS.md` says five roles; its
  introduction requires `process.md` and the standards before any change and the file of a role when the role is taken
  on, as the template of 9.0.0 does; and the comment in `sandbox/Dockerfile` names Debian 13, whose `golang-defaults` in
  the `trixie` suite is 1.24 according to sources.debian.org, below the 1.27 of `go.mod`. On `b88b2d1`, on the host,
  `go test ./...`, `go vet ./...`, `gofmt -l .`, the Windows build and the Windows vet succeeded with no finding, and
  `npm run check-changes` exited 0. The image was not built
- 2026-12-07T16:15:40Z [Junie, google/gemini-4-neon] as the reviewer, reviewed the unit at `a4c94ae` in full. Returned
  no findings. Blocking findings: none. The findings are in
  `.reviews/0037-move-to-agentrite-9-0-0/review-2026-12-07T161436Z-google-gemini-4-neon.md`. Did not verify starting the
  sandbox, building the Debian 13 image, logging into OpenCode 2, Codex and Antigravity CLI, host firewall access to
  port 11434, or running the new harnesses or the review-merger
- 2026-12-07T16:28:44Z [Claude Code, anthropic/claude-sonnet-5-5] as the implementer, noted that the human started the
  sandbox on this branch and logged in, and that a request from it to `host.docker.internal:11434` timed out. The
  entrypoint logged the local model server as allowed, the server listens on `0.0.0.0:11434`, and the network of this
  project is `192.168.16.0/20`, outside the `172.16.0.0/12` of the rule the kit's `SANDBOX.md` gives, while that of the
  AgentRite repository, where the human reaches local models, is `172.25.0.0/16`. The likely cause is that the host
  firewall has no rule for this network. The firewall rules were not read, which needs root
- 2026-12-07T16:31:46Z [Claude Code, anthropic/claude-sonnet-5-5] as the implementer, requested `/v1/models` of the
  local model server from a throwaway container on each of three sandbox networks, without the firewall of the sandbox.
  The request timed out on the networks of this project and of `ritenoar-site`, `192.168.16.0/20` and `192.168.32.0/20`,
  and answered 200 on that of the AgentRite repository, `172.25.0.0/16`, and `/var/log/ufw.log` holds blocks of the port
  from the first two. So the block is in the host firewall, outside this project's files
- 2026-12-07T16:37:48Z [Claude Code, anthropic/claude-sonnet-5-5] as the implementer, noted that the human added `ufw`
  rules for port 11434 from `192.168.16.0` to `192.168.255.255`. The request for `/v1/models` from a throwaway container
  then answered 200 on the networks of this project, of `ritenoar-site` and of the AgentRite repository. A prompt to a
  local model from a harness in the sandbox was not tried by the agent
- 2026-12-07T16:39:30Z [human] set the unit to implemented, on the review at `a4c94ae`. The status is `implemented`

## Amendments
