# pre-github

A proxy in front of GitHub: it accepts requests in the shape of GitHub's API, keeps pull requests and issues, and is meant to sync them to GitHub later, run CI, and provide a merge queue. Open source (MIT). Documents in the repository and code comments are written in English; `documents/DIRECTION.md` follows a fixed template and is in Japanese, as are pull requests and issues.

Two implementations live side by side:

- **Go + gqlgen** (`cmd/`, `server/`, `graph/`, `scenario/`): where all new work goes. It only answers a health query so far
- **TypeScript** (`src/`, `migrations/`, `test/`, `e2e/`; Hono on Cloudflare Workers, D1): the preview pages and the REST API that work today. It is kept unchanged and each part is removed after the same feature works in Go. The order is in `documents/DIRECTION.md`

## Documents

- `documents/DIRECTION.md`: why this exists, how success is judged, and the MVP feature list. Questions it does not answer are decided by the agent, except those "Working rules" says to ask about first, and recorded in its "決めたこと" table
- `documents/PROJECT.md`: requirements and constraints. Update it in the same change that alters a design decision

## Verification

Building, testing, and opening a browser happen on an external machine, not on the development machine, to keep the development machine's load down.

### Go

- The deciding result is the `Go` workflow (`.github/workflows/go.yml`), which runs on every push to any branch. A change is verified when that run succeeds for the head commit of the pull request
- The commands, all from the repository root: `go test ./...` → `go vet ./...` → `gofmt -l .` (prints nothing) → `go mod tidy -diff` (prints nothing) → `go generate ./...` (leaves no diff)
- In a Claude Code cloud session, run `bash scripts/setup-cloud-session.sh` before the first Go command. It downloads the modules and builds gqlgen. Then run the commands above in the session while working, and still wait for the workflow
- On the development machine, do not run commands that compile Go (`go test`, `go build`, `go vet`, `go run`, `go generate`). `gofmt` and `go get` are fine. To regenerate from there, push the schema change: the workflow fails and uploads the generated files as the `gqlgen-output` artifact (`gh run download <run ID> -n gqlgen-output -D ./tmp/gqlgen-output`), which you copy over the checkout and commit. The artifact also holds the resolver files as pushed, so commit your later edits first and read `git diff` before committing the copy
- Tests are short end-to-end scenarios that cover the behaviour exhaustively, run by the standard `go test` alone, without generated mocks. How to write them: `.claude/rules/testing.md`

### TypeScript

- pre-github is a public repository, so the external machine is GitHub Actions (`.github/workflows/ci.yml`; free for public repositories). simtunnel is for iOS / macOS apps and does not apply. If the repository ever becomes private, use a Devin session (devin-macos-e2e skill) instead of GitHub Actions
- Do not run on the development machine: `npm ci` / `npm install` (without `--package-lock-only`), `wrangler dev`, `wrangler deploy`, the unit tests, Playwright, or a local browser (agent-browser without `--cdp`). Editing files, `git`, `gh`, and `npm install --package-lock-only` (resolves dependencies without installing or building) are fine
- Push the branch and open a PR; CI runs per PR. For a branch without a PR: `gh workflow run ci.yml --ref <branch>`
- The CI steps are the verification commands: `npm ci` → `npm run lint` → `npm run format:check` → `npm run typecheck` → `npm test` → `bash scripts/test/test-preview-scripts.sh` → `npm run build` (`wrangler deploy --dry-run`) → `npm run test:e2e`
- `make` with no arguments runs the same checks after `npm ci` and `npx playwright install --with-deps chromium` (the `verify` target in `Makefile`, which is also the default target). Use it only on a machine where running them is allowed, such as the external machine above
- Wait for and read the result: `gh pr checks <PR> --watch`. Failures: `gh run view <run ID> --log-failed`. In a cloud session, use the commands of the `fix-ci` skill instead ("Cloud sessions")
- Looking at pages: the `e2e` job uploads Playwright's output (including screenshots) as the `e2e-screenshots` artifact. Fetch it with `gh run download <run ID> -n e2e-screenshots -D ./tmp/e2e-screenshots-<run ID>` and Read the PNG files
- When adding page behaviour, drive that page in an E2E test under `e2e/tests/` and save a screenshot with `testInfo.outputPath(...)`. That screenshot is the evidence of the change
- Unit tests run inside the Workers runtime (`@cloudflare/vitest-plugin`) against a local D1 with the migrations in `migrations/` applied. E2E starts `wrangler dev` on the runner with a local D1
- To operate a page by hand instead of through a test, use the `webtunnel` skill, which drives Chromium on a GitHub Actions runner. Start a session with `WEBTUNNEL_REPO=bannzai/pre-github`; the runner applies the migrations to a local D1 and starts `wrangler dev` (`.github/workflows/browser-session.yml`). This repository is public, so the recording and screenshots of the session are public artifacts: never send a real PR body or a real secret to that session
- Deploying bannzai's own instance is `.github/workflows/deploy.yml`, run by hand (`workflow_dispatch`) only. Merging to `main` does not deploy

## Cloud sessions

Facts about Claude Code cloud sessions that the scripts and skills here rely on. Source: https://code.claude.com/docs/en/cloud-environments (read 2026-12-27; not tried in a session of this repository).

- Go is preinstalled, and `proxy.golang.org` and `sum.golang.org`, where modules and newer Go versions come from (https://go.dev/doc/toolchain), are on the default network allowlist
- `gh` is preinstalled, and `gh api` works for the attached repository without a token of your own. Requests to GitHub's GraphQL endpoint are rejected, which includes `gh pr` and `gh issue`
- Unverified: downloading the log of a CI job. The REST API answers with a redirect to another host (https://docs.github.com/en/rest/actions/workflow-jobs), and whether the allowlist includes that host was not checked. If it is refused, use the built-in GitHub tools

## Pull requests

- List the implemented tests one by one: the name of each test and the behaviour it checks. The template has a table for it
- Say what was verified and where it ran, and what was not verified
- One pull request does one thing. Leave out changes the issue does not need, and report other defects as separate issues
- Work on a branch, never on `main`. Bring in `main` with a merge, not a rebase, and never force-push

## Working rules

- Finish the change and its verification before reporting completion. Report a failed or skipped check as it is, with its output
- Do not write how an external service, tool, or OS behaves from guesswork. Check its documentation, source, or an actual run, and mark what was not checked as unverified
- Answer a question first, and do not take it as a request to change something
- Ask before what cannot be undone (such as deleting data), before adding an external service or a cost, and when the specification leaves a choice only the owner can make
- Put temporary files in `./tmp` (ignored by git)

## Rules and skills

Everything an agent needs is in this repository, because a cloud session only has the clone.

- `.claude/rules/`: coding conventions for every language (`coding-rules-*.md`), Go (`go.md`), tests (`testing.md`), personal information (`no-personal-info-in-repositories.md`), and the D1 schema of the TypeScript implementation (`d1-database.md`)
- `.claude/skills/`: `read-issue`, `read-pr`, `verify`, `create-pr`, `fix-ci`, `fix-pr-reviews`, `fix-merge-conflicts`

<!-- ai-review-config begin -->
<!--
このブロックは自動生成です。直接編集せず、テンプレートを更新してから再生成してください。
内容は AI コードレビュー時の挙動指示であり、コードベース自体への規約ではありません。
-->

## レビュー時の応答スタイル

- 応答は日本語で行う

## レビュー範囲外

以下は自動レビューで指摘しない (別の検出経路があるため):

- コンパイルエラー・型エラー (ローカル/CI のビルドで検出される)
- Lint/フォーマット違反 (リンター・フォーマッターで検出される)
<!-- ai-review-config end -->
