import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import type {
  ChannelConsent,
  EngagementTrackingConsent,
  Permission,
  SiteContactResource,
  SiteIntegrationResource,
  SiteMessageResource,
  IssueTelegramStartLinkInput,
  IssueWhatsAppStartLinkInput,
  ContactOptOutInput,
  ConsentEvidence,
  SiteRecordEngagementTrackingInput,
} from '../../generated/site-orval/models.ts'
import { getSiteContactConsentsGetMockHandler } from '../../generated/site-orval/site-consent/site-consent.msw.ts'
import {
  getSiteContactOptOutsCreateUrl,
  getSiteContactConsentsGetUrl,
} from '../../generated/site-orval/site-consent/site-consent.ts'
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
import {
  getSiteEngagementTrackingRefusalsCreateUrl,
  getSiteEngagementTrackingGrantsCreateUrl,
} from '../../generated/site-orval/site-engagement-tracking/site-engagement-tracking.ts'
import {
  getSiteContactTimelinesGetMockHandler,
  getSiteEventsActionsMockHandler,
  getSiteEventsListMockHandler,
} from '../../generated/site-orval/site-events/site-events.msw.ts'
import {
  getSiteContactTimelinesGetUrl,
  getSiteEventsListUrl,
} from '../../generated/site-orval/site-events/site-events.ts'
import { getSiteIntegrationsListMockHandler } from '../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteMessagesListUrl } from '../../generated/site-orval/site-messages/site-messages.ts'
import { getSiteSmsConsentsCreateConfirmationUrl } from '../../generated/site-orval/site-sms-consent/site-sms-consent.ts'
import { getSiteTelegramListBindingsMockHandler } from '../../generated/site-orval/site-telegram/site-telegram.msw.ts'
import { getSiteTelegramCreateStartLinkUrl } from '../../generated/site-orval/site-telegram/site-telegram.ts'
import { getSiteWhatsAppCreateStartLinkUrl } from '../../generated/site-orval/site-whatsapp/site-whatsapp.ts'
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
  siteEvent,
  channelConsent,
  contactConsent,
  eventActions,
  NO_CHANNEL_STATES,
  NO_CONDITION_TESTS,
  NO_CONSENT,
  optOut,
  page,
  testId,
  workspace as workspacePayload,
  ACME_BOT_BINDING,
  TIMESTAMPS,
} from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import { serveRemoteImage } from '../../test/remoteImage.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { settingOf } from '../../test/settings.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { formatDateTime } from '../../utils/datetime.ts'
import {
  ContactDetailPage,
  ContactEventsPage,
  ContactChannelsPage,
  ContactMessagesPage,
} from './detail.tsx'

const mount = routeMount(contactsDetailRoute, {
  workspaceId: '101',
  contactId: testId(9),
})
const DETAIL_ROUTE = {
  ...mount,
  destinations: [
    { route: eventsRoute, ui: <ContactEventsPage /> },
    { route: messagesRoute, ui: <ContactMessagesPage /> },
    { route: channelsRoute, ui: <ContactChannelsPage /> },
  ],
}
const EVENTS_ROUTE = routeMount(eventsRoute, { workspaceId: '101', contactId: testId(9) })
const MESSAGES_ROUTE = routeMount(messagesRoute, { workspaceId: '101', contactId: testId(9) })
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

test('shows the contact, its custom fields and its events', async () => {
  worker.use(getSiteContactsGetMockHandler(ADA), NO_EVENTS)

  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)

  await expect.element(screen.getByRole('heading', { name: 'Ada Lovelace' })).toBeInTheDocument()
  await expectAccessible()
  await expect.element(screen.getByText('plan', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('pro', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('{"beta":true}')).toBeInTheDocument()
  await expect.element(screen.getByText('No events yet')).not.toBeInTheDocument()
  await expect.element(screen.getByRole('tab', { name: 'Details', selected: true })).toBeVisible()
  await screen.getByRole('tab', { name: 'Events' }).click()
  await expect.element(screen.getByRole('tab', { name: 'Events', selected: true })).toBeVisible()
  await expect.element(screen.getByText('No events yet')).toBeInTheDocument()
})

test('the custom fields stand by key in a list of their own, under the core attributes', async () => {
  worker.use(
    getSiteContactsGetMockHandler({ ...ADA, customFields: { plan: 'pro', courses: 3 } }),
    NO_EVENTS,
  )

  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)

  await expect
    .element(screen.getByRole('separator').getByText('Custom fields', { exact: true }))
    .toBeVisible()
  const labels = screen.getByRole('term')
  await expect.element(labels.nth(-3)).toHaveTextContent('Updated at')
  await expect.element(labels.nth(-2)).toHaveTextContent('courses')
  await expect.element(labels.nth(-1)).toHaveTextContent('plan')
})

test('a custom field reads by its name, and by its key when the workspace names none', async () => {
  worker.use(
    getSiteContactsGetMockHandler({ ...ADA, customFields: { plan: 'pro', courses: true } }),
    getSiteCustomFieldsListMockHandler(
      page([
        {
          id: testId(1),
          key: 'plan',
          name: 'Subscription plan',
          type: 'string',
          conditionTests: NO_CONDITION_TESTS,
          revision: 1,
          ...TIMESTAMPS,
        },
      ]),
    ),
  )

  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)

  const labels = screen.getByRole('term')
  await expect.element(labels.nth(-1)).toHaveTextContent('Subscription plan')
  await expect.element(labels.nth(-2)).toHaveTextContent('courses')
  await expect.element(screen.getByText('Yes', { exact: true })).toBeVisible()
})

test('the Details tab opens with the state of each Channel, leading to the Channels tab', async () => {
  worker.use(
    getSiteContactsGetMockHandler(ADA),
    getSiteContactConsentsGetMockHandler(
      contactConsent([
        channelConsent({ state: 'suppressed' }),
        channelConsent({ channel: 'sms', destination: '+14155550810' }),
        // Only the history of a Destination the Contact had is left.
        channelConsent({ channel: 'telegram', destination: null, state: 'none' }),
      ]),
    ),
  )

  const { screen, router } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)

  await expect.element(screen.getByText('Suppressed')).toBeVisible()
  await expect.element(screen.getByText('Can receive')).toBeVisible()
  await expect.element(screen.getByText('No destination')).not.toBeInTheDocument()
  await expectAccessible()
  await screen.getByRole('link', { name: 'ada@example.com' }).click()
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(`/workspaces/101/contacts/${testId(9)}/channels`)
})

test('the core fields the contact has none of are folded behind their count', async () => {
  worker.use(getSiteContactsGetMockHandler({ ...ADA, city: 'London', customFields: null }))

  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)

  await expect.element(screen.getByText('London', { exact: true })).toBeVisible()
  const toggle = screen.getByRole('button', { name: '6 empty fields' })
  await expect.element(toggle).toHaveAttribute('aria-expanded', 'false')
  await expect.element(screen.getByText('Birthday')).not.toBeVisible()

  await toggle.click()

  await expect.element(screen.getByText('Birthday')).toBeVisible()
})

test('the Details tab names the Segments the contact is in and the Automations it went through', async () => {
  worker.use(
    getSiteContactsGetMockHandler(ADA),
    getSiteContactSegmentsListMockHandler(page([{ id: testId(21), name: 'Pro plan' }])),
    getSiteContactEnrollmentsListMockHandler(
      page([
        {
          id: testId(31),
          automationId: testId(41),
          automationName: 'Welcome series',
          progressState: 'completed',
          createdAt: '2026-03-04T12:00:00Z',
          endedAt: '2026-03-06T12:00:00Z',
        },
      ]),
    ),
  )

  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)

  await expect
    .element(screen.getByRole('link', { name: 'Pro plan' }))
    .toHaveAttribute('href', `/workspaces/101/segments/${testId(21)}`)
  await expect
    .element(screen.getByRole('link', { name: 'Welcome series' }))
    .toHaveAttribute('href', `/workspaces/101/automations/${testId(41)}/enrollments/${testId(31)}`)
  await expect
    .element(screen.getByText(formatDateTime('2026-03-06T12:00:00Z', 'en')))
    .toBeInTheDocument()
  await expectAccessible()
})

test('a contact in no Segment and no Automation is told so', async () => {
  worker.use(getSiteContactsGetMockHandler(ADA))

  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)

  await expect.element(screen.getByText('In no segment now')).toBeVisible()
  await expect.element(screen.getByText('In no automation yet')).toBeVisible()
})

test('the Messages tab lists the messages of this contact alone, narrowed by the filters of the URL', async () => {
  const requested: (string | null)[][] = []
  const message: SiteMessageResource = {
    id: testId(51),
    contactId: testId(9),
    kind: 'broadcast',
    channel: 'email',
    broadcastId: testId(61),
    automationId: null,
    destination: 'ada@example.com',
    subject: 'Spring sale',
    templateId: null,
    deliveryState: 'failed',
    error: 'mailbox full',
    skippedReason: null,
    captured: false,
    createdAt: '2026-03-04T12:00:00Z',
  }
  worker.use(
    getSiteContactsGetMockHandler(ADA),
    http.get<{ workspaceId: string }>(getSiteMessagesListUrl(':workspaceId'), ({ request }) => {
      const query = new URL(request.url).searchParams
      requested.push([query.get('contactId'), query.get('deliveryState')])
      return HttpResponse.json(page([message]))
    }),
  )

  const { screen } = await renderWithRouter(
    <ContactMessagesPage />,
    withSearch(MESSAGES_ROUTE, { deliveryState: JSON.stringify(['failed']) }),
  )

  await expect.element(screen.getByRole('tab', { name: 'Messages', selected: true })).toBeVisible()
  await expect.element(screen.getByText('Spring sale')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Broadcast', exact: true }))
    .toHaveAttribute('href', `/workspaces/101/email-broadcasts/${testId(61)}/report`)
  await expect.poll(() => requested.at(-1)).toEqual([testId(9), 'failed'])
  await expectAccessible()
})

test('an action picked over the events narrows the events and the timeline, and stays in the URL', async () => {
  const requested: (string | null)[] = []
  worker.use(
    getSiteContactsGetMockHandler(ADA),
    getSiteContactTimelinesGetMockHandler({
      days: ['2026-01-01'],
      points: [
        { day: '2026-01-01', action: 'lesson_completed', count: 7 },
        { day: '2026-01-01', action: 'signup', count: 1 },
      ],
    }),
    http.get<{ workspaceId: string }>(getSiteEventsListUrl(':workspaceId'), ({ request }) => {
      requested.push(new URL(request.url).searchParams.get('action'))
      return HttpResponse.json(page([]))
    }),
  )

  const { screen, router } = await renderWithRouter(
    <ContactEventsPage />,
    withSearch(EVENTS_ROUTE, { machine: 'true' }),
  )
  const timeline = screen.getByRole('table', { name: 'Activity over the last 30 days' })
  await expect.element(timeline.getByRole('rowheader', { name: 'signup' })).toBeVisible()
  await screen.getByRole('button', { name: 'Action', exact: true }).click()
  await screen.getByRole('radio', { name: 'lesson_completed' }).click()

  await expect.poll(() => requested.at(-1)).toBe('lesson_completed')
  await expect
    .poll(() => router.state.location.search)
    .toEqual({ action: 'lesson_completed', machine: true })
  await expect.element(timeline.getByRole('rowheader', { name: 'lesson_completed' })).toBeVisible()
  await expect.element(timeline.getByRole('rowheader', { name: 'signup' })).not.toBeInTheDocument()
})

test('the timeline shows daily counts even when the selected log page is empty', async () => {
  worker.use(
    getSiteContactsGetMockHandler(ADA),
    NO_EVENTS,
    http.get<{ workspaceId: string; contactId: string }>(
      getSiteContactTimelinesGetUrl(':workspaceId', ':contactId'),
      ({ request }) => {
        const query = new URL(request.url).searchParams
        expect(query.get('includeMachine')).toBe('true')
        expect(query.has('page')).toBe(false)
        return HttpResponse.json({
          days: ['2026-01-01', '2026-01-02'],
          points: [{ day: '2026-01-02', action: 'lesson_completed', count: 7 }],
        })
      },
    ),
  )
  const { screen } = await renderWithRouter(
    <ContactEventsPage />,
    withSearch(EVENTS_ROUTE, { page: '2', machine: 'true' }),
  )
  const timeline = screen.getByRole('table', { name: 'Activity over the last 30 days' })
  await expect.element(timeline.getByRole('rowheader', { name: 'lesson_completed' })).toBeVisible()
  await expect.element(timeline.getByRole('cell', { name: '7' })).toBeVisible()
})

test('lists the contact events and filters them by contact id', async () => {
  let requestedContactId: string | null = null
  worker.use(
    getSiteContactsGetMockHandler({ ...ADA, customFields: null }),
    http.get<{ workspaceId: string }>(getSiteEventsListUrl(':workspaceId'), ({ request }) => {
      requestedContactId = new URL(request.url).searchParams.get('contactId')
      return HttpResponse.json(
        page([
          {
            ...siteEvent(),
            subjectId: 's1',
            action: 'page.viewed',
            createdAt: '2026-03-04T12:00:00Z',
            occurredAt: '2026-01-02T12:00:00Z',
            properties: { path: '/pricing' },
          },
        ]),
      )
    }),
  )

  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)

  await screen.getByRole('tab', { name: 'Events' }).click()
  await expect.element(screen.getByText('page.viewed')).toBeInTheDocument()
  expect(requestedContactId).toBe(testId(9))
  const time = screen.getByRole('row', { name: /page\.viewed/ }).getByRole('time')
  await expect.element(time).toHaveAttribute('datetime', '2026-01-02T12:00:00Z')
  await screen.getByText('page.viewed').click()
  await expect.element(screen.getByText('"/pricing"', { exact: true })).toBeVisible()
  await expect
    .poll(() => screen.getByText('Occurred at').element().parentElement?.textContent)
    .toContain(formatDateTime('2026-01-02T12:00:00Z', 'en'))
  await expect
    .poll(() => screen.getByText('Recorded at').element().parentElement?.textContent)
    .toContain(formatDateTime('2026-03-04T12:00:00Z', 'en'))
})

const eventsBySwitch = (requested: (string | null)[]) =>
  http.get<{ workspaceId: string }>(getSiteEventsListUrl(':workspaceId'), ({ request }) => {
    const includeMachine = new URL(request.url).searchParams.get('includeMachine')
    requested.push(includeMachine)
    const human = siteEvent({
      id: testId(2),
      subjectId: 's1',
      action: 'message.clicked',
      createdAt: NOW,
      occurredAt: NOW,
    })
    const machine = siteEvent({
      id: testId(1),
      subjectId: 's1',
      action: 'email.opened',
      createdAt: NOW,
      occurredAt: NOW,
    })
    return HttpResponse.json(
      page(
        includeMachine === 'true' ? [machine, human] : [human],
        includeMachine === 'true' ? 2 : 1,
      ),
    )
  })

test('machine events are asked for only once the switch puts the choice in the URL', async () => {
  const requested: (string | null)[] = []
  worker.use(
    getSiteContactsGetMockHandler({ ...ADA, customFields: null }),
    eventsBySwitch(requested),
  )

  const { screen, router } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)
  await screen.getByRole('tab', { name: 'Events' }).click()
  await expect.element(screen.getByText('Clicked a link in a message')).toBeInTheDocument()
  await expect.element(screen.getByText('Opened an email')).not.toBeInTheDocument()
  expect(requested).not.toContain('true')
  await screen.getByRole('switch', { name: 'Show machine events' }).click()

  await expect.element(screen.getByText('Opened an email')).toBeInTheDocument()
  expect(requested.at(-1)).toBe('true')
  await expect.poll(() => router.state.location.search).toEqual({ machine: true })
  expect(router.state.location.pathname).toBe(EVENTS_ROUTE.initialPath)
  router.history.back()
  await expect.element(screen.getByRole('tab', { name: 'Details', selected: true })).toBeVisible()
  router.history.forward()
  await expect.element(screen.getByRole('switch', { name: 'Show machine events' })).toBeChecked()
})

test('shows the city, the locale, the birthday, the country by name and the tags', async () => {
  worker.use(
    getSiteContactsGetMockHandler({
      ...ADA,
      city: 'London',
      locale: 'en-GB',
      birthday: '1815-12-10',
      country: 'US',
      tags: ['vip'],
    }),
    NO_EVENTS,
  )

  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)

  await expect.element(screen.getByText('London', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('en-GB', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('December 10, 1815')).toBeInTheDocument()
  await expect.element(screen.getByText('United States', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('vip', { exact: true })).toBeInTheDocument()
})

const PHOTO = 'https://pixel.test/ada.gif'

test('asks for the photo only after a click, so opening the contact tells its server nothing', async () => {
  const requests = serveRemoteImage(PHOTO)
  worker.use(getSiteContactsGetMockHandler({ ...ADA, avatar: PHOTO }), NO_EVENTS)

  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)

  const show = screen.getByRole('button', { name: 'Show the photo from pixel.test' })
  await expect.element(show).toBeVisible()
  await expect.element(screen.getByRole('img', { name: 'Ada Lovelace' })).not.toBeInTheDocument()
  expect(requests).toEqual([])

  await show.click()

  await expect
    .element(screen.getByRole('img', { name: 'Ada Lovelace' }))
    .toHaveAttribute('src', PHOTO)
  await expect.poll(() => requests).toEqual([PHOTO])
})

test('moving to another contact resets the events page to the first', async () => {
  const contacts = new Map([
    [ADA.id, ADA],
    [testId(10), { ...ADA, id: testId(10), firstName: 'Grace', lastName: 'Hopper' }],
  ])
  const eventRequests: { contactId: string | null; page: string | null }[] = []
  worker.use(
    http.get<{ workspaceId: string; contactId: string }>(
      getSiteContactsGetUrl(':workspaceId', ':contactId'),
      ({ params }) => HttpResponse.json(contacts.get(params.contactId)),
    ),
    http.get<{ workspaceId: string }>(getSiteEventsListUrl(':workspaceId'), ({ request }) => {
      const { searchParams } = new URL(request.url)
      eventRequests.push({
        contactId: searchParams.get('contactId'),
        page: searchParams.get('page'),
      })
      // The server answers in the page size asked for.
      return HttpResponse.json({
        ...page(
          [
            siteEvent({
              id: testId(1),
              subjectId: 's1',
              action: 'page.viewed',
              createdAt: NOW,
              occurredAt: NOW,
            }),
          ],
          25,
        ),
        pageSize: 10,
        totalPages: 3,
      })
    }),
  )

  // The same page instance sees its contactId param change.
  const { screen, router } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)

  await expect.element(screen.getByRole('heading', { name: 'Ada Lovelace' })).toBeInTheDocument()
  await screen.getByRole('tab', { name: 'Events' }).click()
  await screen.getByRole('button', { name: 'Next page' }).click()
  await expect.poll(() => eventRequests.at(-1)).toEqual({ contactId: testId(9), page: '2' })

  await router.navigate({
    to: contactsDetailRoute.to,
    params: { workspaceId: '101', contactId: testId(10) },
  })

  await expect.element(screen.getByRole('heading', { name: 'Grace Hopper' })).toBeInTheDocument()
  await screen.getByRole('tab', { name: 'Events' }).click()
  await expect.poll(() => eventRequests.at(-1)).toEqual({ contactId: testId(10), page: '1' })
})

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
  await expect.element(actions).not.toHaveTextContent('Contact actions')
  await actions.click()
  await expect.element(screen.getByRole('menuitem', { name: 'Export data' })).toBeInTheDocument()
  await expect.element(screen.getByRole('menuitem', { name: 'Erase' })).not.toBeInTheDocument()
})

test('without contacts:export and contacts:erase the profile offers Edit and no actions menu', async () => {
  worker.use(getSiteContactsGetMockHandler(ADA), NO_EVENTS, holding([]))

  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)

  await expect.element(screen.getByRole('link', { name: 'Edit' })).toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Contact actions' }))
    .not.toBeInTheDocument()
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
              'attachment; filename="export.json"; filename*=UTF-8\'\'%D0%90%D0%B4%D0%B0.json',
          },
        }),
    ),
  )

  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)
  await screen.getByRole('button', { name: 'Contact actions' }).click()
  await screen.getByRole('menuitem', { name: 'Export data' }).click()

  await expect.poll(() => saved).toEqual(['Ада.json'])
})

async function heading(contact: SiteContactResource) {
  worker.use(getSiteContactsGetMockHandler(contact), NO_EVENTS)
  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)
  return screen
}

test('falls back from the name to the email, the subject id, the phone and a dash in the heading', async () => {
  const base = { ...ADA, email: '', firstName: '', lastName: '', customFields: null }

  const byEmail = await heading({ ...base, email: 'ada@example.com' })
  await expect
    .element(byEmail.getByRole('heading', { name: 'ada@example.com' }))
    .toBeInTheDocument()

  const bySubject = await heading({ ...base, subjectId: 'user-77' })
  await expect.element(bySubject.getByRole('heading', { name: 'user-77' })).toBeInTheDocument()

  const byPhone = await heading({ ...base, phone: '+14155550100' })
  await expect
    .element(byPhone.getByRole('heading', { name: '+1 415 555 0100' }))
    .toBeInTheDocument()

  const bare = await heading(base)
  await expect.element(bare.getByRole('heading', { name: '-' })).toBeInTheDocument()
})

const BOT: SiteIntegrationResource = {
  discardedAt: null,
  id: testId(9),
  name: 'Acme bot',
  channel: 'telegram',
  provider: 'telegram',
  enabled: true,
  isDefault: false,
  connectionHold: null,
  senderHold: null,
  throughputPerSecond: null,
  config: {
    kind: 'generic',
    providerId: 'telegram',
    channel: 'telegram',
    values: { username: 'acme_bot' },
    address: 'acme_bot',
  },
  inbound: { adapter: 'telegram', values: {}, secretsSet: ['secret'], secretsRetiring: [] },
  lastDeliveryNoticeAt: null,
  warnings: [],
  builtIn: false,
  needsAttention: false,
  inboundAdapters: [],
  revision: 1,
  hookUrl: 'https://app.test/hooks/omik_nine',
  createdAt: NOW,
  updatedAt: NOW,
}

test('lists the Telegram chats of the contact and copies a start link', async () => {
  const bodies: unknown[] = []
  worker.use(
    getSiteContactsGetMockHandler(ADA),
    NO_EVENTS,
    getSiteIntegrationsListMockHandler([BOT]),
    getSiteTelegramListBindingsMockHandler([ACME_BOT_BINDING]),
    http.post<{ workspaceId: string; contactId: string }, IssueTelegramStartLinkInput>(
      getSiteTelegramCreateStartLinkUrl(':workspaceId', ':contactId'),
      recording(bodies, { url: 'https://t.me/acme_bot?start=tok', expiresAt: NOW }),
    ),
  )

  const screen = await openChannels()
  await expect.element(screen.getByText('@acme_bot')).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Copy Telegram link' }).click()

  await expect.element(screen.getByText(/Start link copied/)).toBeInTheDocument()
  expect(bodies).toEqual([{ integrationId: testId(9) }])
})

test("records an opt-out of the contact's Telegram from its section, after confirming", async () => {
  const optOuts: unknown[] = []
  worker.use(
    getSiteContactsGetMockHandler(ADA),
    NO_EVENTS,
    getSiteTelegramListBindingsMockHandler([ACME_BOT_BINDING]),
    getSiteContactConsentsGetMockHandler(
      contactConsent([channelConsent({ channel: 'telegram', destination: '70001' })]),
    ),
    http.post<{ workspaceId: string; contactId: string }, ContactOptOutInput>(
      getSiteContactOptOutsCreateUrl(':workspaceId', ':contactId'),
      recording(optOuts),
    ),
  )

  const screen = await openChannels()
  await expect.element(screen.getByText('@acme_bot')).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Record opt-out' }).click()
  const dialog = screen.getByRole('dialog')
  await expect.element(dialog.getByText(/Only the person can undo an opt-out/)).toBeVisible()
  await dialog.getByRole('button', { name: 'Record opt-out' }).click()

  await expect.element(screen.getByText('Opt-out recorded')).toBeInTheDocument()
  expect(optOuts).toEqual([{ channel: 'telegram', sendingSource: { kind: 'everything' } }])
})

const TEXTER: SiteContactResource = { ...ADA, phone: '+14155550810' }

// The consent read of the texter: its phone's SMS entry, with the fields given.
function texterConsent(fields: Partial<ChannelConsent>) {
  return getSiteContactConsentsGetMockHandler(
    contactConsent([channelConsent({ channel: 'sms', destination: '+14155550810', ...fields })]),
  )
}

test('shows the SMS consent of the contact phone with its evidence, and its opt-out', async () => {
  worker.use(
    getSiteContactsGetMockHandler(TEXTER),
    NO_EVENTS,
    texterConsent({
      state: 'opted_out',
      confirmation: {
        provenance: 'imported',
        wording: 'Text me offers from Acme',
        source: 'checkout form',
        brand: 'Acme',
        confirmedAt: NOW,
        captured: false,
      },
      optOuts: [optOut({ kind: 'everything' }, { via: 'keyword' })],
    }),
  )

  const screen = await openChannels()

  await expect.element(screen.getByRole('heading', { name: 'SMS' })).toBeInTheDocument()
  await expect.element(screen.getByText('Recorded with evidence')).toBeInTheDocument()
  await expect.element(screen.getByText('Text me offers from Acme')).toBeInTheDocument()
  await expect.element(screen.getByText('checkout form')).toBeInTheDocument()
  await expect.element(screen.getByText(/^Opted out of SMS on/)).toBeInTheDocument()
  await expect.element(screen.getByText('How they opted out: Texted STOP')).toBeInTheDocument()
  expect(screen.getByRole('button', { name: 'Record opt-out' }).query()).toBeNull()
})

test('an SMS opt-out recorded before the way was kept says nothing of how', async () => {
  worker.use(
    getSiteContactsGetMockHandler(TEXTER),
    NO_EVENTS,
    texterConsent({
      state: 'opted_out',
      optOuts: [optOut({ kind: 'everything' }, { via: null })],
    }),
  )

  const screen = await openChannels()

  await expect.element(screen.getByText(/^Opted out of SMS on/)).toBeInTheDocument()
  expect(screen.getByText(/^How they opted out/).query()).toBeNull()
})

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

test('a consent texted with START carries no evidence, so it shows no evidence rows', async () => {
  worker.use(
    getSiteContactsGetMockHandler(TEXTER),
    NO_EVENTS,
    texterConsent({
      confirmation: {
        wording: null,
        source: null,
        brand: null,
        provenance: 'keyword',
        confirmedAt: NOW,
        captured: false,
      },
    }),
  )

  const screen = await openChannels()

  await expect.element(settingOf(screen, 'How')).toHaveTextContent('Texted START')
  expect(settingOf(screen, 'Consent wording').query()).toBeNull()
  expect(settingOf(screen, 'Source').query()).toBeNull()
  expect(settingOf(screen, 'Brand').query()).toBeNull()
  await expect.element(screen.getByRole('button', { name: 'Record opt-out' })).toBeInTheDocument()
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

test('an address with no tracking consent shows the default and what it means now', async () => {
  worker.use(getSiteContactsGetMockHandler(ADA), NO_EVENTS, tracking({ effective: 'dont_track' }))

  const screen = await openChannels()

  await expect
    .element(screen.getByRole('heading', { name: 'Engagement tracking' }))
    .toBeInTheDocument()
  await expect.element(screen.getByText('Default: not tracked')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Refuse tracking' })).toBeEnabled()
  await expect.element(screen.getByRole('button', { name: 'Grant tracking' })).toBeEnabled()
})

test('a granted address offers only the refusal', async () => {
  worker.use(
    getSiteContactsGetMockHandler(ADA),
    NO_EVENTS,
    tracking({ state: 'granted', provenance: 'imported', effective: 'track', updatedAt: NOW }),
  )

  const screen = await openChannels()

  await expect.element(screen.getByText('Granted')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Refuse tracking' })).toBeEnabled()
  expect(screen.getByRole('button', { name: 'Grant tracking' }).query()).toBeNull()
})

test('a refused address says who refused it and disables Grant with the reason', async () => {
  worker.use(
    getSiteContactsGetMockHandler(ADA),
    NO_EVENTS,
    tracking({ state: 'denied', provenance: 'manual', effective: 'dont_track', updatedAt: NOW }),
  )

  const screen = await openChannels()
  await screen.getByRole('button', { name: 'Refused' }).click()

  await expect
    .element(screen.getByText('Recorded by a member of the workspace'))
    .toBeInTheDocument()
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

test('a grant the server refuses over a refusal recorded meanwhile says why and reads it', async () => {
  // The refusal is recorded between the page's read and its grant, which the server refuses.
  let standing: Partial<EngagementTrackingConsent> = {}
  worker.use(
    getSiteContactsGetMockHandler(ADA),
    NO_EVENTS,
    http.get<{ workspaceId: string; contactId: string }>(
      getSiteContactConsentsGetUrl(':workspaceId', ':contactId'),
      () =>
        HttpResponse.json(
          contactConsent([
            channelConsent({ engagementTracking: [{ ...ADA_TRACKING, ...standing }] }),
          ]),
        ),
    ),
    http.post<{ workspaceId: string; contactId: string }, SiteRecordEngagementTrackingInput>(
      getSiteEngagementTrackingGrantsCreateUrl(':workspaceId', ':contactId'),
      () => {
        standing = { state: 'denied', provenance: 'imported', effective: 'dont_track' }
        return siteRefusal(409, {
          fields: {},
          form: 'the destination refused tracking, and only the person can lift a refusal',
        })
      },
    ),
  )

  const screen = await openChannels()
  await screen.getByRole('button', { name: 'Grant tracking' }).click()

  await expect
    .element(screen.getByText('Could not record the tracking consent'))
    .toBeInTheDocument()
  await expect.element(screen.getByText(/only the person can lift a refusal/)).toBeInTheDocument()
})

// The consent read of the texter's number on WhatsApp, with the fields given.
function whatsappConsent(fields: Partial<ChannelConsent>) {
  return getSiteContactConsentsGetMockHandler(
    contactConsent([
      channelConsent({ channel: 'whatsapp', destination: '+14155550810', ...fields }),
    ]),
  )
}

test('shows the WhatsApp state of the contact phone and records a WhatsApp opt-out', async () => {
  const optOuts: unknown[] = []
  worker.use(
    getSiteContactsGetMockHandler(TEXTER),
    NO_EVENTS,
    whatsappConsent({
      state: 'may_receive',
      confirmation: {
        provenance: 'imported',
        wording: 'Send me offers on WhatsApp',
        source: 'checkout form',
        brand: 'Acme',
        confirmedAt: NOW,
        captured: false,
      },
    }),
    http.post<{ workspaceId: string; contactId: string }, ContactOptOutInput>(
      getSiteContactOptOutsCreateUrl(':workspaceId', ':contactId'),
      recording(optOuts),
    ),
  )

  const screen = await openChannels()

  await expect.element(screen.getByRole('heading', { name: 'WhatsApp' })).toBeInTheDocument()
  await expect.element(screen.getByText('Send me offers on WhatsApp')).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Record opt-out' }).click()
  const dialog = screen.getByRole('dialog')
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Record opt-out' }).click()
  await expect.element(screen.getByText('Opt-out recorded')).toBeInTheDocument()
  expect(optOuts).toEqual([{ channel: 'whatsapp', sendingSource: { kind: 'everything' } }])
})

test('a number opted out of WhatsApp says so and offers no second opt-out', async () => {
  worker.use(
    getSiteContactsGetMockHandler(TEXTER),
    NO_EVENTS,
    whatsappConsent({
      state: 'opted_out',
      optOuts: [optOut({ kind: 'everything' }, { via: 'manual' })],
    }),
  )

  const screen = await openChannels()

  await expect.element(screen.getByText(/^Opted out of WhatsApp on/)).toBeInTheDocument()
  await expect.element(screen.getByText(/^No WhatsApp consent recorded/)).toBeInTheDocument()
  expect(screen.getByRole('button', { name: 'Record opt-out' }).query()).toBeNull()
})

test('names the source of a WhatsApp opt-out that is not of everything', async () => {
  worker.use(
    getSiteContactsGetMockHandler(TEXTER),
    NO_EVENTS,
    whatsappConsent({ state: 'may_receive', optOuts: [optOut({ kind: 'broadcasts' })] }),
  )

  const screen = await openChannels()

  await expect
    .element(screen.getByText(/^Opted out of some WhatsApp messages on .+: All broadcasts$/))
    .toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Record opt-out' })).toBeInTheDocument()
})

const NUMBER: SiteIntegrationResource = {
  ...BOT,
  id: testId(10),
  name: 'Sales number',
  channel: 'whatsapp',
  provider: 'meta',
  config: {
    kind: 'generic',
    providerId: 'meta',
    channel: 'whatsapp',
    values: { phoneNumberId: '1111111111' },
    address: '1111111111',
  },
}

const WHATSAPP_LINK = { url: 'https://wa.me/14155550100?text=START%20tok', expiresAt: NOW }

test('copies a WhatsApp start link for a contact that has no number yet', async () => {
  const bodies: unknown[] = []
  worker.use(
    getSiteContactsGetMockHandler(ADA),
    NO_EVENTS,
    getSiteIntegrationsListMockHandler([NUMBER]),
    http.post<{ workspaceId: string; contactId: string }, IssueWhatsAppStartLinkInput>(
      getSiteWhatsAppCreateStartLinkUrl(':workspaceId', ':contactId'),
      recording(bodies, WHATSAPP_LINK),
    ),
  )

  const screen = await openChannels()
  await screen.getByRole('button', { name: 'Copy WhatsApp link' }).click()

  await expect.element(screen.getByText(/WhatsApp link copied/)).toBeInTheDocument()
  expect(bodies).toEqual([{ integrationId: testId(10) }])
})

test('offers each WhatsApp number, and says why a link could not be issued', async () => {
  const reason = 'the phone number of this WhatsApp sender is not known yet'
  worker.use(
    getSiteContactsGetMockHandler(TEXTER),
    NO_EVENTS,
    getSiteIntegrationsListMockHandler([
      NUMBER,
      { ...NUMBER, id: testId(11), name: 'Support number' },
    ]),
    whatsappConsent({ state: 'none' }),
    http.post(getSiteWhatsAppCreateStartLinkUrl(':workspaceId', ':contactId'), () =>
      siteRefusal(400, { fields: { integrationId: reason } }),
    ),
  )

  const screen = await openChannels()
  await screen.getByRole('button', { name: 'Copy WhatsApp link' }).click()
  await screen.getByRole('menuitem', { name: 'Support number' }).click()

  await expect.element(screen.getByText('Could not issue the WhatsApp link')).toBeInTheDocument()
  await expect.element(screen.getByText(reason)).toBeInTheDocument()
})
