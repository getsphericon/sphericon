import { describe, expect, it } from 'vitest'

import { failingTests, isTransient, mainVerdict, nextAction, reportNow } from './pr-wait.ts'

const check = (bucket: string) => ({ name: 'n', bucket, link: '', workflow: 'CI' })

describe('failingTests', () => {
  it('finds Go and vitest failures anywhere in the log, once each', () => {
    const log = [
      '2026-01-01T00:00:00.1Z === RUN   TestA',
      '2026-01-01T00:00:00.2Z --- FAIL: TestA (0.01s)',
      '2026-01-01T00:00:00.3Z     --- FAIL: TestA/sub (0.00s)',
      '2026-01-01T00:00:00.4Z FAIL\tgithub.com/x/y\t0.1s',
      '2026-01-01T00:00:00.5Z ##[error]Process completed with exit code 1.',
      '2026-01-01T00:00:00.6Z \u001b[31m FAIL \u001b[39m src/a.test.ts > suite > works',
      '2026-01-01T00:00:00.7Z  ❯ src/a.test.ts:12:5',
      '2026-01-01T00:00:00.8Z  ❯ src/a.test.ts (3 tests | 1 failed)',
      '2026-01-01T00:00:00.9Z --- FAIL: TestA (0.01s)',
    ]
    expect(failingTests(log)).toEqual([
      '--- FAIL: TestA (0.01s)',
      '--- FAIL: TestA/sub (0.00s)',
      'FAIL  src/a.test.ts > suite > works',
      '❯ src/a.test.ts:12:5',
    ])
  })

  it('finds nothing in a clean log', () => {
    expect(failingTests(['ok  \tgithub.com/x/y\t0.1s', 'PASS'])).toEqual([])
  })
})

describe('reportNow', () => {
  it('waits for pending checks unless --fail-fast', () => {
    const list = [check('fail'), check('pending'), check('pass')]
    expect(reportNow(list, false)).toBe(false)
    expect(reportNow(list, true)).toBe(true)
  })

  it('reports once nothing is pending', () => {
    expect(reportNow([check('fail'), check('cancel'), check('pass')], false)).toBe(true)
  })

  it('has nothing to report without a red check', () => {
    expect(reportNow([check('pending'), check('pass')], true)).toBe(false)
  })
})

describe('nextAction', () => {
  const base = { red: false, merge: true, state: 'CLEAN', rebases: 0 }

  it('rebases a behind pull request before a red check is final', () => {
    expect(nextAction({ ...base, red: true, state: 'BEHIND' })).toBe('rebase')
    expect(nextAction({ ...base, state: 'BEHIND' })).toBe('rebase')
  })

  it('reports red once the rebases are used up or without --merge', () => {
    expect(nextAction({ ...base, red: true, state: 'BEHIND', rebases: 3 })).toBe('report')
    expect(nextAction({ ...base, red: true, merge: false, state: '' })).toBe('report')
  })

  it('reports red or goes green when it is not behind', () => {
    expect(nextAction({ ...base, red: true })).toBe('report')
    expect(nextAction(base)).toBe('green')
  })
})

describe('isTransient', () => {
  it.each([
    'error connecting to api.github.com',
    'HTTP 502: Bad Gateway (https://api.github.com/graphql)',
    'HTTP 503: Service Unavailable',
  ])('retries: %s', (err) => {
    expect(isTransient(err)).toBe(true)
  })

  it.each(['HTTP 404: Not Found', 'HTTP 422: Unprocessable', '', 'pull request is not mergeable'])(
    'does not retry: %s',
    (err) => {
      expect(isTransient(err)).toBe(false)
    },
  )
})

describe('mainVerdict', () => {
  const jobs = [
    { name: 'test (1/4)', conclusion: 'failure' },
    { name: 'lint', conclusion: 'success' },
  ]

  it('says whether the same job is red on main', () => {
    expect(mainVerdict(jobs, 'test (1/4)', 'abc1234')).toBe('also red on main at abc1234')
    expect(mainVerdict(jobs, 'lint', 'abc1234')).toBe('green on main at abc1234')
    expect(mainVerdict(jobs, 'e2e', 'abc1234')).toContain('not in the latest completed run')
  })
})
