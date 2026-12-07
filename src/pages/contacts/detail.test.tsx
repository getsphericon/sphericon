import { HttpResponse } from 'msw'
import { beforeEach, expect, test, vi } from 'vitest'
import { page as browserPage } from 'vitest/browser'

import {
  handleSiteConfirmationRequestsCreate,
  handleSiteContactConsentsGet,
  handleSiteContactsDelete,
  handleSiteContactsExport,
  handleSiteContactsGet,
  handleSiteEngagementTrackingCreate,
  handleSiteEventsList,
  handleSiteEventsContactTimeline,
  handleSiteIntegrationsList,
  handleSiteSmsConsentsConfirm,
  handleSiteSmsConsentsOptOut,
  handleSiteTelegramIssueStartLink,
  handleSiteTelegramListBindings,
  handleSiteWorkspacesList,
} from '../../generated/site/msw.gen.ts'
import type {
  ChannelConsent,
  EngagementTrackingConsent,
  Permission,
  SiteContactResource,
  SiteIntegrationResource,
} from '../../generated/site/types.gen.ts'
import { Route as channelsRoute } from '../../routes/workspaces/$workspaceId/contacts/$contactId/channels.tsx'
import { Route as eventsRoute } from '../../routes/workspaces/$workspaceId/contacts/$contactId/events.tsx'
import { Route as contactsDetailRoute } from '../../routes/workspaces/$workspaceId/contacts/$contactId/index.tsx'
import { Route as contactsRoute } from '../../routes/workspaces/$workspaceId/contacts/index.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  channelConsent,
  NO_CONSENT,
  page,
  testId,
  workspace as workspacePayload,
  NO_CONTACT_FIELDS,
} from '../../test/payloads.ts'
import { problem } from '../../test/problem.ts'
import { recording, requestTarget } from '../../test/recording.ts'
import { serveRemoteImage } from '../../test/remoteImage.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { ContactDetailPage, ContactEventsPage, ContactChannelsPage } from './detail.tsx'

const saved = vi.hoisted((): (string | undefined)[] => [])

vi.mock('file-saver', () => ({
  saveAs: (_data: Blob | string, filename?: string) => {
    saved.push(filename)
  },
}))

const mount = routeMount(contactsDetailRoute, {
  workspaceId: '101',
  contactId: testId(9),
})
const DETAIL_ROUTE = {
  ...mount,
  destinations: [
    { route: eventsRoute, ui: <ContactEventsPage /> },
    { route: channelsRoute, ui: <ContactChannelsPage /> },
  ],
}
const EVENTS_ROUTE = routeMount(eventsRoute, { workspaceId: '101', contactId: testId(9) })
const NOW = '2026-01-01T00:00:00Z'

const ADA: SiteContactResource = {
  ...NO_CONTACT_FIELDS,
  id: testId(9),
  revision: 1,
  email: 'ada@example.com',
  firstName: 'Ada',
  lastName: 'Lovelace',
  customFields: { plan: 'pro', seats: 3, flags: { beta: true }, nothing: null },
  tags: [],
  createdAt: NOW,
  updatedAt: NOW,
}

// The page reads the signed-in User's Permissions on every render; tests that care override them.
beforeEach(() => {
  worker.use(
    holding([]),
    handleSiteEventsContactTimeline({ body: { days: [], points: [] } }),
    handleSiteTelegramListBindings({ body: [] }),
    handleSiteContactConsentsGet({ body: NO_CONSENT }),
    handleSiteIntegrationsList({ body: [] }),
  )
})

const NO_EVENTS = handleSiteEventsList({ body: page([]) })

test('shows the contact, its custom fields and its events', async () => {
  worker.use(handleSiteContactsGet({ body: ADA }), NO_EVENTS)

  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)

  await expect.element(screen.getByRole('heading', { name: 'ada@example.com' })).toBeInTheDocument()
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

test('an event filter on the profile URL still opens the contact details', async () => {
  worker.use(handleSiteContactsGet({ body: ADA }))
  const { screen } = await renderWithRouter(
    <ContactDetailPage />,
    withSearch(DETAIL_ROUTE, { page: '2', machine: 'false' }),
  )
  await expect.element(screen.getByText('plan', { exact: true })).toBeVisible()
  await expect
    .element(screen.getByRole('switch', { name: 'Show machine events' }))
    .not.toBeInTheDocument()
})

test('the timeline shows daily counts even when the selected log page is empty', async () => {
  worker.use(
    handleSiteContactsGet({ body: ADA }),
    NO_EVENTS,
    handleSiteEventsContactTimeline(({ request }) => {
      const query = new URL(request.url).searchParams
      expect(query.get('contactId')).toBe(testId(9))
      expect(query.get('includeMachine')).toBe('true')
      expect(query.has('page')).toBe(false)
      return HttpResponse.json({
        days: ['2026-01-01', '2026-01-02'],
        points: [{ day: '2026-01-02', action: 'lesson_completed', count: 7 }],
      })
    }),
  )
  const { screen } = await renderWithRouter(
    <ContactEventsPage />,
    withSearch(EVENTS_ROUTE, { page: '2', machine: 'true' }),
  )
  const timeline = screen.getByRole('table', { name: 'Activity over the last 30 days' })
  await expect.element(timeline.getByRole('rowheader', { name: 'lesson_completed' })).toBeVisible()
  await expect.element(timeline.getByRole('cell', { name: '7' })).toBeVisible()
  const logHeading = screen.getByRole('heading', { name: 'Events', exact: true })
  expect(timeline.element().compareDocumentPosition(logHeading.element())).toBe(
    Node.DOCUMENT_POSITION_FOLLOWING,
  )
})

test('lists the contact events and filters them by contact id', async () => {
  let requestedContactId: string | null = null
  worker.use(
    handleSiteContactsGet({ body: { ...ADA, customFields: null } }),
    handleSiteEventsList(({ request }) => {
      requestedContactId = new URL(request.url).searchParams.get('contactId')
      return HttpResponse.json(
        page([
          {
            id: 'e1',
            subjectId: 's1',
            action: 'page.viewed',
            createdAt: NOW,
            occurredAt: NOW,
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
  await screen.getByText('page.viewed').click()
  await expect.element(screen.getByText('"/pricing"', { exact: true })).toBeVisible()
})

test("the contact's events say what an unsubscribe left and by which email", async () => {
  worker.use(
    handleSiteContactsGet({ body: { ...ADA, customFields: null } }),
    handleSiteEventsList({
      body: page([
        {
          id: 'e1',
          subjectId: 's1',
          contactId: testId(9),
          email: 'ada@example.com',
          action: 'email.unsubscribed',
          properties: { sendingSource: 'automation', automationId: testId(7) },
          emailSubject: 'Day 2: your first lesson',
          tag: null,
          customField: null,
          automation: { id: testId(7), name: 'Onboarding' },
          broadcast: null,
          occurredAt: NOW,
          createdAt: NOW,
        },
      ]),
    }),
  )

  const { screen } = await renderWithRouter(<ContactEventsPage />, EVENTS_ROUTE)

  await expect
    .element(
      screen.getByRole('row', {
        name: /Unsubscribed from "Onboarding" by "Day 2: your first lesson"/,
      }),
    )
    .toBeVisible()
})

const eventsBySwitch = (requested: (string | null)[]) =>
  handleSiteEventsList(({ request }) => {
    const includeMachine = new URL(request.url).searchParams.get('includeMachine')
    requested.push(includeMachine)
    const human = { id: 'e2', subjectId: 's1', action: 'email.clicked', createdAt: NOW }
    const machine = { id: 'e1', subjectId: 's1', action: 'email.opened', createdAt: NOW }
    return HttpResponse.json(
      page(
        includeMachine === 'true' ? [machine, human] : [human],
        includeMachine === 'true' ? 2 : 1,
      ),
    )
  })

test('asks the API for machine events only when the URL says to show them', async () => {
  const requested: (string | null)[] = []
  worker.use(
    handleSiteContactsGet({ body: { ...ADA, customFields: null } }),
    eventsBySwitch(requested),
  )

  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)

  await screen.getByRole('tab', { name: 'Events' }).click()
  await expect.element(screen.getByText('Clicked a link in an email')).toBeInTheDocument()
  await expect.element(screen.getByText('Opened an email')).not.toBeInTheDocument()
  expect(requested.at(-1)).not.toBe('true')
})

test('machine events are shown when the URL asks for them', async () => {
  const requested: (string | null)[] = []
  worker.use(
    handleSiteContactsGet({ body: { ...ADA, customFields: null } }),
    eventsBySwitch(requested),
  )

  const { screen } = await renderWithRouter(
    <ContactEventsPage />,
    withSearch(EVENTS_ROUTE, { machine: 'true' }),
  )

  await expect.element(screen.getByText('Opened an email')).toBeInTheDocument()
  expect(requested.at(-1)).toBe('true')
  await expect.element(screen.getByRole('switch', { name: 'Show machine events' })).toBeChecked()
})

test('the machine events switch puts the choice in the URL', async () => {
  worker.use(handleSiteContactsGet({ body: { ...ADA, customFields: null } }), eventsBySwitch([]))

  const { screen, router } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)
  await screen.getByRole('tab', { name: 'Events' }).click()
  await screen.getByRole('switch', { name: 'Show machine events' }).click()

  await expect.poll(() => router.state.location.search).toEqual({ machine: true })
  expect(router.state.location.pathname).toBe(EVENTS_ROUTE.initialPath)
  router.history.back()
  await expect.element(screen.getByRole('tab', { name: 'Details', selected: true })).toBeVisible()
  router.history.forward()
  await expect.element(screen.getByRole('switch', { name: 'Show machine events' })).toBeChecked()
})

test('shows the city, the locale and the birthday', async () => {
  worker.use(
    handleSiteContactsGet({
      body: { ...ADA, city: 'London', locale: 'en-GB', birthday: '1815-12-10' },
    }),
    NO_EVENTS,
  )

  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)

  await expect.element(screen.getByText('London', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('en-GB', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('December 10, 1815')).toBeInTheDocument()
})

const PHOTO = 'https://pixel.test/ada.gif'

test('asks for the photo only after a click, so opening the contact tells its server nothing', async () => {
  const requests = serveRemoteImage(PHOTO)
  worker.use(handleSiteContactsGet({ body: { ...ADA, avatar: PHOTO } }), NO_EVENTS)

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

test('shows the country by name with its flag', async () => {
  worker.use(handleSiteContactsGet({ body: { ...ADA, country: 'US' } }), NO_EVENTS)

  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)

  await expect.element(screen.getByText('United States', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByRole('img', { name: 'United States' })).toBeInTheDocument()
})

test('a contact with no country has no flag', async () => {
  worker.use(handleSiteContactsGet({ body: { ...ADA, country: null } }), NO_EVENTS)

  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)

  await expect.element(screen.getByText('Country')).toBeInTheDocument()
  await expect.element(screen.getByRole('img')).not.toBeInTheDocument()
})

test('shows an activity error when the events fail to load', async () => {
  worker.use(
    handleSiteContactsGet({ body: ADA }),
    handleSiteEventsList(() => problem(500)),
  )

  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)

  await screen.getByRole('tab', { name: 'Events' }).click()
  await expect.element(screen.getByText('Failed to load activity')).toBeInTheDocument()
})

test('moving to another contact resets the events page to the first', async () => {
  const contacts = new Map([
    [ADA.id, ADA],
    [testId(10), { ...ADA, id: testId(10), email: 'grace@example.com' }],
  ])
  const eventRequests: { contactId: string | null; page: string | null }[] = []
  worker.use(
    handleSiteContactsGet(({ params }) => HttpResponse.json(contacts.get(params.id))),
    handleSiteEventsList(({ request }) => {
      const { searchParams } = new URL(request.url)
      eventRequests.push({
        contactId: searchParams.get('contactId'),
        page: searchParams.get('page'),
      })
      return HttpResponse.json(
        page([{ id: 'e1', subjectId: 's1', action: 'page.viewed', createdAt: NOW }], 25),
      )
    }),
  )

  // The same page instance sees its contactId param change.
  const { screen, router } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)

  await expect.element(screen.getByRole('heading', { name: 'ada@example.com' })).toBeInTheDocument()
  await screen.getByRole('tab', { name: 'Events' }).click()
  await screen.getByRole('button', { name: '2', exact: true }).click()
  await expect.poll(() => eventRequests.at(-1)).toEqual({ contactId: testId(9), page: '2' })

  await router.navigate({
    to: contactsDetailRoute.to,
    params: { workspaceId: '101', contactId: testId(10) },
  })

  await expect
    .element(screen.getByRole('heading', { name: 'grace@example.com' }))
    .toBeInTheDocument()
  await screen.getByRole('tab', { name: 'Events' }).click()
  await expect.poll(() => eventRequests.at(-1)).toEqual({ contactId: testId(10), page: '1' })
})

// The Workspace as the signed-in User sees it, holding the given Permissions.
function holding(permissions: Permission[]) {
  return handleSiteWorkspacesList({
    body: [
      workspacePayload({
        postalAddress: null,
        permissions,
        role: 'member',
        createdAt: NOW,
      }),
    ],
  })
}

test('contacts:export without contacts:erase offers Export data but not Erase', async () => {
  worker.use(handleSiteContactsGet({ body: ADA }), NO_EVENTS, holding(['contacts:export']))

  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)

  await screen.getByRole('button', { name: 'Contact actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Export data' })).toBeInTheDocument()
  await expect.element(screen.getByRole('menuitem', { name: 'Erase' })).not.toBeInTheDocument()
})

test('without contacts:export and contacts:erase the profile offers Edit and no actions menu', async () => {
  worker.use(handleSiteContactsGet({ body: ADA }), NO_EVENTS, holding([]))

  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)

  await expect.element(screen.getByRole('link', { name: 'Edit' })).toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Contact actions' }))
    .not.toBeInTheDocument()
})

test('a narrow profile keeps Edit visible and offers permitted contact actions in a menu', async () => {
  worker.use(handleSiteContactsGet({ body: ADA }), holding(['contacts:erase']))
  await browserPage.viewport(390, 800)
  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)
  await expect.element(screen.getByRole('link', { name: 'Edit' })).toBeVisible()
  await screen.getByRole('button', { name: 'Contact actions' }).click()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Export data' }))
    .not.toBeInTheDocument()
  await screen.getByRole('menuitem', { name: 'Erase' }).click()
  await expect.element(screen.getByRole('dialog')).toBeVisible()
  await expectAccessible()
})

test('contacts:erase erases a contact only after confirming the irreversible action', async () => {
  const erased: string[] = []
  worker.use(
    handleSiteContactsGet({ body: ADA }),
    NO_EVENTS,
    holding(['contacts:erase']),
    handleSiteContactsDelete(({ params }) => {
      erased.push(params.id)
      return new HttpResponse(null, { status: 204 })
    }),
  )

  const { screen, router } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)

  await screen.getByRole('button', { name: 'Contact actions' }).click()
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

test('a member sends a confirmation request after confirming, and is told the email is on its way', async () => {
  const asked: string[] = []
  worker.use(
    handleSiteContactsGet({ body: ADA }),
    NO_EVENTS,
    holding([]),
    handleSiteConfirmationRequestsCreate(({ params }) => {
      asked.push(params.contactId)
      return HttpResponse.json({ status: 'accepted' }, { status: 202 })
    }),
  )

  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)

  await expect
    .element(screen.getByRole('button', { name: 'Send confirmation request' }))
    .not.toBeInTheDocument()
  await screen.getByRole('tab', { name: 'Channels' }).click()
  await screen
    .getByRole('row', { name: /Email ada@example.com/ })
    .getByRole('button', { name: 'Send confirmation request' })
    .click()
  expect(asked).toEqual([])
  await expect.element(screen.getByRole('dialog')).toBeVisible()
  await expectAccessible()
  await screen
    .getByRole('dialog')
    .getByRole('button', { name: 'Send confirmation request' })
    .click()

  await expect.poll(() => asked).toEqual([testId(9)])
  await expect.element(screen.getByText('The confirmation email is on its way')).toBeInTheDocument()
})

test('a contact with no email has no confirmation request', async () => {
  worker.use(handleSiteContactsGet({ body: { ...ADA, email: '' } }), NO_EVENTS, holding([]))

  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)

  await screen.getByRole('tab', { name: 'Channels' }).click()
  await expect.element(screen.getByRole('heading', { level: 1 })).toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Send confirmation request' }))
    .not.toBeInTheDocument()
})

test('exporting a contact saves the document under the filename the server suggested', async () => {
  worker.use(
    handleSiteContactsGet({ body: ADA }),
    NO_EVENTS,
    holding(['contacts:export']),
    handleSiteContactsExport(() =>
      HttpResponse.json(
        { id: testId(9) },
        {
          headers: {
            'Content-Disposition':
              'attachment; filename="export.json"; filename*=UTF-8\'\'%D0%90%D0%B4%D0%B0.json',
          },
        },
      ),
    ),
  )

  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)
  await screen.getByRole('button', { name: 'Contact actions' }).click()
  await screen.getByRole('menuitem', { name: 'Export data' }).click()

  await expect.poll(() => saved).toEqual(['Ада.json'])
})

async function heading(contact: SiteContactResource) {
  worker.use(handleSiteContactsGet({ body: contact }), NO_EVENTS)
  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)
  return screen
}

test('falls back from the email to the subject id, the phone and a dash in the heading', async () => {
  const base = { ...ADA, email: '', firstName: '', lastName: '', customFields: null }

  const bySubject = await heading({ ...base, subjectId: 'user-77' })
  await expect.element(bySubject.getByRole('heading', { name: 'user-77' })).toBeInTheDocument()

  const byPhone = await heading({ ...base, phone: '+14155550100' })
  await expect
    .element(byPhone.getByRole('heading', { name: '+1 415 555 0100' }))
    .toBeInTheDocument()

  const bare = await heading(base)
  await expect.element(bare.getByRole('heading', { name: '—' })).toBeInTheDocument()
})

test('lists the tags of the contact', async () => {
  worker.use(
    handleSiteContactsGet({ body: { ...ADA, customFields: null, tags: ['vip', 'beta'] } }),
    NO_EVENTS,
  )

  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)

  await expect.element(screen.getByText('vip', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('beta', { exact: true })).toBeInTheDocument()
})

const BOT: SiteIntegrationResource = {
  discardedAt: null,
  id: testId(9),
  name: 'Acme bot',
  channel: 'telegram',
  provider: 'telegram',
  enabled: true,
  isDefault: false,
  maxPerSecond: null,
  maxPerDay: null,
  providerLimit: {
    perSecond: { limit: 30, source: 'provider' },
    perDay: { limit: null, source: null },
    sentLast24h: 0,
    warnings: [],
  },
  config: { kind: 'telegram', token: '', botId: 7000000001, username: 'acme_bot' },
  preset: 'telegram',
  params: {},
  secretsSet: ['secret'],
  secretsRetiring: [],
  revision: 1,
  hookUrl: 'https://app.test/hooks/omik_nine',
  createdAt: NOW,
  updatedAt: NOW,
}

test('lists the Telegram chats of the contact and copies a start link', async () => {
  const bodies: unknown[] = []
  worker.use(
    handleSiteContactsGet({ body: ADA }),
    NO_EVENTS,
    handleSiteIntegrationsList({ body: [BOT] }),
    handleSiteTelegramListBindings({
      body: [
        {
          id: testId(1),
          integrationId: testId(9),
          integrationName: 'Acme bot',
          botUsername: 'acme_bot',
          boundAt: NOW,
        },
      ],
    }),
    handleSiteTelegramIssueStartLink(
      recording(bodies, { url: 'https://t.me/acme_bot?start=tok', expiresAt: NOW }),
    ),
  )

  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)
  await screen.getByRole('tab', { name: 'Channels' }).click()
  await expect.element(screen.getByText('@acme_bot')).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Copy Telegram link' }).click()

  await expect.element(screen.getByText(/Start link copied/)).toBeInTheDocument()
  expect(bodies).toEqual([{ integrationId: testId(9) }])
})

const TEXTER: SiteContactResource = { ...ADA, phone: '+14155550810' }

// The consent read of the texter: its phone's SMS entry, with the fields given.
function texterConsent(fields: Partial<ChannelConsent>) {
  return handleSiteContactConsentsGet({
    body: {
      channels: [channelConsent({ channel: 'sms', destination: '+14155550810', ...fields })],
    },
  })
}

test('shows the SMS consent of the contact phone with its evidence, and its opt-out', async () => {
  worker.use(
    handleSiteContactsGet({ body: TEXTER }),
    NO_EVENTS,
    texterConsent({
      state: 'opted_out',
      confirmation: {
        provenance: 'imported',
        wording: 'Text me offers from Acme',
        source: 'checkout form',
        brand: 'Acme',
        confirmedAt: NOW,
      },
      optOuts: [
        {
          sendingSource: { kind: 'everything' },
          optedOutAt: NOW,
          via: 'keyword',
          message: null,
        },
      ],
    }),
  )

  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)
  await screen.getByRole('tab', { name: 'Channels' }).click()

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
    handleSiteContactsGet({ body: TEXTER }),
    NO_EVENTS,
    texterConsent({
      state: 'opted_out',
      optOuts: [
        { sendingSource: { kind: 'everything' }, optedOutAt: NOW, via: null, message: null },
      ],
    }),
  )

  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)
  await screen.getByRole('tab', { name: 'Channels' }).click()

  await expect.element(screen.getByText(/^Opted out of SMS on/)).toBeInTheDocument()
  expect(screen.getByText(/^How they opted out/).query()).toBeNull()
})

test('records SMS consent with its evidence and an SMS opt-out', async () => {
  const consents: unknown[] = []
  const optOutRequests: string[] = []
  worker.use(
    handleSiteContactsGet({ body: TEXTER }),
    NO_EVENTS,
    texterConsent({ state: 'needs_confirmation' }),
    handleSiteSmsConsentsConfirm(recording(consents, { phone: '+14155550810' })),
    handleSiteSmsConsentsOptOut(({ request }) => {
      optOutRequests.push(requestTarget(request))
      return HttpResponse.json({
        phone: '+14155550810',
        optOut: { via: 'manual', optedOutAt: NOW },
      })
    }),
  )

  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)
  await screen.getByRole('tab', { name: 'Channels' }).click()
  await expect.element(screen.getByText(/^No SMS consent recorded/)).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Record consent' }).click()
  await screen.getByLabelText(/^Consent wording/).fill('  Text me offers  ')
  await screen.getByLabelText(/^Source/).fill('phone call')
  await screen.getByLabelText(/^Brand/).fill('Acme')
  await expectAccessible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Record consent' }).click()
  await expect.element(screen.getByText('SMS consent recorded')).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Record opt-out' }).click()
  await expect.element(screen.getByRole('dialog')).toBeVisible()
  await expectAccessible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Record opt-out' }).click()

  await expect.element(screen.getByText('SMS opt-out recorded')).toBeInTheDocument()
  // The evidence goes as typed: the server trims it.
  expect(consents).toEqual([{ wording: '  Text me offers  ', source: 'phone call', brand: 'Acme' }])
  expect(optOutRequests).toEqual([`POST /site/workspaces/101/contacts/${testId(9)}/sms-opt-outs`])
})

test('a consent texted with START carries no evidence, so its evidence rows show a dash', async () => {
  worker.use(
    handleSiteContactsGet({ body: TEXTER }),
    NO_EVENTS,
    texterConsent({
      confirmation: {
        wording: null,
        source: null,
        brand: null,
        provenance: 'keyword',
        confirmedAt: NOW,
      },
    }),
  )

  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)
  await screen.getByRole('tab', { name: 'Channels' }).click()

  await expect.element(screen.getByRole('row', { name: 'How Texted START' })).toBeInTheDocument()
  await expect.element(screen.getByRole('row', { name: 'Consent wording —' })).toBeInTheDocument()
  await expect.element(screen.getByRole('row', { name: 'Source —' })).toBeInTheDocument()
  await expect.element(screen.getByRole('row', { name: 'Brand —' })).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Record opt-out' })).toBeInTheDocument()
})

const ADA_TRACKING: EngagementTrackingConsent = {
  provenance: null,
  updatedAt: null,
  channel: 'email',
  destination: 'ada@example.com',
  state: 'default',
  effective: 'track',
}

function tracking(consent: Partial<EngagementTrackingConsent>) {
  return handleSiteContactConsentsGet({
    body: { channels: [channelConsent({ engagementTracking: [{ ...ADA_TRACKING, ...consent }] })] },
  })
}

test('an address with no tracking consent shows the default and what it means now', async () => {
  worker.use(handleSiteContactsGet({ body: ADA }), NO_EVENTS, tracking({ effective: 'dont_track' }))

  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)
  await screen.getByRole('tab', { name: 'Channels' }).click()

  await expect
    .element(screen.getByRole('heading', { name: 'Engagement tracking' }))
    .toBeInTheDocument()
  await expect.element(screen.getByText('Default: not tracked')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Refuse tracking' })).toBeEnabled()
  await expect.element(screen.getByRole('button', { name: 'Grant tracking' })).toBeEnabled()
})

test('a granted address offers only the refusal', async () => {
  worker.use(
    handleSiteContactsGet({ body: ADA }),
    NO_EVENTS,
    tracking({ state: 'granted', provenance: 'imported', effective: 'track', updatedAt: NOW }),
  )

  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)
  await screen.getByRole('tab', { name: 'Channels' }).click()

  await expect.element(screen.getByText('Granted')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Refuse tracking' })).toBeEnabled()
  expect(screen.getByRole('button', { name: 'Grant tracking' }).query()).toBeNull()
})

test('a refused address says who refused it and disables Grant with the reason', async () => {
  worker.use(
    handleSiteContactsGet({ body: ADA }),
    NO_EVENTS,
    tracking({ state: 'denied', provenance: 'manual', effective: 'dont_track', updatedAt: NOW }),
  )

  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)
  await screen.getByRole('tab', { name: 'Channels' }).click()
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
    handleSiteContactsGet({ body: ADA }),
    NO_EVENTS,
    tracking({}),
    handleSiteEngagementTrackingCreate(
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

  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)
  await screen.getByRole('tab', { name: 'Channels' }).click()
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
  expect(bodies).toEqual([{ channel: 'email', destination: 'ada@example.com', state: 'denied' }])
})

test('a grant the server refuses over a refusal recorded meanwhile says why and reads it', async () => {
  // The refusal is recorded between the page's read and its grant, which the server refuses.
  let standing: Partial<EngagementTrackingConsent> = {}
  worker.use(
    handleSiteContactsGet({ body: ADA }),
    NO_EVENTS,
    handleSiteContactConsentsGet(() =>
      HttpResponse.json({
        channels: [channelConsent({ engagementTracking: [{ ...ADA_TRACKING, ...standing }] })],
      }),
    ),
    handleSiteEngagementTrackingCreate(() => {
      standing = { state: 'denied', provenance: 'imported', effective: 'dont_track' }
      return problem(409, {
        title: 'Conflict',
        detail: 'the destination refused tracking, and only the person can lift a refusal',
      })
    }),
  )

  const { screen } = await renderWithRouter(<ContactDetailPage />, DETAIL_ROUTE)
  await screen.getByRole('tab', { name: 'Channels' }).click()
  await screen.getByRole('button', { name: 'Grant tracking' }).click()

  await expect
    .element(screen.getByText('Could not record the tracking consent'))
    .toBeInTheDocument()
  await expect.element(screen.getByText(/only the person can lift a refusal/)).toBeInTheDocument()
})
