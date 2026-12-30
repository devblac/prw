# prw

[![CI](https://github.com/devblac/prw/actions/workflows/ci.yml/badge.svg)](https://github.com/devblac/prw/actions/workflows/ci.yml)
[![Go Report](https://github.com/devblac/prw/actions/workflows/report.yml/badge.svg)](https://github.com/devblac/prw/actions/workflows/report.yml)
[![codecov](https://codecov.io/gh/devblac/prw/branch/main/graph/badge.svg)](https://codecov.io/gh/devblac/prw)
[![Go Reference](https://pkg.go.dev/badge/github.com/devblac/prw.svg)](https://pkg.go.dev/github.com/devblac/prw)
[![Release](https://img.shields.io/github/v/release/devblac/prw)](https://github.com/devblac/prw/releases/latest)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

prw watches pull requests and tells you when their CI, reviews or merge state change. It works with GitHub, GitHub Enterprise and Bitbucket Cloud, runs on your machine, and needs nothing beyond a token (or an existing `gh` login).

It also covers the moments around a PR:

| Command | What it does |
|---------|--------------|
| `prw run` | Polls the watch list and notifies on changes (terminal, desktop, Slack, Discord, webhooks) |
| `prw dashboard` | Live table of your PRs across repositories, grouped by task, one column per target branch |
| `prw wait` | Blocks until a PR's CI finishes; the exit code says how it went |
| `prw checks` | Every check of a PR with result, duration and link; `--logs` shows the failed step |
| `prw flaky` | Jobs in a repository that failed and then passed on a re-run of the same commit |
| `prw mcp` | MCP server so coding agents can check and wait for CI |
| `prw broadcast` | Posts the current state of the watch list to Slack or Discord |

## Installation

**Prebuilt binaries** for Linux, macOS (amd64, arm64) and Windows (amd64) are on the [releases page](https://github.com/devblac/prw/releases/latest). On Linux, for example:

```bash
VERSION=$(curl -fsSL https://api.github.com/repos/devblac/prw/releases/latest | grep '"tag_name"' | cut -d'"' -f4)
curl -LO "https://github.com/devblac/prw/releases/download/${VERSION}/prw_${VERSION}_linux_amd64.tar.gz"
tar -xzf "prw_${VERSION}_linux_amd64.tar.gz"
sudo install "prw_${VERSION}_linux_amd64" /usr/local/bin/prw
```

**With Go 1.22 or later:**

```bash
go install github.com/devblac/prw/cmd/prw@latest
```

**From source:** `git clone https://github.com/devblac/prw && cd prw && make build` puts the binary in `bin/prw`.

## Getting started

**1. Authenticate.** If you have run `gh auth login`, there is nothing to do: prw reuses that login. Otherwise create a [personal access token](https://github.com/settings/tokens) and export it:

```bash
export GITHUB_TOKEN=ghp_...
```

A classic token needs the `repo` scope (`public_repo` for public repositories only). A fine-grained token needs read access to Pull requests, Commit statuses and Checks, plus Actions for `--logs`. Tokens are looked up in this order: config file (`prw config set github_token ...`), `GITHUB_TOKEN`, `GH_TOKEN`, `gh auth token`. `prw config show` tells you which one is in use.

**2. Watch some PRs**, by URL or by search:

```bash
prw watch https://github.com/owner/repo/pull/123
prw watch --mine               # all your open PRs
prw watch --review-requested   # open PRs waiting for your review, including your teams'
```

The searches are kept up to date: `prw run` repeats them every 5 minutes, adding new PRs and dropping review requests that were withdrawn. `prw unwatch --mine` turns a search off and removes only the PRs it added.

**3. Run the watcher:**

```bash
prw run                  # poll every 20 seconds until Ctrl+C
prw run --once           # check once and exit
prw run --notify-native  # also show desktop notifications
```

```
🔔 Status Change Detected!
   PR: kubernetes/kubernetes#12345
   Title: Fix controller race condition
   Status: pending → success
   Link: https://github.com/kubernetes/kubernetes/pull/12345
```

Merged and closed PRs get one last notification and are removed from the watch list. `prw list` (or `prw list --json`) shows what is being watched and the last known state of each PR.

## Dashboard

`prw dashboard` (alias `prw top`) finds your PRs on every configured service and shows them in a table that refreshes every minute. It's built for teams that promote changes through several branches, for example by cherry-picking from `dev` to `rc` to `main`.

```
$ prw dashboard --review --merged
prw dashboard · 9 open PR(s) · 14:02:11 · every 1m · Ctrl+C to quit

Your PRs (incl. merged in the last 1d) (11)
TASK       REPO                dev            rc              main|master      UPDATED  TITLE
PROJ-123   acme/billing-api    #12 🟣 merged  #15 ⏳ 3/5 ✓1    —                12m      Add spending limits
           acme/web            #7 🟣 merged   #8 ✅ CI ok ✓2   #9 ❌ CI failed  20m      Add spending limits
PROJ-98    acme/accounts       —              —               #31 ⛔ conflict  12d      Fix login timeout

To review (2)
TASK       REPO                dev            rc              main|master      UPDATED  TITLE
PAY-77     acme/payments       #44 🚀 ready   —               —                3h       Retry webhooks

API requests in the last hour: GitHub 48/h · Bitbucket 214/h
```

- **Rows** are tasks. PRs share a row when their branch or title contains the same issue key (`PROJ-123`), or when their branches differ only by cherry-pick or backport prefixes and suffixes.
- **Columns** are target branches in promotion order: `dev`/`develop`, then `staging`/`qa`/`uat`, then `rc`/`release`, then `main`/`master`/`prod`. Any other target goes in an `other` column.
- **Cells** show the PR number (a link in most terminals) and its most pressing state: failed CI, conflict, changes requested, running CI, CI passed, ready to merge or merged. `✓N` counts approvals.
- `--review` adds PRs waiting for your review, `--merged --since 3d` adds recently merged ones. `--once` prints a single snapshot and `--json` prints the data.

CI is only read again when a PR's head changes, while checks are running, or every 15 minutes, so the dashboard stays well inside Bitbucket's rate limit even with dozens of PRs.

Grouping and column order can be tuned:

```bash
prw config set group_by branch                    # auto (default), issue, branch, title, none
prw config set issue_pattern '[0-9]+-'            # what an issue key looks like
prw config set branch_order dev,qa,uat,main       # your own promotion order
prw config set bitbucket_workspaces acme,acme-labs
```

## Waiting for CI: `prw wait`

`prw wait` blocks until a PR's CI finishes, which makes it useful in scripts and for agents. The PR doesn't need to be on the watch list.

```bash
prw wait https://github.com/owner/repo/pull/123 && ./deploy.sh
prw wait "$PR_URL" --timeout 15m --json
```

| Exit code | Meaning |
|-----------|---------|
| `0` | CI passed, or the PR was merged while waiting |
| `1` | CI failed |
| `2` | Timed out (`--timeout`, default 30m) |
| `3` | Error: bad URL, API error, missing token, or the PR was closed without merging |
| `4` | The PR has no CI |
| `130` | Interrupted |

It exits as soon as one check fails, follows new pushes to the PR, and retries transient errors. With `--json`, stdout holds a single object with the state, the failed checks and their links; progress goes to stderr. `--logs` adds the output of each failed step.

A PR with no checks at all is reported as `no_ci` only after it has gone 3 minutes without an update, because right after a push every PR briefly has zero checks. Exit code `4` keeps `prw wait && deploy` from deploying something no CI looked at.

## Checks and logs: `prw checks`

```
$ prw checks https://github.com/owner/repo/pull/123
owner/repo#123 — Add feature
abc1234 · failure · 1 fail, 1 pending, 3 pass · merge: blocked

❌ fail     Test (ubuntu-latest)  4m02s   https://github.com/owner/repo/actions/runs/…/job/…
⏳ pending  E2E                   1m10s…  https://github.com/owner/repo/actions/runs/…/job/…
✅ pass     Build                 45s     https://github.com/owner/repo/actions/runs/…/job/…
✅ pass     Lint                  21s     https://github.com/owner/repo/actions/runs/…/job/…
✅ pass     ci/jenkins                    https://jenkins.example.com/job/…
```

Check runs and legacy commit statuses are both included, so Jenkins, CircleCI and other systems show up next to GitHub Actions. Runs replaced by a newer run of the same check are left out. Exit codes match `prw wait`, plus `8` while checks are still running.

With `--logs`, prw downloads the log of each failed GitHub Actions job or Bitbucket Pipelines build (up to 5) and prints the end of the step that failed, without timestamps or color codes:

```
── Lint · step: staticcheck ./... ──
   -: internal error in importing "cmp" (cannot decode "cmp", export data version 5 is greater than maximum supported version 4)
   Error: Process completed with exit code 1.
   Full log: https://github.com/owner/repo/actions/runs/…/job/…
```

`--log-lines` sets how many lines to keep (default 40). Other CI systems don't expose logs through the API, so prw prints their link instead.

## Flaky jobs: `prw flaky`

A job that fails and then passes when its workflow is re-run on the same commit is flaky. `prw flaky` looks for that in a repository's recent GitHub Actions runs (300 by default, `--runs` up to 1000):

```
$ prw flaky grafana/grafana
grafana/grafana: scanned 300 workflow run(s) since 2026-10-24, 3 of them re-run.

FLAKED  WORKFLOW            JOB                         LAST SEEN         LATEST FAILED ATTEMPT
1x      Backend Unit Tests  Grafana Enterprise (3/8)    2026-10-24 15:32  https://github.com/grafana/grafana/actions/runs/…/job/…
1x      Integration Tests   Sqlite Enterprise (2/16)    2026-10-24 15:25  https://github.com/grafana/grafana/actions/runs/…/job/…
```

Jobs cancelled because another job failed first are not counted. `--json` is available.

## AI agents: `prw mcp`

`prw mcp` runs a [Model Context Protocol](https://modelcontextprotocol.io) server over stdio, so an agent can wait for CI after pushing and read why it failed.

```bash
claude mcp add prw -- prw mcp
```

For Claude Desktop, Cursor and other clients, add it to the `mcpServers` configuration:

```json
{
  "mcpServers": {
    "prw": { "command": "prw", "args": ["mcp"] }
  }
}
```

| Tool | Purpose |
|------|---------|
| `get_ci_status` | Current state of a PR, check counts and failed checks |
| `wait_for_ci` | Waits for CI to finish (up to an hour), with progress notifications |
| `get_failed_logs` | Output of the step that failed in each failed job |
| `get_flaky_checks` | Known flaky jobs in a repository |
| `list_watched`, `watch_pr`, `unwatch_pr` | Read and edit the watch list |

## Bitbucket Cloud

Bitbucket PR URLs work wherever a PR URL is expected:

```bash
prw watch https://bitbucket.org/acme/api/pull-requests/42
prw checks https://bitbucket.org/acme/api/pull-requests/42 --logs
```

Public repositories need no credentials. For private ones, create an [Atlassian API token](https://id.atlassian.com/manage-profile/security/api-tokens) with read access to repositories and pull requests (and pipelines, for `--logs`):

```bash
prw config set bitbucket_email you@example.com
prw config set bitbucket_token <api-token>
```

`BITBUCKET_EMAIL` and `BITBUCKET_TOKEN` work too. A workspace, project or repository access token can be used on its own as `bitbucket_token`. No GitHub token is needed if you only use Bitbucket.

- CI comes from the commit's build statuses (Pipelines, Jenkins, anything that reports to Bitbucket). Reviews come from participants' approvals and change requests, and the merge state from the PR's merge checks.
- `--mine` searches all your workspaces, or those in `bitbucket_workspaces`. `--review-requested` finds PRs listing you as a reviewer that you haven't approved or requested changes on yet. Bitbucket can only search those per repository, so prw scans repositories active in the last 30 days (up to 60 per workspace) every 15 minutes.
- Bitbucket allows 1,000 requests per hour. prw checks each Bitbucket PR at most once a minute, and less often as the list grows, to stay around 600.
- `prw flaky` is not available for Bitbucket.

## GitHub Enterprise

GitHub Enterprise Server and GHE.com work alongside github.com:

```bash
prw config set github_enterprise_url https://github.acme.com
gh auth login --hostname github.acme.com
prw watch https://github.acme.com/team/api/pull/9
```

The token comes from `github_enterprise_token`, `GH_ENTERPRISE_TOKEN`, `GITHUB_ENTERPRISE_TOKEN` or `gh auth token --hostname <host>`. Your github.com token is never sent to the Enterprise host, and the other way round. Every command except `prw flaky` supports it. One Enterprise instance can be configured at a time.

## Notifications

Changes are always printed to the terminal. Desktop notifications are enabled with `--notify-native` or `prw config set notification_native true` (macOS uses `osascript`, Linux needs `notify-send`, Windows uses PowerShell).

**Webhooks.** Set `webhook_url` and prw posts every change to it. The format follows the URL:

| URL | Payload |
|-----|---------|
| `hooks.slack.com`, `hooks.slack-gov.com` | Slack message |
| `discord.com/api/webhooks` | Discord embed |
| anything else | JSON, shown below |

`prw config set webhook_format slack` forces a format, for example for Mattermost.

```json
{
  "type": "pr_status_change",
  "owner": "kubernetes",
  "repo": "kubernetes",
  "pr_number": 12345,
  "title": "Fix controller race condition",
  "previous_state": "pending",
  "current_state": "failure",
  "sha": "abc123def456",
  "failed_checks": [{ "name": "Unit Tests", "url": "https://github.com/kubernetes/kubernetes/runs/1" }],
  "url": "https://github.com/kubernetes/kubernetes/pull/12345",
  "timestamp": "2025-12-06T10:32:15Z"
}
```

**Reviews and merge state.** Besides CI, prw notifies when a PR is approved, gets changes requested, runs into a merge conflict, or becomes ready to merge after branch protection was blocking it. These use the types `pr_review_change` and `pr_merge_state_change`. Turn them off with `prw config set pr_events false`.

**Filters.** `prw run --on fail` only notifies when something breaks (failed CI, changes requested, conflicts), `--on success` only when it's fixed or ready, and `--on change` (the default) on every change. Persist the choice with `prw config set notification_filter fail`.

**Broadcast.** `prw broadcast` sends the current state of the watch list to a webhook in one message:

```bash
prw broadcast --filter failing --webhook https://hooks.slack.com/services/...
prw broadcast --dry-run
```

## Configuration

Settings live in `~/.prw/config.json` and are managed with `prw config show`, `prw config set <key> <value>` and `prw config unset <key>`.

| Key | Default | Description |
|-----|---------|-------------|
| `poll_interval_seconds` | `20` | How often `prw run` polls |
| `notification_filter` | `change` | `change`, `fail` or `success` |
| `notification_native` | `false` | Desktop notifications |
| `pr_events` | `true` | Review and merge-state notifications |
| `webhook_url` | | Endpoint for notifications |
| `webhook_format` | `auto` | `auto`, `slack`, `discord` or `generic` |
| `github_token` | | GitHub token (prefer `GITHUB_TOKEN` or `gh auth login`) |
| `github_enterprise_url`, `github_enterprise_token` | | GitHub Enterprise instance and its token |
| `bitbucket_email`, `bitbucket_token` | | Bitbucket Cloud credentials |
| `bitbucket_user`, `bitbucket_workspaces` | | Whose PRs to find on Bitbucket, and where |
| `group_by`, `issue_pattern`, `branch_order` | | Dashboard grouping and column order |

`prw config set` never prints token values. See [examples/config.example.json](examples/config.example.json) for a starting point.

## API usage

prw sends conditional requests (ETags), and GitHub doesn't count `304 Not Modified` answers against the rate limit, so polling PRs that haven't changed is free. If a rate limit is hit anyway, `prw run` pauses that service until the limit resets, and `prw wait` waits for the reset instead of failing. Without a token GitHub allows only 60 requests per hour.

## Troubleshooting

- **Missing token:** run `gh auth login` or set `GITHUB_TOKEN`. `prw config show` reports which source was found.
- **Webhook errors:** the error includes the endpoint's response body. `prw broadcast --dry-run` shows what would be sent.
- **No desktop notifications on Windows:** check that Focus Assist is off.

To uninstall, remove the binary and the `~/.prw` directory.

## Development

Go 1.22 or later is required.

```bash
make build        # bin/prw
make test         # unit tests
make lint         # go vet, plus golangci-lint if installed
make coverage
make integration  # tests against the real GitHub API (uses GITHUB_TOKEN if set)
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines and [SECURITY.md](SECURITY.md) to report a vulnerability. Changes are listed in the [CHANGELOG](CHANGELOG.md).

## License

MIT. See [LICENSE](LICENSE).

## Attribution

The original idea behind this project was proposed by [Mariano Gappa](https://github.com/marianogappa). This repository contains my own implementation and evolution of that idea; any mistakes or design decisions in it are mine.
