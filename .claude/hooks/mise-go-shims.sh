#!/bin/sh
# Claude Code SessionStart hook: puts wrappers of go and gofmt first in the PATH of the Bash tool.
#
# The Bash tool runs a non-interactive shell, where `mise activate` never applies the [env] of
# .mise.toml: a bare `go` there builds without GOFLAGS and CGO_ENABLED, so it keys every package by
# the checkout's path and by cgo, and fills the machine's shared Go build cache with a second set of
# entries (docs/agents/dev-environment.md). Outside a mise task a wrapper runs mise's shim, which
# applies the [env] of the directory it is called from, so the flags follow every `cd`, into a
# worktree too. Inside a task the environment is already applied, with the task's own variables over
# it (SPHERICON_ENV=test of `mise run test`), and the shim would apply [env] again over them: there
# the wrapper runs the next go in PATH. Only go and gofmt are wrapped: a shim costs about half a second
# a call, too much for rg or jq.
set -eu
[ -n "${CLAUDE_ENV_FILE:-}" ] || exit 0
shims="${MISE_DATA_DIR:-${XDG_DATA_HOME:-$HOME/.local/share}/mise}/shims"
[ -x "$shims/go" ] || exit 0
dir="${XDG_DATA_HOME:-$HOME/.local/share}/claude-mise-go"
mkdir -p "$dir"
for tool in go gofmt; do
  # Written to a file of this process's own and moved into place, so a running session never sees
  # half a wrapper and a session starting at the same time never takes this one's file.
  tmp=$(mktemp "$dir/$tool.XXXXXX")
  cat >"$tmp" <<EOF
#!/bin/sh
# Written by sphericon's .claude/hooks/mise-go-shims.sh: see there.
if [ -n "\${MISE_TASK_NAME:-}" ]; then
  PATH=\$(printf '%s' "\$PATH" | tr ':' '\n' | grep -vxF "$dir" | paste -sd: -) exec $tool "\$@"
fi
exec "$shims/$tool" "\$@"
EOF
  chmod +x "$tmp"
  mv -f "$tmp" "$dir/$tool"
done
# $PATH expands in the Bash tool's shell, which sources the file, not here.
# shellcheck disable=SC2016
printf 'export PATH="%s:$PATH"\n' "$dir" >>"$CLAUDE_ENV_FILE"
