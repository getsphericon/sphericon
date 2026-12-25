# Landing

How a maintainer's change reaches `main`. An outside contributor follows "Outside contributors" in
`AGENTS.md` instead.

## Straight on `main`

For maintainers, documentation-only changes and simple one-file fixes land directly on `main`. Run
the checks that cover the change, then push from its worktree:

```sh
git fetch origin && git rebase origin/main && git push origin HEAD:main
git ls-remote origin refs/heads/main # verify the push
```

- A documentation-only change lands there, with no pull request and no wait for CI.
- A one-file fix of code also runs `mise run ci:wait -- <sha>` in the background.
- Larger changes, and changes to contracts, schemas or paths requiring owner review, use a pull request.

## Through a pull request

1. `mise run check:diff` runs the checks that cover the change locally, when a quick signal is worth
   the machine's time ("Run only what the change touches" in `AGENTS.md`).
2. `mise run land -- --door <one-way|two-way> --blast <word> [--ai <none|helped|wrote>] [--title <t>]
   [<issue>...]` does the pull request's first half in one go: rebase onto a freshly fetched
   `origin/main`, the instant checks of the title and the body it writes (`check:pr-title`,
   `check:pr-body`), push of the worktree's branch and `gh pr create` (an open pull request of the
   branch is updated instead). It runs no check of the code and no test: CI runs them, and a red one
   comes back through `pr:wait`.
3. `mise run pr:merge` in the background, waiting for it to exit. It waits for CI, prints only the red
   checks with their failed logs, and squashes once every check passed. The ruleset merges only a pull
   request that holds the latest `main`, so when GitHub reports it behind, `pr:merge` runs
   `gh pr update-branch --rebase`, which also catches a number another branch took meanwhile (an
   ADR's), and waits for CI again.

The repository squashes with the pull request title, which is a Conventional Commit, and
release-please reads it.

### Checks and reviews

- On a pull request the ruleset enforces the CI checks and, for the paths in `CODEOWNERS`, the owner's
  review. `--no-verify` only moves a failure to CI, where the same checks are required.
- A required check that is red or missing, `license/cla` included, is a failure to fix, never bypassed.
- A pull request of the maintainer that touches a `CODEOWNERS` path merges with plain
  `gh pr merge --squash`, no bypass. If GitHub refuses for want of the owner's review, ask the user
  before `--admin`.
- A merge without CI is the user's decision, made per pull request: their word covers the pull request
  it was given for, and a reply that does not say "without CI" means `pr:merge`. The merge without CI
  is `mise run pr:merge -- --now`; it prints the merge commit, and `mise run ci:wait -- <sha>` in the
  background waits for CI on `main`, whose red run is reported in the same session.

## After the work is on `main`

1. **The worktree is removed**, with its daemons, its databases and its local branch. `pr:merge` does it
   after the merge and says so; it keeps, and names, a worktree with uncommitted changes or with commits
   the pull request does not hold. After a push straight to `main`, run `mise run worktrees:rm <path>`
   right away, without asking. A prototype's worktree that you made for the change goes the same way,
   and its branch with `git branch -D`: it is never merged, so `worktrees:rm` keeps it.
2. **Update the primary checkout**, which stays on a clean `main`: `git fetch origin && git rebase
   origin/main` (never `git merge`), so the next worktree starts from the merged state.
3. **Close the ticket.** The issue the work was for goes into the pull request as `Closes #<n>` (one per
   ticket; `land` takes the numbers), and GitHub closes it on the merge. Confirm with
   `gh issue view <n> --json state` that it is closed. If it is not, run `gh issue close <n> --comment
   "Implemented on main in <sha>."`. A ticket that stays open after its work is on `main` is taken as
   unfinished by the next agent, who then redoes it.
