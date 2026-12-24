#!/usr/bin/env bash
# What the `changes` job of .github/workflows/ci.yml compares a push to main with: the head of the
# last successful CI push run on main, not the commit before the push. A run that was cancelled by a
# later push, or that failed, leaves its checks to the next one. Run in a checkout with full history.
#
# Reads REPO, SHA (the pushed head) and GH_TOKEN. Writes to GITHUB_OUTPUT either
#   all=true            no base can be trusted: every job a push can run runs;
# or
#   base=<sha>          what the path filters and the secret scan compare HEAD with;
#   direct=true|false   whether a commit since the base came through no pull request.
# A question that cannot be answered takes the answer that runs more.
set -uo pipefail

# A longer range is not asked about commit by commit (one API request each): it counts as direct.
max_commits=100

everything() {
  echo "$1: every job runs"
  echo 'all=true' >>"$GITHUB_OUTPUT"
  exit 0
}

# Newest first.
base=$(gh api "repos/$REPO/actions/workflows/ci.yml/runs?branch=main&event=push&status=success&per_page=1" \
  --jq '.workflow_runs[0].head_sha // empty') || everything 'the CI runs of main cannot be read'
[[ $base =~ ^[0-9a-f]{40}$ ]] || everything 'no successful CI run on main'
git merge-base --is-ancestor "$base" "$SHA" ||
  everything "$base, the head of the last successful run, is not an ancestor of $SHA"
commits=$(git rev-list "$base..$SHA") || everything "the commits since $base cannot be listed"
echo "comparing with $base, the head of the last successful CI run on main"

# A squash merge is a commit of its pull request; a commit pushed to main directly has none.
direct=false
if [ "$(wc -w <<<"$commits")" -gt "$max_commits" ]; then
  direct=true
else
  for commit in $commits; do
    merged=$(gh api "repos/$REPO/commits/$commit/pulls" \
      --jq '[.[] | select(.merged_at != null)] | length') || merged=''
    # Only a count of merged pull requests clears the commit: any other answer counts as direct.
    if ! [[ $merged =~ ^[1-9][0-9]*$ ]]; then
      direct=true
      break
    fi
  done
fi

{
  echo "base=$base"
  echo "direct=$direct"
} >>"$GITHUB_OUTPUT"
