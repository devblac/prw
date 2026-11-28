# Development Tasks

This file tracks the project's development status and planned work. It's a living document—tasks move between sections as work progresses.

## Done

- ✅ Project structure and Go module initialization
- ✅ Core internal packages implemented:
  - `internal/config` - configuration management and persistence
  - `internal/github` - GitHub API client with PR and status fetching
  - `internal/watcher` - polling loop and state change detection
  - `internal/notify` - console and webhook notifications
  - `internal/version` - version string handling
- ✅ CLI commands with Cobra:
  - `prw watch` - add PRs to watch list
  - `prw list` - show watched PRs
  - `prw unwatch` - remove PRs from watch list
  - `prw run` - start the watcher loop
  - `prw config` - manage configuration (show/set/unset)
  - `prw version` - display version info
- ✅ Comprehensive unit tests for all internal packages
- ✅ Makefile with build, test, coverage, and lint targets
- ✅ GitHub Actions CI workflow
- ✅ Documentation:
  - README with installation, quickstart, and usage
  - CONTRIBUTING guide
  - SECURITY policy
  - This tasks file
- ✅ Phase 1 improvements:
  - `prw list --json` machine-friendly output
  - PR title fetching and display in lists/notifications
  - Notification filters via `--on` flag and config
- ✅ Release workflow and cross-platform binaries
- ✅ CHANGELOG maintenance
- ✅ Issue and PR templates

## Roadmap (prioritized by importance and ROI)

Legend — Impact: 1–5 · Effort: S (≤½ day), M (1–2 days), L (3+ days) · ROI = impact relative to effort.

### Phase 0 — Make the core promise work (blocking)

| # | Task | Why | Impact | Effort | ROI |
|---|------|-----|--------|--------|-----|
| 1 | **Check Runs support** (GitHub Actions) — aggregate `/check-runs` + legacy `/status`, include failed check names in notifications | Actions-only repos report `pending` forever via `/status`; prw never notifies | 5 | S | ★★★★★ |
| 2 | **Slack/Discord webhook formats** — detect by URL, send `text` / `content` payloads; keep raw JSON as `generic` | Slack/Discord reject the current payload with 400 | 5 | S | ★★★★★ |
| 3 | **Fix Windows native toast + injection-safe escaping** (pass data via env vars, not string interpolation) | Current PowerShell script is syntactically broken; PR titles are attacker-controlled | 4 | S | ★★★★ |
| 4 | **Reload config each tick / atomic writes** — `prw watch` while `prw run` is running must not be lost | Running watcher overwrites the file with stale in-memory state | 4 | S | ★★★★ |
| 5 | **Auto-remove merged/closed PRs** (+ notify "merged") | Watch list grows forever, wastes API quota | 3 | S | ★★★★ |
| 6 | **Robustness quick wins** — webhook HTTP timeout, `MultiNotifier` continues on error, fix README version URLs | Silent hangs / lost notifications | 3 | S | ★★★★ |
| 7 | **Live integration smoke test** against a public repo (unauthenticated, CI nightly) | Mocked tests hid the Check Runs bug | 3 | S | ★★★ |

### Phase 1 — Differentiate from `gh pr checks --watch`

| # | Task | Why | Impact | Effort | ROI |
|---|------|-----|--------|--------|-----|
| 8 | **`gh` extension distribution** (`gh prw`, reuse `gh auth token`) | Zero-setup auth + discoverability in the gh extension catalog | 5 | M | ★★★★ |
| 9 | **API efficiency** — ETag/conditional requests (304s are free), rate-limit awareness + backoff | Current design exceeds 5k req/h at ~14 PRs | 4 | M | ★★★ |
| 10 | **Auto-watch "my open PRs"** (`prw watch --mine`, `--review-requested`) | Removes manual URL copy-paste — main friction | 4 | M | ★★★ |
| 11 | **Review & mergeability events** — approved, changes requested, conflicts, ready-to-merge | Covers the full PR lifecycle, not just CI | 4 | M | ★★★ |
| 12 | **`prw checks <PR>`** — table of individual check runs with links | Actionable debugging view | 3 | S | ★★★ |

### Phase 2 — AI-agent angle and team features

| # | Task | Why | Impact | Effort | ROI |
|---|------|-----|--------|--------|-----|
| 13 | **`prw wait <PR>`** — block until CI settles, exit code 0/1, print failed checks (+ `--json`) | Scriptable; ideal for coding agents and pipelines | 4 | S | ★★★★ |
| 14 | **MCP server** (`prw mcp`: `wait_for_ci`, `get_failed_checks`, `list_watched`) | Agents opening PRs need to wait on CI and read failures | 4 | M | ★★★ |
| 15 | **Failed job log excerpt** (Actions job logs tail) | Agents/devs fix without opening the browser | 3 | M | ★★ |
| 16 | Flakiness detection + status history | Team value, depends on #1 | 3 | L | ★★ |
| 17 | Homebrew/Scoop packaging, secure token storage (OS keychain) | Adoption & security polish | 2 | M | ★★ |

### Deprioritized (low ROI for now)

- TUI dashboard (`prw ui`), notification plugin system, Prometheus metrics, config format choice, GitHub App/webhook mode.

## In Progress

- ✅ #1 Check Runs support — done (verified live against `devblac/prw`: legacy `pending`/0 statuses + 2 check runs → `success`)
- ✅ #2 Slack/Discord webhook formats — done (`webhook_format` config, auto-detected from URL; also covers the webhook timeout part of #6)
- ✅ #3 Windows toast + injection-safe escaping — done (verified on Windows: old script fails to parse; new script runs and a hostile title executes nothing)
- ✅ #4 Reload config each tick / atomic writes — done (locked read-modify-write via `config.Update`; watcher persists only PR state; test suite no longer clobbers the real config)
- ✅ #5 Auto-remove merged/closed PRs — done (verified live against devblac/prw#5: state=closed, merged=true); notifies once, always regardless of --on, then drops the PR via config.RemovePRs
- ✅ #6 Robustness quick wins — done (MultiNotifier no longer stops at the first failure; README install snippet resolves the real latest release instead of a hardcoded v0.2.0, verified against the actual v0.3.0 asset). Webhook timeout/error-body part was already covered by #2.
- ✅ #7 Live integration smoke test — done (`internal/github/integration_test.go`, nightly `integration.yml`, `make integration`; verified the old /status-only logic fails it). **Phase 0 complete.**
- 🟡 #8 `gh` extension distribution — code part done (token from `GH_TOKEN` / `gh auth token`, tested with a fake gh binary and end-to-end). Remaining: publishing as `gh-prw` needs a repo named `gh-prw` (new repo or rename) + precompiled release assets named `gh-prw-<os>-<arch>` — owner decision.
- ✅ #13 `prw wait <PR>` — done (exit codes 0/1/2/3/130, fail-fast, follows new pushes, retries transient errors, `--json`; verified live against devblac/prw#5 and real process exit codes)
- ✅ #9 API efficiency — done (ETag/If-None-Match cache; measured live: 15 steady-state requests = 0 quota; rate-limit detection + pause in `run`, wait-for-reset in `wait`). GraphQL batching not needed for now.
- ✅ #14 MCP server — done (`prw mcp`: 5 tools, progress + cancellation, protocol 2025-06-18/2025-03-26/2024-11-05; verified end-to-end over stdio against the real API with the token from `gh auth token`). Not yet tried inside a real MCP client.
- ✅ #10 `prw watch --mine` / `--review-requested` — done (search-backed subscriptions refreshed every 5 min by `prw run`; verified live: 18 open PRs across 7 repos found, CI checked, cleanly removed by `unwatch --mine`)
- 🆕 #18 **Report "no CI" instead of `pending` forever** (found while testing #10: 14 of 18 real PRs have zero checks — repos without CI, or stacked PRs whose base isn't `main`). Today `prw wait` / `wait_for_ci` would wait until the timeout on them. Needs a grace period after the last push (CI takes a moment to register checks) before concluding "no CI". Impact 4, effort S–M.
- ✅ #18 `no_ci` state — done (0 checks + PR not updated for 3 min → `no_ci`; `prw wait` exits 4; no notification; verified live: 11 real PRs went from `pending` to `no_ci`, `prw wait` on one returns in 2s instead of the 30-min timeout)
- ✅ Codex review feedback on #6, #7, #13–#17 — done in `fix/codex-review`: superseded check runs (verified live on zephyrproject-rtos/zephyr#105183: was `failure`, now `success`), head re-check in `prw wait`, context propagation into every API request, closed review-request PRs keep their notification, no `no_ci` flapping, ETag cache eviction, GovSlack.
- ✅ #11 Review & mergeability events — done (approved / changes_requested / conflict / ready; verified live: devblac/prw#12 `ready`, cli/cli#14727 `blocked`, a simulated blocked → ready notified once and ready → blocked stayed silent)
- ✅ Codex follow-ups on #18/#19 — failed head re-check no longer accepted as "unchanged"; review-request PRs only dropped when proven withdrawn (open or 404), never on a cancelled or failed lookup; all review pages read.
- ✅ #12 `prw checks <PR>` — done (buckets fail/cancel/pending/pass/neutral/skipping, durations, links, `--json`, exit 8 while running; verified live on devblac/docker-lint#5, zephyrproject-rtos/zephyr#105183 — 35 checks, superseded run hidden — and devblac/prw#13)
- ✅ #15 Failed job log excerpt — done (`--logs` on `checks`/`wait`, MCP `get_failed_logs`; parser tested on a real staticcheck failure log; verified live on cloudposse/atmos#3476, #3422 and #2199 — a commit status — and over MCP stdio)
- ✅ #16 Flakiness detection — done as `prw flaky` + MCP `get_flaky_checks` (failed-then-passed across attempts of the same run; verified live: grafana/grafana 4 flaky jobs in 300 runs, hashicorp/terraform "Unit Tests"; parallel fetching cut grafana from 24s to 9s). The "status history" half was dropped: low value for its cost.
- 🚀 v0.4.0 released with everything above (PRs #6–#22).
- 🆕 Bitbucket Cloud support (requested by the owner, who uses Bitbucket at work). Phase 1 done: PR identity carries the host; a Bitbucket client maps PRs, build statuses (Pipelines, Jenkins), participants and merge checks onto the existing types, so run / wait / checks / list / broadcast / MCP work unchanged; per-host rate-limit pauses; ≥60s between checks of a Bitbucket PR (1,000 req/h limit). Verified live on public atlassian/atlassian-connect-express PRs. Next: auto-watch (`--mine` / `--review-requested`) on Bitbucket, Pipelines step logs for `--logs`, then GitHub Enterprise (#2) on the same host abstraction.
- ✅ `prw dashboard` (owner's use case: ~25 repos × dev/rc/master cherry-picks at work) — live table grouped by task across GitHub + Bitbucket, smart CI re-reads. Bitbucket discovery endpoints verified live anonymously (workspace user PRs, merged since, recent repos, reviewer filter); `/user` and `/user/workspaces` still need a check with the owner's token. Verified live on the owner's GitHub PRs.
- 🚀 v0.5.0 released with Bitbucket Cloud and `prw dashboard` (PRs #24–#25).
- ✅ #2 GitHub Enterprise — as a third host rather than replacing github.com (one `github_enterprise_url`; API `/api/v3`, or `api.<sub>.ghe.com`; token from config, GH_ENTERPRISE_TOKEN or `gh auth token --hostname`). Routing tested against a fake server; not tried on a real instance.
- ✅ Bitbucket Pipelines logs for `--logs` / MCP `get_failed_logs` (RunLogReader on the Bitbucket client: steps by build number, log by pipeline + step UUID). Verified live anonymously up to the log download (needs the pipeline scope; the timeout reason is shown instead); the log parser is tested on a constructed log, to check against a real one with the owner's token.
- ✅ Bitbucket auto-watch (`--mine` / `--review-requested`): per-host finders, review scan every 15 min skipping PRs already reviewed, check interval scaled to the number of Bitbucket PRs (600 req/h budget). Verified live with a public Bitbucket user + the owner's GitHub account in one watch list.
- ✅ Codex review follow-ups on #26–#29 (#31): Bitbucket statuses with the same name kept apart, merged PRs in the dashboard age out and are filtered by merge time, CI keeps refreshing next to a failure, closed review PRs not re-added between scans.
- 🚀 v0.6.0 released with GitHub Enterprise, Bitbucket auto-watch and Pipelines logs (PRs #27–#31).
- Next: #17 packaging (Homebrew/Scoop) + keychain token storage, #8 `gh` extension publishing — both need owner decisions

## Planned

See the roadmap above.

## Won't Do (For Now)

These are explicitly out of scope for the initial version:

- Backend server component - keeping it CLI-only
- Database dependency - JSON file is sufficient
- Complex filtering DSL - simple is better
- Multi-user support - single-user CLI tool
- Web UI - terminal-first approach

---

## Notes

- Keep features focused on the core use case: knowing when PRs change status
- Resist feature creep; every addition adds maintenance burden
- Prioritize reliability and usability over feature count
- Community feedback will shape the roadmap

Last updated: 2026-09-13
