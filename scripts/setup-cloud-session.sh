#!/usr/bin/env bash
# Prepares a Claude Code cloud session for Go development: downloads the modules (and the Go version go.mod asks for
# when the preinstalled one is older) and builds gqlgen, so that later commands do not wait for them.
# AGENTS.md asks cloud sessions to run it before the first Go command. Does nothing outside cloud sessions, where
# CLAUDE_CODE_REMOTE is not "true" (https://code.claude.com/docs/en/cloud-environments). Safe to run repeatedly.
# Exit: 0 when ready or not a cloud session; otherwise the status of the go command that failed.
set -euo pipefail

if [ "${CLAUDE_CODE_REMOTE:-}" != "true" ]; then
  exit 0
fi

cd "$(dirname "${BASH_SOURCE[0]}")/.."
go mod download
go version
go tool gqlgen version
