import type { SiteContactResource } from '../generated/site-orval/models.ts'
import { getSiteContactsGetMockHandler } from '../generated/site-orval/site-contacts/site-contacts.msw.ts'
import { getSiteIntegrationsListMockHandler } from '../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteTelegramListBindingsMockHandler } from '../generated/site-orval/site-telegram/site-telegram.msw.ts'
import { getSiteTopicChoicesListMockHandler } from '../generated/site-orval/site-topics/site-topics.msw.ts'
import { ContactChannelsPage } from '../pages/contacts/detail.tsx'
import { Route as channelsRoute } from '../routes/workspaces/$workspaceId/contacts_/$contactId/channels.tsx'
import { NO_CONTACT_FIELDS, page, testId, TIMESTAMPS } from './payloads.ts'
import { renderWithRouter } from './renderWithRouter.tsx'
import { routeMount } from './routeMount.ts'
import { worker } from './worker.ts'

// Setup shared by the tests of a Contact's Channels tab: Ada, her route, and the Workspace without a
// Telegram binding or an Integration.

const CHANNELS_ROUTE = routeMount(channelsRoute, { workspaceId: '101', contactId: testId(9) })

// Ada, a Contact with an email address and no other Destination.
export const ADA: SiteContactResource = {
  ...NO_CONTACT_FIELDS,
  id: testId(9),
  revision: 1,
  email: 'ada@example.com',
  firstName: 'Ada',
  lastName: 'Lovelace',
  customFields: {},
  tags: [],
  ...TIMESTAMPS,
}

// Serves the Contact and the lists the Channels tab reads beside its consent: no Telegram binding,
// no Integration.
export function serveContactChannels(contact: SiteContactResource = ADA) {
  worker.use(
    getSiteContactsGetMockHandler(contact),
    getSiteTelegramListBindingsMockHandler([]),
    getSiteIntegrationsListMockHandler([]),
    // The Topics the Record opt-out menu offers: the Workspace has none until a test says so.
    getSiteTopicChoicesListMockHandler(page([])),
  )
}

export async function renderChannels() {
  return renderWithRouter(<ContactChannelsPage />, CHANNELS_ROUTE)
}
