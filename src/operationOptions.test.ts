import { expect, test } from 'vitest'

import { getSiteConnectionsCheckQueryOptions } from './generated/site-orval/site-connections/site-connections.ts'
import { getSiteEmailPreviewCreateMutationOptions } from './generated/site-orval/site-email-preview/site-email-preview.ts'
import {
  getSiteSegmentsListQueryOptions,
  getSiteSegmentsPreviewQueryKey,
  getSiteSegmentsPreviewQueryOptions,
  getSiteSegmentsUpdateMutationOptions,
} from './generated/site-orval/site-segments/site-segments.ts'
import { getStaffActivationLookupCreateQueryKey } from './generated/staff-orval/staffmember-auth/staffmember-auth.ts'
import { clearStaffQueries, createQueryClient } from './queryClient.ts'

test('an imperative preview leaves the cache alone and preserves caller metadata', () => {
  const preview = getSiteEmailPreviewCreateMutationOptions({
    mutation: { meta: { messagePicture: 'editor' } },
  })
  const edit = getSiteSegmentsUpdateMutationOptions()
  expect(preview.meta).toEqual({ invalidates: false, messagePicture: 'editor' })
  expect(edit.meta?.invalidates).toBeUndefined()
})

test('a query-style POST includes its body in the key and never retries by default', () => {
  const preview = getSiteSegmentsPreviewQueryOptions('1', {})
  expect(preview.queryKey).toEqual(['POST', '/ui/workspaces/1/segments/preview', {}])
  expect(preview.retry).toBe(false)
  expect(getSiteConnectionsCheckQueryOptions('1', '2').retry).toBe(false)
  expect(getSiteSegmentsListQueryOptions('1').retry).toBeUndefined()
})

test('ending a Staff session clears its POST lookup and keeps Site POST reads', () => {
  const client = createQueryClient()
  const staff = getStaffActivationLookupCreateQueryKey({ token: 'invitation' })
  const site = getSiteSegmentsPreviewQueryKey('1', {})
  client.setQueryData(staff, { email: 'member@example.com' })
  client.setQueryData(site, { count: 0, contacts: [], unknownEngagement: 0 })
  clearStaffQueries(client)
  expect(client.getQueryData(staff)).toBeUndefined()
  expect(client.getQueryData(site)).toEqual({ count: 0, contacts: [], unknownEngagement: 0 })
})
