---
name: create-pr
description: Commit the current change in logical steps, push it, and open a pull request with the list of implemented tests. Use when asked to commit and open a pull request. Example - "/create-pr"
---

# create-pr

1. Work on a branch. If the current branch is `main`, create one first.
2. Run the `verify` skill for the change. Where the checks only run in CI, do steps 3 and 4 first and verify the pushed commit.
3. Commit one logical step at a time. Read the staged diff and the message before each commit (`.claude/rules/no-personal-info-in-repositories.md`). Leave out changes the task does not need.
4. Push the branch. Never force-push, never push to `main`, and never skip a git hook.
5. Write the body from `.github/pull_request_template.md`, in Japanese:
   - Why the change is made, what changes, and `Closes #<number>` for each issue it completes
   - The tests: one row per test added or altered, with its name and the behaviour it checks, and what was broken on purpose to see it fail. Write 「なし」 and the reason if there is none
   - The verification: each command, where it ran, and its result. Say what was not verified
   - `## 人間が確認`: only what must be done by a person before merging, as `- [ ]` items. Otherwise 「なし」
6. Open the pull request. In a Claude Code cloud session use the built-in GitHub tools or the REST API, because `gh pr create` does not work there ("Cloud sessions" in `AGENTS.md`):

   ```sh
   gh api repos/bannzai/pre-github/pulls -f title='...' -f head="$(git branch --show-current)" -f base=main -F body=@tmp/body.md
   ```

7. Wait for CI. If it fails, follow the `fix-ci` skill. Report the URL and the CI result.
