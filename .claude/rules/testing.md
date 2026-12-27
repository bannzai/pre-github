---
paths:
  - "**/*_test.go"
  - "**/*.go"
  - "graph/**"
  - "test/**"
  - "e2e/**"
  - "scripts/**"
---

# Test rules

## Go: short end-to-end scenarios

- Tests live in `scenario/`. Each one starts the real server with `startServer` (or the executable with `startCommand`, for flags, signals, and the exit status) and drives it over HTTP the way a client does. One test is one short sequence of operations a user performs, named after what the user does
- Cover the behaviour exhaustively with scenarios: every operation the server offers, the requests it must refuse, and what a user sees afterwards. Write a test inside a package only when a scenario cannot reach the behaviour, and say why in the pull request
- `go test ./...` must be enough to run everything: no other test runner, browser, or external service. Do not generate mocks. When something outside the process is needed, start a small real server with `net/http/httptest`

## Every test

- Each behaviour a change adds or alters has a test that goes through it
- Besides the normal case, test failures (malformed input, a failing dependency, empty input) and boundaries (0, 1, the limit, the limit + 1)
- Take expected values from the requirement, not from the code under test. When asserting that something is absent, use the text or value the code would really produce
- Break the code on purpose once and see the new test fail. Do not leave the breakage in the change. Say in the pull request what was broken and which test failed. If the tests can only run in CI, do this on a separate branch, never on the branch under review
- Do not hide a test that sometimes fails with a skip, a fixed sleep, or a retry until it passes. Fix the cause, or wait for the condition itself

## In the pull request

List every test the change adds or alters: its name, and the behaviour it checks. The template has a table for it.
