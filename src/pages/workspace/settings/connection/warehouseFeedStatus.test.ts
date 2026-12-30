import { expect, test } from 'vitest'

import type {
  SiteWarehouseFeedSettings,
  SiteWarehouseFeedTable,
} from '../../../../generated/site-orval/models.ts'
import { askedLoad, feedStatus, tableStatus } from './warehouseFeedStatus.ts'

const loaded: SiteWarehouseFeedTable = {
  name: 'events',
  state: 'following',
  startOverReason: null,
  rowsSent: null,
  lastLoadedAt: '2026-01-01T10:00:00Z',
  nextLoadAt: '2026-01-01T16:00:00Z',
  awaitsAnswerUntil: null,
  error: null,
  stoppedAt: null,
}
const failing: SiteWarehouseFeedTable = { ...loaded, name: 'orders', error: 'service_unavailable' }
const stopped: SiteWarehouseFeedTable = {
  ...loaded,
  name: 'contacts',
  error: 'permission_denied',
  stoppedAt: '2026-01-01T13:00:00Z',
}

type Shown = ReturnType<typeof feedStatus>

test.each<[Shown, Partial<SiteWarehouseFeedSettings>]>([
  ['stopped', { tables: [failing, stopped], state: 'paused' }],
  ['failing', { tables: [loaded, failing], state: 'paused' }],
  ['failing', { tables: [loaded, failing], loading: true }],
  ['paused', { state: 'paused' }],
  ['loading', { loading: true }],
  ['on', {}],
])('a feed is %s when that is what to act on first', (shown, feed) => {
  expect(
    feedStatus({ state: 'running', loading: false, interval: '6h', tables: [loaded], ...feed }),
  ).toBe(shown)
})

test.each<[ReturnType<typeof tableStatus>, SiteWarehouseFeedTable]>([
  ['stopped', { ...stopped, state: 'again' }],
  ['failing', { ...failing, state: 'first' }],
  ['again', { ...loaded, state: 'again' }],
  ['waiting', { ...loaded, state: 'again', nextLoadAt: '2999-01-01T00:00:00Z' }],
  ['failing', { ...failing, state: 'again', nextLoadAt: '2999-01-01T00:00:00Z' }],
  ['following', loaded],
])('a table is %s when that is what to act on first', (shown, table) => {
  expect(tableStatus(table)).toBe(shown)
})

const unanswered: SiteWarehouseFeedTable = {
  ...loaded,
  name: 'tags',
  awaitsAnswerUntil: '2026-01-01T13:00:00Z',
}

test.each<[ReturnType<typeof askedLoad>, SiteWarehouseFeedTable[]]>([
  ['all', [loaded, failing]],
  ['some', [loaded, stopped]],
  ['some', [unanswered, loaded]],
  ['none', [unanswered, stopped]],
])('a load asked for starts now for %s of the tables', (starts, tables) => {
  expect(askedLoad(tables)).toBe(starts)
})
