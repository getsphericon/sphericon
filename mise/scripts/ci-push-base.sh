#!/usr/bin/env bash
# What the `changes` job of .github/workflows/ci.yml compares a push to main with: the head of the
# last successful CI push run on main, not the commit before the push. A run that was cancelled by a
# later push, or that failed, leaves its checks to the next one. Run in a checkout with full history.
#
# Reads REPO, SHA (the pushed head) and GH_TOKEN. Writes to GITHUB_OUTPUT either
#   all=true            no base can be trusted: every job a push can run runs;
# or
#   base=<sha>          what the secret scan compares HEAD with;
#   filter_base=<sha>   what the path filters compare HEAD with: base, or HEAD itself when the release
#                       pull request's full run tested these very files, so that no suite runs again;
#   untested=true|false whether no pull request's run tested the files of a commit since the base: it
#                       came through no pull request, or through one that was behind main.
# A question that cannot be answered takes the answer that runs more.
set -uo pipefail

# A longer range is not asked about commit by commit (two API requests each): it counts as untested.
max_commits=100

everything() {
  echo "$1: every job runs"
  echo 'all=true' >>"$GITHUB_OUTPUT"
  exit 0
}

# Whether HEAD is a release's commit whose files the full run of its pull request tested. The squash of
# an up-to-date branch has the branch's tree, so main's suites would test the same files again, a
# quarter of an hour that a release waits for. The draft's run succeeds too, with the suites skipped:
# only a run where every job but mutation, which runs for some changes, passed counts.
release_tested() {
  local head tree run untested
  [[ $(git log -1 --format=%s "$SHA") == 'chore(main): release '* ]] || return 1
  head=$(gh api "repos/$REPO/commits/$SHA/pulls" --jq '[.[] | select(.merged_at != null
    and .head.ref == "release-please--branches--main" and .head.repo.full_name == .base.repo.full_name)]
    | .[0].head.sha // empty') || return 1
  [[ $head =~ ^[0-9a-f]{40}$ ]] || return 1
  tree=$(gh api "repos/$REPO/git/commits/$head" --jq .tree.sha) || return 1
  [ "$tree" = "$(git rev-parse "$SHA^{tree}")" ] || return 1
  run=$(gh api "repos/$REPO/actions/workflows/ci.yml/runs?head_sha=$head&event=pull_request&status=success&per_page=1" \
    --jq '.workflow_runs[0].id // empty') || return 1
  [[ $run =~ ^[0-9]+$ ]] || return 1
  untested=$(gh api "repos/$REPO/actions/runs/$run/jobs?per_page=100" \
    --jq '[.jobs[] | select(.name != "mutation" and .conclusion != "success")] | length') || return 1
  [ "$untested" = 0 ] || return 1
  echo "the release pull request's run $run tested these files: no suite runs again"
}

# Newest first.
base=$(gh api "repos/$REPO/actions/workflows/ci.yml/runs?branch=main&event=push&status=success&per_page=1" \
  --jq '.workflow_runs[0].head_sha // empty') || everything 'the CI runs of main cannot be read'
[[ $base =~ ^[0-9a-f]{40}$ ]] || everything 'no successful CI run on main'
git merge-base --is-ancestor "$base" "$SHA" ||
  everything "$base, the head of the last successful run, is not an ancestor of $SHA"
commits=$(git rev-list "$base..$SHA") || everything "the commits since $base cannot be listed"
echo "comparing with $base, the head of the last successful CI run on main"

# Whether the run of a commit's pull request tested the very files of the commit. The ruleset lets a pull
# request merge while it is behind main: the squash then holds what main gained meanwhile too, and no
# run has tested the two together. A commit pushed to main directly has no pull request.
pull_request_tested() {
  local head tree
  head=$(gh api "repos/$REPO/commits/$1/pulls" \
    --jq '[.[] | select(.merged_at != null)] | .[0].head.sha // empty') || return 1
  [[ $head =~ ^[0-9a-f]{40}$ ]] || return 1
  tree=$(gh api "repos/$REPO/git/commits/$head" --jq .tree.sha) || return 1
  [ "$tree" = "$(git rev-parse "$1^{tree}")" ]
}

untested=false
if [ "$(wc -w <<<"$commits")" -gt "$max_commits" ]; then
  untested=true
else
  for commit in $commits; do
    if ! pull_request_tested "$commit"; then
      untested=true
      break
    fi
  done
fi

filter_base=$base
if release_tested; then
  filter_base=$SHA
fi

{
  echo "base=$base"
  echo "filter_base=$filter_base"
  echo "untested=$untested"
} >>"$GITHUB_OUTPUT"
