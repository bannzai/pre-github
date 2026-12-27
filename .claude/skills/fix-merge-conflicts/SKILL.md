---
name: fix-merge-conflicts
description: Merge the base branch into the current branch and resolve the conflicts by the intent of both sides. Use when a branch conflicts with its base. Example - "/fix-merge-conflicts"
---

# fix-merge-conflicts

1. Commit your own work first. If a merge is already in progress, continue it. Otherwise run `git fetch origin main` and `git merge --no-edit origin/main` (use the pull request's base if it is not `main`). Do not rebase and do not stash.
2. For each conflicted file (`git diff --name-only --diff-filter=U`), compare the three versions with `git show :1:<path>` (common ancestor), `:2:` (this branch), and `:3:` (incoming), and read `git log` for why each side changed.
3. Edit so that both intentions hold. Do not take one side wholesale. If the code, tests, and history do not show which behaviour is wanted, stop and ask.
4. Do not merge generated files by hand. "Verification" in `AGENTS.md` decides where the commands of this step may run, and how to regenerate where they may not. Resolve `graph/*.graphqls` and the resolvers, then run `go generate ./...`. Where that may not run, take either side of the generated files, commit and push the merge, and replace them with the output of the workflow in a second commit. Resolve `go.mod`, then run `go mod tidy`. For `package-lock.json`, resolve `package.json`, then run `npm install --package-lock-only`.
5. Check that no conflict marker is left (`git diff --check` and, for staged files, `git diff --cached --check`), then run the `verify` skill.
6. Commit the merge. In the message, say for each file what conflicted and how it was resolved. Push without force.
