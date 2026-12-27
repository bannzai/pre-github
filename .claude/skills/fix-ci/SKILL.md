---
name: fix-ci
description: Investigate failing GitHub Actions checks on a branch, fix the cause, and repeat until they pass. Use when CI fails. Example - "/fix-ci"
---

# fix-ci

1. Find the runs of the head commit. These commands use the REST API, so they also work in a Claude Code cloud session ("Cloud sessions" in `AGENTS.md`):

   ```sh
   gh api "repos/bannzai/pre-github/actions/runs?head_sha=$(git rev-parse HEAD)" --jq '.workflow_runs[] | [.id, .name, .status, .conclusion] | @tsv'
   gh api repos/bannzai/pre-github/actions/runs/<run id>/jobs --jq '.jobs[] | select(.conclusion == "failure") | [.id, .name] | @tsv'
   gh api repos/bannzai/pre-github/actions/jobs/<job id>/logs
   ```

2. Read the log of the failed step and find the cause in the code. State it in one sentence, with the log line that shows it, before changing anything.
3. Make the smallest change that removes the cause. Do not skip, weaken, or delete a check to make it pass, and do not rerun a failing job in the hope that it passes.
4. Commit, push, and wait for the new run. Never push to `main` or force-push.
5. Repeat until every check passes. Stop and report when the same error remains after three fixes, or when the fix needs a decision or an access right you do not have.
