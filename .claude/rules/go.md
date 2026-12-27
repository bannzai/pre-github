---
paths:
  - "**/*.go"
  - "go.mod"
  - "gqlgen.yml"
  - "graph/**"
---

# Go rules

The coding rules named `coding-rules-general-*.md` apply to Go too. This file holds what is specific to Go here.

- **Layout**: `graph/` holds the GraphQL schema, the generated code, and the resolvers. `server/` serves it over HTTP. `cmd/pre-github/` is the executable and only parses flags and starts the server. `scenario/` holds the tests
- **Code generation is gqlgen only**. No other generator, and no mock generator (mockgen, moq, and the like). Its version is pinned in `go.mod`, so run it as `go generate ./...`, never from a global install, and only where "Verification" in `AGENTS.md` allows it
- **Change the schema first**: edit `graph/*.graphqls`, regenerate, implement the resolver it adds, and commit the generated files. `AGENTS.md` says how to regenerate on a machine where the generator must not run. Never edit a file marked `DO NOT EDIT`. CI fails when regenerating leaves a diff
- **Use the generated types**. Do not write a struct that repeats a GraphQL type
- **Errors**: return them, and add context with `fmt.Errorf("...: %w", err)` where the caller cannot tell what failed. Do not ignore an error that changes the result, and do not `panic` for an expected failure
- **Interfaces**: do not add one only to replace it in a test. Tests use the real server (`testing.md`)
- **Goroutines**: whoever starts one also decides how it ends. Pass `context.Context` as the first argument to anything that waits
- **Dependencies**: the standard library first. Add a module only for what it cannot reasonably do, and keep `go mod tidy -diff` empty
- **Format**: `gofmt`, and `go vet ./...` without findings
