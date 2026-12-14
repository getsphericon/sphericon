#!/bin/sh
# Claude Code SessionStart hook: puts mise's shims for go and gofmt first in the PATH of the Bash tool.
#
# The Bash tool runs a non-interactive shell, where `mise activate` never applies the [env] of
# .mise.toml: a bare `go` there builds without GOFLAGS and CGO_ENABLED, so it keys every package by
# the checkout's path and by cgo, and fills the machine's shared Go build cache with a second set of
# entries (docs/agents/dev-environment.md). A mise shim runs the tool with the [env] of the directory
# it is called from, so the flags follow every `cd`, into a worktree too. Only go and gofmt go through
# the shims: a shim costs about half a second a call, too much for rg or jq.
set -eu
[ -n "${CLAUDE_ENV_FILE:-}" ] || exit 0
shims="${MISE_DATA_DIR:-${XDG_DATA_HOME:-$HOME/.local/share}/mise}/shims"
[ -x "$shims/go" ] || exit 0
dir="${XDG_DATA_HOME:-$HOME/.local/share}/claude-mise-go"
mkdir -p "$dir"
for tool in go gofmt; do
  ln -sfn "$shims/$tool" "$dir/$tool"
done
# $PATH expands in the Bash tool's shell, which sources the file, not here.
# shellcheck disable=SC2016
printf 'export PATH="%s:$PATH"\n' "$dir" >>"$CLAUDE_ENV_FILE"
