#!/bin/sh
# When the task runs inside the Rex terminal (https://www.superlogical.com/rex), opens or closes
# the dev stack's panes beside the pane that ran it: the backend's log above it across the full
# width, the pitchfork dashboard to its right and the stack's warnings and errors under the
# dashboard. Anywhere else (no $REX_BLOCK, which only Rex sets: another terminal, CI) it does
# nothing, and SPHERICON_DEV_PANES=0 turns it off inside Rex.
#
#   dev-panes.sh open            (dev)
#   dev-panes.sh close [<dir>]   (dev:down; worktrees:rm passes the worktree's directory)
#   dev-panes.sh errors [--once] (the errors pane's command; --once prints the stack's warnings
#                                 and errors so far and exits, for an agent to read)
#
# The block IDs Rex returns are kept in the checkout's own git dir, so a second `dev` reopens only
# a pane that was closed, and `dev:down` closes them from any pane or session. A Rex error warns
# and never fails the task: the stack runs without its panes.
#
# The dashboard is `pitchfork tui --compact`: the table from its first row, the totals in its
# border, which leaves room for the errors pane under it.
set -eu

action=$1
once=0
if [ "$action" = errors ] && [ "${2:-}" = --once ]; then
  once=1
  shift
fi
cd "${2:-.}"
state="$(git rev-parse --absolute-git-dir)/sphericon-dev-panes"

alive() {
  [ -n "$1" ] && rex block inspect "$1" >/dev/null 2>&1
}

case $action in
open)
  [ -n "${REX_BLOCK:-}" ] && [ "${SPHERICON_DEV_PANES:-1}" != 0 ] && command -v rex >/dev/null || exit 0
  if [ -f "$state" ]; then
    read -r logs dash errors <"$state" || true
    # All still open: a second `dev` leaves them. One closed by hand: all are reopened, since
    # a pane alone would come back at another size beside the others.
    if alive "${logs:-}" && alive "${dash:-}" && alive "${errors:-}"; then exit 0; fi
    sh "$0" close
  fi
  logs=$(rex split -b "$REX_BLOCK" --split=above --ratio 42 --label "Backend logs" --focus=false \
    -c "$PWD" --json -- mise daemons logs backend --follow | jq -er '.block_ids[0]') || {
    echo "dev-panes: Rex did not open the log pane" >&2
    exit 0
  }
  dash=$(rex split -b "$REX_BLOCK" --split=right --ratio 50 --label "Dev stack" --focus=false \
    -c "$PWD" --json -- mise daemons tui --project --compact | jq -er '.block_ids[0]') || {
    echo "dev-panes: Rex did not open the dashboard pane" >&2
    dash=""
  }
  errors=""
  if [ -n "$dash" ]; then
    errors=$(rex split -b "$dash" --split=below --label "Stack errors" --focus=false \
      -c "$PWD" --json -- sh "$0" errors | jq -er '.block_ids[0]') || {
      echo "dev-panes: Rex did not open the errors pane" >&2
      errors=""
    }
  fi
  echo "$logs $dash $errors" >"$state"
  ;;
close)
  [ -f "$state" ] || exit 0
  read -r logs dash errors <"$state" || true
  for block in ${logs:-} ${dash:-} ${errors:-}; do
    if alive "$block"; then rex block close "$block" >/dev/null 2>&1 || true; fi
  done
  rm -f "$state"
  ;;
errors)
  # Every daemon's warnings and errors since the stack started (`dev` empties the logs of a
  # stopped stack), then new ones as they come, each line led by its time and daemon only.
  # Both are filtered by grep: pitchfork's --regex drops every new line under --follow and takes
  # no \b. `[vite] (client) [console.` and `[Unhandled ` lead what the browser sent (vite.config.ts
  # forwardConsole): its console.error/warn and its unhandled errors and rejections, whatever words
  # they hold. Vite's own notes (a reload, dependencies bundled again) have no such tag.
  pattern='\b(WRN|ERR|WARN|ERROR)\b|\[vite\].*(error|failed|warning)|\[vite\] \(client\) \[(console\.|Unhandled )|outside of Vite serving allow list'
  # Caddy says at every start that its http -> https redirect listener serves neither HTTP/2 nor
  # HTTP/3, which need TLS: true, harmless, and no setting of that listener leaves it unsaid.
  # A browser reports as an error that it left some resize observations for the next frame, which
  # breaks nothing.
  expected='HTTP/[23] skipped because it requires TLS|ResizeObserver loop completed with undelivered notifications'
  notable() {
    grep --line-buffered -E "$pattern" | grep --line-buffered -vE "$expected"
  }
  if [ "$once" = 1 ]; then
    mise daemons logs --group stack --no-pager | notable |
      sed -E 's/^[0-9-]+ ([0-9:]+) \[[^]]*\/([a-z]+)\] /\1 \2 /'
    exit 0
  fi
  {
    # A clean log selects nothing, which grep reports as a failure: the pane follows it all the same.
    mise daemons logs --group stack --no-pager | notable || true
    mise daemons logs --group stack --follow -n 0 | notable
  } | sed -l -E 's/^[0-9-]+ ([0-9:]+) \[[^]]*\/([a-z]+)\] /\1 \2 /'
  ;;
*)
  echo "usage: dev-panes.sh open | close [<dir>] | errors [--once]" >&2
  exit 2
  ;;
esac
