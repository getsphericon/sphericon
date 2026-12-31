import { expect, test } from 'vitest'

import type { ContactSource, SiteContactResource } from '../../generated/site-orval/models.ts'
import { getSiteBroadcastsGetMockHandler } from '../../generated/site-orval/site-broadcasts/site-broadcasts.msw.ts'
import { Route as contactsDetailRoute } from '../../routes/workspaces/$workspaceId/contacts_/$contactId/index.tsx'
import { ADA } from '../../test/contactChannels.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { broadcastSummary, testId } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { ContactSources } from './ContactSources.tsx'

const MOUNT = routeMount(contactsDetailRoute, { workspaceId: '101', contactId: testId(9) })

const DIRECT: ContactSource = {
  kind: 'direct',
  occurredAt: '2026-01-01T00:00:00Z',
  campaignId: null,
  campaignName: null,
  utmSource: null,
  utmMedium: null,
  utmTerm: null,
  utmContent: null,
  referrer: null,
  broadcastId: null,
  automationId: null,
}

async function show(sources: Pick<SiteContactResource, 'firstSource' | 'lastSource'>) {
  const { screen } = await renderWithRouter(
    <ContactSources workspaceId="101" contact={{ ...ADA, ...sources }} />,
    MOUNT,
  )
  return {
    first: screen.getByRole('region', { name: 'First source' }),
    last: screen.getByRole('region', { name: 'Last source' }),
  }
}

test('the profile shows the ad that brought a contact and the message that brought them back', async () => {
  worker.use(getSiteBroadcastsGetMockHandler(broadcastSummary({ id: '7', name: 'June news' })))
  const { first, last } = await show({
    firstSource: {
      ...DIRECT,
      kind: 'paid_search',
      campaignId: '21000000001',
      campaignName: 'spring',
      utmMedium: 'cpc',
    },
    lastSource: {
      ...DIRECT,
      kind: 'message',
      broadcastId: '7',
    },
  })

  await expect.element(first.getByText('Paid search')).toBeVisible()
  await expect.element(first.getByText('spring')).toBeVisible()
  await expect.element(first.getByText('21000000001')).toBeVisible()
  await expect.element(last.getByRole('link', { name: 'June news' })).toBeVisible()
  await expectAccessible()
})

test('a contact with no visit is unknown, and one that came directly is direct', async () => {
  const { first, last } = await show({ firstSource: DIRECT, lastSource: null })

  await expect.element(first.getByText('Direct', { exact: true })).toBeVisible()
  await expect.element(last.getByText('Unknown', { exact: true })).toBeVisible()
})
