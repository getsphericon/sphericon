import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import type {
  ChannelConsent,
  EngagementTrackingConsent,
  Permission,
  SiteContactResource,
  ContactOptOutInput,
  ConsentEvidence,
  SiteRecordEngagementTrackingInput,
} from '../../generated/site-orval/models.ts'
import { getSiteContactConsentsGetMockHandler } from '../../generated/site-orval/site-consent/site-consent.msw.ts'
import { getSiteContactOptOutsCreateUrl } from '../../generated/site-orval/site-consent/site-consent.ts'
import {
  getSiteContactMergesPreviewMockHandler,
  getSiteContactMergesCreateMockHandler,
  getSiteContactsListMockHandler,
  getSiteContactEnrollmentsListMockHandler,
  getSiteContactsGetMockHandler,
  getSiteContactSegmentsListMockHandler,
} from '../../generated/site-orval/site-contacts/site-contacts.msw.ts'
import {
  getSiteContactsGetUrl,
  getSiteContactsDeleteUrl,
  getSiteContactDataExportsCreateUrl,
} from '../../generated/site-orval/site-contacts/site-contacts.ts'
import { getSiteCustomFieldsListMockHandler } from '../../generated/site-orval/site-custom-fields/site-custom-fields.msw.ts'
import { getSiteEngagementTrackingRefusalsCreateUrl } from '../../generated/site-orval/site-engagement-tracking/site-engagement-tracking.ts'
import {
  getSiteContactTimelinesGetMockHandler,
  getSiteEventsActionsMockHandler,
  getSiteEventsListMockHandler,
} from '../../generated/site-orval/site-events/site-events.msw.ts'
import { getSiteIntegrationsListMockHandler } from '../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteSmsConsentsCreateConfirmationUrl } from '../../generated/site-orval/site-sms-consent/site-sms-consent.ts'
import { getSiteTelegramListBindingsMockHandler } from '../../generated/site-orval/site-telegram/site-telegram.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as contactsRoute } from '../../routes/workspaces/$workspaceId/contacts.tsx'
import { Route as channelsRoute } from '../../routes/workspaces/$workspaceId/contacts_/$contactId/channels.tsx'
import { Route as eventsRoute } from '../../routes/workspaces/$workspaceId/contacts_/$contactId/events.tsx'
import { Route as contactsDetailRoute } from '../../routes/workspaces/$workspaceId/contacts_/$contactId/index.tsx'
import { Route as messagesRoute } from '../../routes/workspaces/$workspaceId/contacts_/$contactId/messages.tsx'
import { inTurn } from '../../test/answers.ts'
import { ADA as SHARED_ADA } from '../../test/contactChannels.tsx'
import { recordDownloads } from '../../test/downloads.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  contactExport,
  channelConsent,
  contactConsent,
  eventActions,
  NO_CHANNEL_STATES,
  NO_CONSENT,
  page,
  testId,
  workspace as workspacePayload,
  TIMESTAMPS,
} from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { routeMount, routePath } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import {
  ContactDetailPage,
  ContactEventsPage,
  ContactChannelsPage,
  ContactMessagesPage,
} from './detail.tsx'

const PARAMS = { workspaceId: '101', contactId: testId(9) }
const mount = routeMount(contactsDetailRoute, PARAMS)

const DETAIL_ROUTE = {
  ...mount,
  destinations: [
    { route: eventsRoute, ui: <ContactEventsPage /> },
    { route: messagesRoute, ui: <ContactMessagesPage /> },
    { route: channelsRoute, ui: <ContactChannelsPage /> },
  ],
}

const NOW = TIMESTAMPS.createdAt

const ADA: SiteContactResource = {
  ...SHARED_ADA,
  customFields: { plan: 'pro', seats: 3, flags: { beta: true }, nothing: null },
}

// The page reads the signed-in User's Permissions on every render; tests that care override them.
beforeEach(() => {
  worker.use(
    holding([]),
    getSiteContactTimelinesGetMockHandler({ days: [], points: [] }),
    getSiteTelegramListBindingsMockHandler([]),
    getSiteContactConsentsGetMockHandler(NO_CONSENT),
    getSiteEventsActionsMockHandler(eventActions(['lesson_completed'])),
    getSiteIntegrationsListMockHandler([]),
    getSiteCustomFieldsListMockHandler(page([])),
    getSiteContactSegmentsListMockHandler(page([])),
    getSiteContactEnrollmentsListMockHandler(page([])),
  )
})

const NO_EVENTS = getSiteEventsListMockHandler(page([]))

async function openChannels() {
  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)
  await screen.getByRole('tab', { name: 'Channels' }).click()
  return screen
}

// The Workspace as the signed-in User sees it, holding the given Permissions.
function holding(permissions: Permission[]) {
  return getSiteWorkspacesListMockHandler([
    workspacePayload({
      postalAddress: null,
      permissions,
      role: 'member',
      createdAt: NOW,
    }),
  ])
}

test('contacts:export without contacts:erase offers Export data but not Erase', async () => {
  worker.use(getSiteContactsGetMockHandler(ADA), NO_EVENTS, holding(['contacts:export']))

  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)

  const actions = screen.getByRole('button', { name: 'Contact actions' })
  await actions.click()
  await expect.element(screen.getByRole('menuitem', { name: 'Export data' })).toBeInTheDocument()
  await expect.element(screen.getByRole('menuitem', { name: 'Erase' })).not.toBeInTheDocument()
})

test('merging shows the irreversible consequences before sending the confirmed preview', async () => {
  const other = {
    ...ADA,
    ...NO_CHANNEL_STATES,
    id: testId(10),
    email: 'other@example.com',
    revision: 2,
  }
  const contacts = new Map([
    [ADA.id, ADA],
    [other.id, other],
  ])
  const nextToken = inTurn(
    () => 'preview-1',
    () => 'preview-2',
  )
  const confirmed: unknown[] = []
  worker.use(
    http.get<{ workspaceId: string; contactId: string }>(
      getSiteContactsGetUrl(':workspaceId', ':contactId'),
      ({ params }) => HttpResponse.json(contacts.get(params.contactId)),
    ),
    NO_EVENTS,
    holding(['contacts:merge']),
    getSiteContactsListMockHandler(
      page([{ ...other, email: 'old@example.com', revision: other.revision - 1 }]),
    ),
    getSiteContactMergesPreviewMockHandler(() => ({
      token: nextToken(),
      events: 2,
      orders: 1,
      messages: 3,
      enrollments: 1,
      droppedKeys: ['email'],
      endingEnrollments: [testId(50)],
      refusals: [{ channel: 'email', scope: 'everything', sourceId: '' }],
    })),
    getSiteContactMergesCreateMockHandler(async ({ request }) => {
      confirmed.push(await request.json())
    }),
  )
  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)
  await screen.getByRole('button', { name: 'Contact actions' }).click()
  await screen.getByRole('menuitem', { name: 'Merge contacts' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByRole('combobox', { name: 'Other contact' }).click()
  await screen.getByRole('option', { name: /old@example.com/ }).click()
  await dialog.getByRole('button', { name: 'Preview merge' }).click()
  await expect.element(dialog.getByText(/cannot be undone/)).toBeVisible()
  await expect.element(dialog.getByText(/other@example.com will be dropped/)).toBeVisible()
  await expect.element(dialog.getByText(/Email · Everything/)).toBeVisible()
  await expectAccessible()
  expect(confirmed).toEqual([])
  const confirm = dialog.getByRole('button', { name: 'Merge contacts' })
  await expect.element(confirm).toBeDisabled()
  await dialog.getByRole('textbox', { name: 'Type other@example.com to confirm' }).fill(other.email)
  await confirm.click()
  await expect
    .poll(() => confirmed)
    .toEqual([
      {
        choice: { otherId: testId(10), takePhone: false, takeEmail: false, takeSubjectId: false },
        token: 'preview-2',
      },
    ])
})

test('contacts:erase erases a contact only after confirming the irreversible action', async () => {
  const erased: string[] = []
  worker.use(
    getSiteContactsGetMockHandler(ADA),
    NO_EVENTS,
    holding(['contacts:erase']),
    http.delete<{ workspaceId: string; contactId: string }>(
      getSiteContactsDeleteUrl(':workspaceId', ':contactId'),
      ({ params }) => {
        erased.push(params.contactId)
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )

  const { screen, router } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)

  await screen.getByRole('button', { name: 'Contact actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Erase' })).toBeVisible()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Export data' }))
    .not.toBeInTheDocument()
  await screen.getByRole('menuitem', { name: 'Erase' }).click()
  await expect.element(screen.getByRole('dialog').getByText(/cannot be undone/)).toBeInTheDocument()
  expect(erased).toEqual([])

  await expectAccessible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Erase' }).click()

  await expect.poll(() => erased).toEqual([testId(9)])
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(routeMount(contactsRoute, { workspaceId: '101' }).initialPath)
})

test('an erasure that succeeds once the person is at another tab of the contact leaves for the list', async () => {
  const gate = requestGate()
  worker.use(
    getSiteContactsGetMockHandler(ADA),
    NO_EVENTS,
    holding(['contacts:erase']),
    http.delete(getSiteContactsDeleteUrl(':workspaceId', ':contactId'), async () => {
      await gate.hold()
      return new HttpResponse(null, { status: 204 })
    }),
  )
  const { screen, router } = await renderWithRouter(<ContactDetailPage />, {
    ...DETAIL_ROUTE,
    initialPath: routePath(eventsRoute, PARAMS),
  })
  await screen.getByRole('button', { name: 'Contact actions' }).click()
  await screen.getByRole('menuitem', { name: 'Erase' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Erase' }).click()
  await gate.received
  await router.navigate({ to: mount.initialPath })

  gate.release()

  await expect
    .poll(() => router.state.location.pathname)
    .toBe(routeMount(contactsRoute, { workspaceId: '101' }).initialPath)
})

test('exporting a contact saves the document under the filename the server suggested', async () => {
  const saved = recordDownloads()
  worker.use(
    getSiteContactsGetMockHandler(ADA),
    NO_EVENTS,
    holding(['contacts:export']),
    http.post<{ workspaceId: string; contactId: string }>(
      getSiteContactDataExportsCreateUrl(':workspaceId', ':contactId'),
      () =>
        HttpResponse.json(contactExport(ADA.email), {
          headers: {
            'Content-Disposition':
              'attachment; filename="export.json"; filename*=UTF-8\'\'Ada.json',
          },
        }),
    ),
  )

  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)
  await screen.getByRole('button', { name: 'Contact actions' }).click()
  await screen.getByRole('menuitem', { name: 'Export data' }).click()

  await expect.poll(() => saved).toEqual(['Ada.json'])
})

const TEXTER: SiteContactResource = { ...ADA, phone: '+14155550810' }

// The consent read of the texter: its phone's SMS entry, with the fields given.
function texterConsent(fields: Partial<ChannelConsent>) {
  return getSiteContactConsentsGetMockHandler(
    contactConsent([channelConsent({ channel: 'sms', destination: '+14155550810', ...fields })]),
  )
}

test('records SMS consent with its evidence and an SMS opt-out of everything', async () => {
  const consents: unknown[] = []
  const optOuts: unknown[] = []
  worker.use(
    getSiteContactsGetMockHandler(TEXTER),
    NO_EVENTS,
    texterConsent({ state: 'needs_confirmation' }),
    http.post<{ workspaceId: string; contactId: string }, ConsentEvidence>(
      getSiteSmsConsentsCreateConfirmationUrl(':workspaceId', ':contactId'),
      recording(consents, { phone: '+14155550810', confirmation: null, optOut: null }),
    ),
    http.post<{ workspaceId: string; contactId: string }, ContactOptOutInput>(
      getSiteContactOptOutsCreateUrl(':workspaceId', ':contactId'),
      recording(optOuts),
    ),
  )

  const screen = await openChannels()
  await expect.element(screen.getByText(/^No SMS consent recorded/)).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Record consent' }).click()
  await screen.getByLabelText(/^Consent wording/).fill('  Text me offers  ')
  await screen.getByLabelText(/^Source/).fill('phone call')
  await screen.getByLabelText(/^Brand/).fill('Acme')
  await expectAccessible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Record consent' }).click()
  await expect.element(screen.getByText('SMS consent recorded')).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Record opt-out' }).click()
  const dialog = screen.getByRole('dialog')
  await expect.element(dialog.getByText(/Only the person can undo an opt-out/)).toBeVisible()
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Record opt-out' }).click()

  await expect.element(screen.getByText('Opt-out recorded')).toBeInTheDocument()
  // The evidence goes as typed: the server trims it.
  expect(consents).toEqual([{ wording: '  Text me offers  ', source: 'phone call', brand: 'Acme' }])
  expect(optOuts).toEqual([{ channel: 'sms', sendingSource: { kind: 'everything' } }])
})

const ADA_TRACKING: EngagementTrackingConsent = {
  provenance: null,
  updatedAt: null,
  channel: 'email',
  destination: 'ada@example.com',
  state: 'default',
  effective: 'track',
  capturedGrant: false,
}

function tracking(consent: Partial<EngagementTrackingConsent>) {
  return getSiteContactConsentsGetMockHandler(
    contactConsent([channelConsent({ engagementTracking: [{ ...ADA_TRACKING, ...consent }] })]),
  )
}

test('a refused address disables Grant with the reason', async () => {
  worker.use(
    getSiteContactsGetMockHandler(ADA),
    NO_EVENTS,
    tracking({ state: 'denied', provenance: 'manual', effective: 'dont_track', updatedAt: NOW }),
  )

  const screen = await openChannels()
  await expect.element(screen.getByRole('button', { name: 'Grant tracking' })).toBeDisabled()
  await expect.element(screen.getByText('Only the person can lift a refusal')).toBeInTheDocument()
  expect(screen.getByRole('button', { name: 'Refuse tracking' }).query()).toBeNull()
})

test('records a refusal of tracking once the address is typed, saying what it deletes', async () => {
  const bodies: unknown[] = []
  worker.use(
    getSiteContactsGetMockHandler(ADA),
    NO_EVENTS,
    tracking({}),
    http.post<{ workspaceId: string; contactId: string }, SiteRecordEngagementTrackingInput>(
      getSiteEngagementTrackingRefusalsCreateUrl(':workspaceId', ':contactId'),
      recording(bodies, {
        outcome: 'applied',
        consent: {
          ...ADA_TRACKING,
          state: 'denied',
          provenance: 'manual',
          effective: 'dont_track',
        },
      }),
    ),
  )

  const screen = await openChannels()
  await screen.getByRole('button', { name: 'Refuse tracking' }).click()
  const dialog = screen.getByRole('dialog')
  await expect
    .element(dialog.getByText(/opens, clicks and order credits already recorded/))
    .toBeInTheDocument()
  const confirm = dialog.getByRole('button', { name: 'Refuse tracking' })
  await expect.element(confirm).toBeDisabled()
  await dialog.getByLabelText('Type ada@example.com to confirm').fill('ada@example.com')
  await confirm.click()

  await expect.element(screen.getByText('Refusal of tracking recorded')).toBeInTheDocument()
  expect(bodies).toEqual([{ channel: 'email', destination: 'ada@example.com' }])
})
