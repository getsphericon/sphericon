#!/bin/sh
# When the task runs inside the Rex terminal (https://www.superlogical.com/rex), opens or closes
# the dev stack's panes beside the pane that ran it: the backend's log above it across the full
# width, the pitchfork dashboard to its right. Anywhere else (no $REX_BLOCK, which only Rex sets:
# another terminal, CI) it does nothing, and SPHERICON_DEV_PANES=0 turns it off inside Rex.
#
#   dev-panes.sh open            (dev)
#   dev-panes.sh close [<dir>]   (dev:down; worktrees:rm passes the worktree's directory)
#
# The block IDs Rex returns are kept in the checkout's own git dir, so a second `dev` reopens only
# a pane that was closed, and `dev:down` closes them from any pane or session. A Rex error warns
# and never fails the task: the stack runs without its panes.
#
# The dashboard is `pitchfork tui` as it is; its title and totals take about six rows a compact
# mode would save (https://github.com/jdx/pitchfork/discussions/1209).
set -eu

action=$1
cd "${2:-.}"
state="$(git rev-parse --absolute-git-dir)/sphericon-dev-panes"

alive() {
  [ -n "$1" ] && rex block inspect "$1" >/dev/null 2>&1
}

case $action in
open)
  [ -n "${REX_BLOCK:-}" ] && [ "${SPHERICON_DEV_PANES:-1}" != 0 ] && command -v rex >/dev/null || exit 0
  if [ -f "$state" ]; then
    read -r logs dash <"$state" || true
    # Both still open: a second `dev` leaves them. One closed by hand: both are reopened, since
    # the log pane alone would come back half as wide beside the dashboard.
    if alive "${logs:-}" && alive "${dash:-}"; then exit 0; fi
    sh "$0" close
  fi
  logs=$(rex split -b "$REX_BLOCK" --split=above --ratio 42 --label "Backend logs" --focus=false \
    -c "$PWD" --json -- mise daemons logs backend --follow | jq -er '.block_ids[0]') || {
    echo "dev-panes: Rex did not open the log pane" >&2
    exit 0
  }
  dash=$(rex split -b "$REX_BLOCK" --split=right --ratio 50 --label "Dev stack" --focus=false \
    -c "$PWD" --json -- mise daemons tui --project | jq -er '.block_ids[0]') || {
    echo "dev-panes: Rex did not open the dashboard pane" >&2
    dash=""
  }
  echo "$logs $dash" >"$state"
  ;;
close)
  [ -f "$state" ] || exit 0
  read -r logs dash <"$state" || true
  for block in ${logs:-} ${dash:-}; do
    if alive "$block"; then rex block close "$block" >/dev/null 2>&1 || true; fi
  done
  rm -f "$state"
  ;;
*)
  echo "usage: dev-panes.sh open | close [<dir>]" >&2
  exit 2
  ;;
esac
