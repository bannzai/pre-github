---
name: read-pr
description: Read a GitHub pull request, its description and its diff, and state its purpose and what it affects. Use when asked about a pull request or before reviewing one. Example - "/read-pr 456"
---

# read-pr

1. Read pull request `$ARGUMENTS` and its diff. In a Claude Code cloud session use the built-in GitHub tools or the REST API, because `gh pr` does not work there ("Cloud sessions" in `AGENTS.md`):

   ```sh
   gh api repos/bannzai/pre-github/pulls/<number>
   gh api repos/bannzai/pre-github/pulls/<number> -H 'Accept: application/vnd.github.diff'
   ```

2. State the purpose, the behaviour that changes, and the callers and documents it affects. Point out where the description and the diff disagree.
3. If the pull request cannot be read, report the number, the repository, and the error.
