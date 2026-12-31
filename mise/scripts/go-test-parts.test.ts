import { expect, it } from 'vitest'

import { split } from './go-test-parts.ts'

it('each site test belongs to exactly one of the three CI shards', () => {
  expect(split.parts).toHaveLength(3)
  for (const name of [
    'TestA',
    'TestI',
    'TestJ',
    'TestSiteA',
    'TestSiteS',
    'TestSiteT',
    'Test_new',
    'Example',
  ]) {
    const matches = split.parts.filter(({ flag, pattern }) => {
      const match = new RegExp(pattern).test(name)
      return flag === 'run' ? match : !match
    })
    expect(matches).toHaveLength(1)
  }
})
