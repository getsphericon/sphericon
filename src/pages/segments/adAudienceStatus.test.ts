import { describe, expect, test } from 'vitest'

import type { SiteAdAudienceResource } from '../../generated/site-orval/models.ts'
import {
  adAudienceActions,
  adAudienceExplanation,
  adAudienceStatus,
  listIsStale,
} from './adAudienceStatus.ts'

// An instant that many hours ago: a list's age is counted from the clock.
const hoursAgo = (hours: number) => new Date(Date.now() - hours * 3_600_000).toISOString()

function audience(extra: Partial<SiteAdAudienceResource> = {}): SiteAdAudienceResource {
  return {
    id: '1',
    connectionId: '2',
    connectionName: 'Example ads',
    providerId: 'fixture-ad-platform',
    providerName: 'Example Ad Platform',
    minimumMembers: 2,
    name: 'VIP customers abc',
    segmentVersion: 1,
    wanted: 'on',
    state: 'ready',
    issue: null,
    hold: null,
    listMayStand: true,
    peopleSent: 3,
    lastListAt: hoursAgo(12),
    nextSyncAt: '2026-03-10T22:00:00Z',
    statedAt: '2026-03-01T00:00:00Z',
    statedBy: 'john@example.com',
    ...extra,
  }
}

describe('the one status and its sentence', () => {
  test.each([
    { name: 'a list at work', extra: {}, status: 'ready', says: 'ready' },
    { name: 'a short list', extra: { state: 'tooSmall' }, status: 'tooSmall', says: 'tooSmall' },
    {
      name: 'a short list at a platform that names no smallest one',
      extra: { state: 'tooSmall', minimumMembers: 0 },
      status: 'tooSmall',
      says: 'tooFewPeople',
    },
    {
      name: 'a failed call',
      extra: { issue: 'temporarilyUnavailable' },
      status: 'syncFailing',
      says: 'temporarilyUnavailable',
    },
    {
      name: 'a hold over the issue before it',
      extra: { issue: 'invalidCredentials', hold: 'connectionRefused' },
      status: 'connectionRefused',
      says: 'connectionRefused',
    },
    {
      name: 'a lost list',
      extra: { state: 'missing', listMayStand: false },
      status: 'missing',
      says: 'missing',
    },
    {
      name: 'a lost audience whose list stays',
      extra: { state: 'missing', issue: 'setupRequired' },
      status: 'notDeleted',
      says: 'missingListStays',
    },
    {
      name: 'a turn-off at work',
      extra: { wanted: 'removed' },
      status: 'deleting',
      says: 'deleting',
    },
    {
      name: 'a deletion the platform refuses while ads use the list',
      extra: { wanted: 'removed', issue: 'setupRequired' },
      status: 'notDeleted',
      says: 'deletionSetupRequired',
    },
    {
      name: 'a deletion held by a paused Connection',
      extra: { wanted: 'removed', hold: 'connectionPaused' },
      status: 'notDeleted',
      says: 'connectionPaused',
    },
  ] as const)('$name', ({ extra, status, says }) => {
    expect(adAudienceStatus(audience(extra))).toBe(status)
    expect(adAudienceExplanation(audience(extra))).toBe(says)
  })
})

test.each([
  { name: 'a list processed today', extra: {}, stale: false },
  { name: 'a list older than a day', extra: { lastListAt: hoursAgo(25) }, stale: true },
  { name: 'a hold', extra: { hold: 'connectionPaused' }, stale: true },
  { name: 'an issue', extra: { issue: 'permissionDenied' }, stale: true },
  {
    name: 'never sent',
    extra: { listMayStand: false, lastListAt: null, hold: 'connectionPaused' },
    stale: false,
  },
  {
    name: 'sent today, not processed',
    extra: { lastListAt: null, statedAt: hoursAgo(1) },
    stale: false,
  },
  {
    name: 'sent, not processed for over a day',
    extra: { lastListAt: null, statedAt: hoursAgo(25) },
    stale: true,
  },
  {
    name: 'sent, not processed, with a hold',
    extra: { lastListAt: null, statedAt: hoursAgo(1), hold: 'connectionPaused' },
    stale: true,
  },
  {
    name: 'a list the platform lost',
    extra: { state: 'missing', listMayStand: false },
    stale: false,
  },
] as const)('people who left are said to stay in the list: $name', ({ extra, stale }) => {
  expect(listIsStale(audience(extra))).toBe(stale)
})

test.each([
  {
    name: 'a newer version is taken',
    extra: {},
    segment: { version: 2, archived: false },
    offers: ['sync', 'takeVersion', 'turnOff', 'turnOffAndKeep'],
  },
  {
    name: 'an archived Segment takes no version',
    extra: {},
    segment: { version: 2, archived: true },
    offers: ['sync', 'turnOff', 'turnOffAndKeep'],
  },
  {
    name: 'a lost list is turned on again',
    extra: { state: 'missing', listMayStand: false },
    segment: { version: 2, archived: false },
    offers: ['turnOnAgain', 'turnOff'],
  },
  {
    name: 'a list that outlives its audience can be left',
    extra: { state: 'missing', issue: 'setupRequired' },
    segment: { version: 1, archived: false },
    offers: ['turnOnAgain', 'turnOff', 'turnOffAndKeep'],
  },
  {
    name: 'a lost list of an archived Segment is only turned off',
    extra: { state: 'missing', listMayStand: false },
    segment: { version: 1, archived: true },
    offers: ['turnOff'],
  },
  {
    name: 'a deletion that fails is retried, or the list left',
    extra: { wanted: 'removed', issue: 'permissionDenied' },
    segment: { version: 1, archived: false },
    offers: ['retryDeletion', 'leave'],
  },
  {
    name: 'a held deletion can only be left',
    extra: { wanted: 'removed', hold: 'connectionPaused' },
    segment: { version: 1, archived: false },
    offers: ['leave'],
  },
] as const)('$name', ({ extra, segment, offers }) => {
  const offered = Object.entries(adAudienceActions(audience(extra), segment))
    .filter(([, on]) => on)
    .map(([action]) => action)
  expect(offered).toEqual(offers)
})
