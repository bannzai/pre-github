---
name: verify
description: Run the checks that apply to the current change and report the results. Use before each commit and when asked to run the tests. Example - "/verify"
---

# verify

1. Read "Verification" in `AGENTS.md`: it decides where checks may run and lists the commands.
2. Choose the checks from the changed files (`git status --short`, `git diff --stat`):
   - Go, the GraphQL schema, `gqlgen.yml`, or `go.mod`: the Go commands
   - `src/`, `migrations/`, `test/`, `e2e/`, `package.json`, or `wrangler.jsonc`: the TypeScript commands
   - `scripts/`: the matching test in `scripts/test/`
   - Documents only: none
3. Run them where `AGENTS.md` allows it. Where it does not, commit, push, and read the result of the CI run for that commit.
4. Judge by the exit status and the whole output, not by its last lines. Mention warnings too.
5. Report each command, where it ran, and its result. Call anything that did not run "not verified" and say why.
