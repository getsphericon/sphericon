import { expect, it } from 'vitest'

import { split } from './go-test-parts.ts'

it('assigns each site test to exactly one CI shard, including names outside both ranges', () => {
  const names = [
    'TestSiteA',
    'TestSiteC',
    'TestSiteD',
    'TestSiteZ',
    'TestO',
    'TestR',
    'TestA',
    'TestN',
    'TestS',
    'TestSite',
    'Test_new',
    'Example',
  ]
  const shards = split.parts.map(({ flag, pattern }) => {
    const filter = new RegExp(pattern)
    return names.filter((name) => filter.test(name) === (flag === 'run'))
  })
  expect(shards).toEqual([
    ['TestSiteA', 'TestSiteC'],
    ['TestSiteD', 'TestSiteZ', 'TestO', 'TestR'],
    ['TestA', 'TestN', 'TestS', 'TestSite', 'Test_new', 'Example'],
  ])
})
