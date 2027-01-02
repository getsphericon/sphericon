// Runs ci-push-base.sh, the choice the CI `changes` job makes on a push to main, against a
// repository made for the test and a `gh` that answers from its environment.
import { spawnSync } from 'node:child_process'
import { chmodSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import path from 'node:path'

import { afterEach, beforeEach, describe, expect, it } from 'vitest'

const script = path.join(import.meta.dirname, 'ci-push-base.sh')

// Refuses any request but those the script makes, so that the asked-for runs are pinned here: the
// successful push runs of ci.yml on main, and the successful run of the release pull request's head.
const fakeGh = `#!/usr/bin/env bash
case "$2" in
  'repos/o/r/actions/workflows/ci.yml/runs?branch=main&event=push&status=success&per_page=1')
    [ -z "$FAKE_RUNS_FAIL" ] || exit 1
    echo "$FAKE_LAST_GREEN" ;;
  "repos/o/r/git/commits/$FAKE_RELEASE_HEAD") echo "$FAKE_RELEASE_TREE" ;;
  repos/o/r/git/commits/*)
    [ -z "$FAKE_TREES_FAIL" ] || exit 1
    sha=\${2#repos/o/r/git/commits/}
    case " $FAKE_BEHIND " in *" $sha "*) echo 'tree-of-an-older-main' ;; *) git rev-parse "$sha^{tree}" ;; esac ;;
  "repos/o/r/actions/workflows/ci.yml/runs?head_sha=$FAKE_RELEASE_HEAD&event=pull_request&status=success&per_page=1")
    echo "$FAKE_RELEASE_RUN" ;;
  "repos/o/r/actions/runs/$FAKE_RELEASE_RUN/jobs?per_page=100") echo "$FAKE_RELEASE_UNTESTED" ;;
  repos/o/r/commits/*/pulls)
    [ -z "$FAKE_PULLS_FAIL" ] || exit 1
    case "$4" in *release-please--branches--main*) echo "$FAKE_RELEASE_HEAD"; exit 0 ;; esac
    sha=\${2#repos/o/r/commits/}
    sha=\${sha%/pulls}
    # The head of a commit's pull request stands for itself: it is the commit's own SHA here.
    case " $FAKE_DIRECT " in *" $sha "*) ;; *) echo "$sha" ;; esac ;;
  *) echo "unexpected request: $*" >&2; exit 2 ;;
esac
`

let dir = ''

beforeEach(() => {
  dir = mkdtempSync(path.join(tmpdir(), 'ci-push-base-'))
  writeFileSync(path.join(dir, 'gh'), fakeGh)
  chmodSync(path.join(dir, 'gh'), 0o755)
  git('init', '--quiet', '--initial-branch=main')
})

afterEach(() => {
  rmSync(dir, { recursive: true, force: true })
})

function git(...args: string[]): string {
  const r = spawnSync('git', args, {
    cwd: dir,
    encoding: 'utf8',
    // The machine's own configuration (signing, hooks) has no say in the test's repository.
    env: {
      ...process.env,
      GIT_CONFIG_GLOBAL: '/dev/null',
      GIT_CONFIG_NOSYSTEM: '1',
      GIT_AUTHOR_NAME: 'test',
      GIT_AUTHOR_EMAIL: 'test@example.com',
      GIT_COMMITTER_NAME: 'test',
      GIT_COMMITTER_EMAIL: 'test@example.com',
    },
  })
  expect({ args, status: r.status, stderr: r.stderr }).toMatchObject({ status: 0 })
  return r.stdout.trim()
}

function commit(file: string): string {
  writeFileSync(path.join(dir, file), `${file}\n`)
  git('add', file)
  git('commit', '--quiet', '-m', file)
  return git('rev-parse', 'HEAD')
}

function choose(head: string, env: Record<string, string>): Record<string, string> {
  const output = path.join(dir, 'output')
  writeFileSync(output, '')
  const r = spawnSync('bash', [script], {
    cwd: dir,
    encoding: 'utf8',
    env: {
      ...process.env,
      PATH: `${dir}:${process.env.PATH ?? ''}`,
      REPO: 'o/r',
      SHA: head,
      GITHUB_OUTPUT: output,
      FAKE_LAST_GREEN: '',
      FAKE_DIRECT: '',
      FAKE_RUNS_FAIL: '',
      FAKE_PULLS_FAIL: '',
      FAKE_BEHIND: '',
      FAKE_TREES_FAIL: '',
      FAKE_RELEASE_HEAD: '',
      FAKE_RELEASE_TREE: '',
      FAKE_RELEASE_RUN: '',
      FAKE_RELEASE_UNTESTED: '',
      ...env,
    },
  })
  expect({ status: r.status, stderr: r.stderr }).toMatchObject({ status: 0 })
  return Object.fromEntries(
    readFileSync(output, 'utf8')
      .split('\n')
      .filter(Boolean)
      .map((line) => {
        const [key = '', value = ''] = line.split('=')
        return [key, value]
      }),
  )
}

describe('ci-push-base.sh', () => {
  it('compares with the last successful run, past the pushes whose runs did not succeed', () => {
    const green = commit('a.go')
    commit('b.go') // its run was cancelled or red
    const head = commit('c.md')
    const out = choose(head, { FAKE_LAST_GREEN: green })
    expect(out).toEqual({ base: green, filter_base: green, untested: 'false' })
    // What the path filters then read: the Go change is still among the changed files.
    const changed = git('diff', '--name-only', `${out.base}..${head}`)
    expect(changed).toBe('b.go\nc.md')
  })

  it('counts only the new commit after a successful run', () => {
    commit('a.go')
    const green = commit('b.go')
    const head = commit('c.md')
    const out = choose(head, { FAKE_LAST_GREEN: green })
    const changed = git('diff', '--name-only', `${out.base}..${head}`)
    expect(changed).toBe('c.md')
  })

  it('takes a push for untested when any commit since the base came through no pull request', () => {
    const green = commit('a')
    const direct = commit('b')
    const head = commit('c')
    const out = choose(head, { FAKE_LAST_GREEN: green, FAKE_DIRECT: direct })
    expect(out.untested).toBe('true')
  })

  it('leaves a direct commit that a successful run already covered', () => {
    const direct = commit('a')
    const head = commit('b')
    const out = choose(head, { FAKE_LAST_GREEN: direct, FAKE_DIRECT: direct })
    expect(out.untested).toBe('false')
  })

  // Its pull request's run tested other files than the merge made: what main gained meanwhile is new.
  it('takes a push for untested when a pull request was behind main as it was merged', () => {
    const green = commit('a')
    const behind = commit('b')
    const head = commit('c')
    const out = choose(head, { FAKE_LAST_GREEN: green, FAKE_BEHIND: behind })
    expect(out.untested).toBe('true')
  })

  it('takes the push for untested when the files of a pull request cannot be read', () => {
    const green = commit('a')
    const head = commit('b')
    const out = choose(head, { FAKE_LAST_GREEN: green, FAKE_TREES_FAIL: '1' })
    expect(out.untested).toBe('true')
  })

  it('takes the push for untested when the pull requests cannot be read', () => {
    const green = commit('a')
    const head = commit('b')
    const out = choose(head, { FAKE_LAST_GREEN: green, FAKE_PULLS_FAIL: '1' })
    expect(out.untested).toBe('true')
  })

  it('takes a range too long to ask about for untested', () => {
    const green = commit('a')
    for (let i = 0; i <= 100; i++) {
      git('commit', '--quiet', '--allow-empty', '-m', `${i}`)
    }
    const head = git('rev-parse', 'HEAD')
    const out = choose(head, { FAKE_LAST_GREEN: green })
    expect(out.untested).toBe('true')
  })

  describe("on a release's commit", () => {
    const pullRequestHead = 'a'.repeat(40)

    function release(env: Record<string, string>, subject = 'chore(main): release 1.2.3') {
      const green = commit('a.go')
      commit('b.go') // its run was cancelled: the release pull request tested it
      writeFileSync(path.join(dir, 'CHANGELOG.md'), '1.2.3\n')
      git('add', 'CHANGELOG.md')
      git('commit', '--quiet', '-m', subject)
      const head = git('rev-parse', 'HEAD')
      const out = choose(head, {
        FAKE_LAST_GREEN: green,
        FAKE_RELEASE_HEAD: pullRequestHead,
        FAKE_RELEASE_TREE: git('rev-parse', 'HEAD^{tree}'),
        FAKE_RELEASE_RUN: '42',
        FAKE_RELEASE_UNTESTED: '0',
        ...env,
      })
      return { green, head, out }
    }

    it('runs no suite again when the pull request tested the same files', () => {
      const { green, head, out } = release({})
      // The secret scan still reads every commit since the last successful run.
      expect(out).toEqual({ base: green, filter_base: head, untested: 'false' })
    })

    it.each([
      ['the files differ from the tested ones', { FAKE_RELEASE_TREE: 'b'.repeat(40) }],
      ['a job of the run was skipped, as in the run of the draft', { FAKE_RELEASE_UNTESTED: '7' }],
      ['the pull request has no successful run', { FAKE_RELEASE_RUN: '' }],
      ['the commit came through no release pull request', { FAKE_RELEASE_HEAD: '' }],
      ['the jobs cannot be read', { FAKE_RELEASE_UNTESTED: '' }],
    ])('compares with the last successful run when %s', (_, env) => {
      const { green, out } = release(env)
      expect(out.filter_base).toBe(green)
    })

    it('asks only about a commit named as a release', () => {
      const { green, out } = release({}, 'fix: a bug')
      expect(out.filter_base).toBe(green)
    })
  })

  it('runs everything with no successful run', () => {
    const out = choose(commit('a'), {})
    expect(out).toEqual({ all: 'true' })
  })

  it('runs everything when the runs cannot be read', () => {
    const green = commit('a')
    const out = choose(commit('b'), { FAKE_LAST_GREEN: green, FAKE_RUNS_FAIL: '1' })
    expect(out).toEqual({
      all: 'true',
    })
  })

  it('runs everything when the successful head is not an ancestor', () => {
    commit('a')
    const rewritten = commit('b')
    git('reset', '--quiet', '--hard', 'HEAD~1')
    const head = commit('c')
    const out = choose(head, { FAKE_LAST_GREEN: rewritten })
    expect(out).toEqual({ all: 'true' })
  })

  it('runs everything when the successful head is not in the repository', () => {
    const out = choose(commit('a'), { FAKE_LAST_GREEN: 'f'.repeat(40) })
    expect(out).toEqual({ all: 'true' })
  })
})
