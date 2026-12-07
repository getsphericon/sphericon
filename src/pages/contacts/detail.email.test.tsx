import { HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import {
  handleSiteAutomationsGet,
  handleSiteAutomationsList,
  handleSiteBroadcastsGet,
  handleSiteConfirmationRequestsCreate,
  handleSiteContactConsentsGet,
  handleSiteContactOptOutsCreate,
  handleSiteContactsGet,
  handleSiteIntegrationsList,
  handleSiteTelegramListBindings,
} from '../../generated/site/msw.gen.ts'
import type {
  ChannelConsent,
  SiteAutomationResource,
  SiteContactResource,
  StandingOptOut,
} from '../../generated/site/types.gen.ts'
import { Route as channelsRoute } from '../../routes/workspaces/$workspaceId/contacts/$contactId/channels.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  broadcastSummary,
  channelConsent,
  NO_CONTACT_FIELDS,
  page,
  stepId,
  testId,
  TIMESTAMPS,
} from '../../test/payloads.ts'
import { problem } from '../../test/problem.ts'
import { requestTarget } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { ContactChannelsPage } from './detail.tsx'

// The email section of a Contact's Channels tab (ADR 0141, ADR 0213): the address's Channel state
// with its details, its Confirmation, its standing opt-outs and the actions on it.

const CHANNELS_ROUTE = routeMount(channelsRoute, { workspaceId: '101', contactId: testId(9) })
const NOW = '2026-01-01T00:00:00Z'

const ADA: SiteContactResource = {
  ...NO_CONTACT_FIELDS,
  id: testId(9),
  revision: 1,
  email: 'ada@example.com',
  firstName: 'Ada',
  lastName: 'Lovelace',
  customFields: {},
  tags: [],
  createdAt: NOW,
  updatedAt: NOW,
}

beforeEach(() => {
  worker.use(
    handleSiteContactsGet({ body: ADA }),
    handleSiteTelegramListBindings({ body: [] }),
    handleSiteIntegrationsList({ body: [] }),
  )
})

// The consent read of Ada: her address's email entry, with the fields given.
function emailConsent(fields: Partial<ChannelConsent> = {}) {
  return handleSiteContactConsentsGet({ body: { channels: [channelConsent(fields)] } })
}

async function renderChannels() {
  return renderWithRouter(<ContactChannelsPage />, CHANNELS_ROUTE)
}

test('an address a Broadcast reaches reads Can receive, with what that means on demand', async () => {
  worker.use(emailConsent())

  const { screen } = await renderChannels()

  await expect.element(screen.getByRole('heading', { name: 'Email' })).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Can receive' }).click()
  await expect.element(screen.getByText('Broadcasts reach this address')).toBeInTheDocument()
  await expectAccessible()
})

test('an address waiting for its Confirmation says so', async () => {
  worker.use(emailConsent({ state: 'needs_confirmation' }))

  const { screen } = await renderChannels()

  await screen.getByRole('button', { name: 'Needs confirmation' }).click()
  await expect
    .element(screen.getByText('No broadcast reaches this address until the person confirms it'))
    .toBeInTheDocument()
})

test('an opted-out address says in its details what it opted out of and since when', async () => {
  worker.use(
    emailConsent({
      state: 'opted_out',
      optOuts: [
        {
          sendingSource: { kind: 'broadcasts' },
          optedOutAt: '2026-03-04T10:00:00Z',
          via: 'link',
          message: null,
        },
      ],
    }),
  )

  const { screen } = await renderChannels()

  await screen.getByRole('button', { name: 'Opted out' }).click()
  const details = screen.getByRole('dialog')
  await expect.element(details.getByText('Opted out of all broadcasts')).toBeInTheDocument()
  await expect.element(details.getByText(/^Since .*2026/)).toBeInTheDocument()
})

test('an opt-out of everything wins over one of Broadcasts in the details', async () => {
  worker.use(
    emailConsent({
      state: 'opted_out',
      optOuts: [
        { sendingSource: { kind: 'broadcasts' }, optedOutAt: NOW, via: 'link', message: null },
        { sendingSource: { kind: 'everything' }, optedOutAt: NOW, via: 'manual', message: null },
      ],
    }),
  )

  const { screen } = await renderChannels()

  await screen.getByRole('button', { name: 'Opted out' }).click()
  await expect
    .element(screen.getByRole('dialog').getByText('Opted out of everything'))
    .toBeInTheDocument()
})

test('a suppressed address says in its details why and since when', async () => {
  worker.use(
    emailConsent({
      state: 'suppressed',
      suppression: { reason: 'bounce', suppressedAt: '2026-03-04T10:00:00Z' },
    }),
  )

  const { screen } = await renderChannels()

  await screen.getByRole('button', { name: 'Suppressed' }).click()
  const details = screen.getByRole('dialog')
  await expect.element(details.getByText('Cause: Bounced')).toBeInTheDocument()
  await expect.element(details.getByText(/^Since .*2026/)).toBeInTheDocument()
})

test('the Confirmation shows how and when, and its evidence when it carries some', async () => {
  worker.use(
    emailConsent({
      confirmation: {
        provenance: 'imported',
        wording: 'Send me the Acme newsletter',
        source: 'checkout form',
        brand: 'Acme',
        confirmedAt: NOW,
      },
    }),
  )

  const { screen } = await renderChannels()

  await expect.element(screen.getByRole('row', { name: /^Confirmed \S/ })).toBeInTheDocument()
  await expect
    .element(screen.getByRole('row', { name: 'How Recorded with evidence' }))
    .toBeVisible()
  await expect
    .element(screen.getByRole('row', { name: 'Consent wording Send me the Acme newsletter' }))
    .toBeVisible()
  await expect.element(screen.getByRole('row', { name: 'Source checkout form' })).toBeVisible()
  await expect.element(screen.getByRole('row', { name: 'Brand Acme' })).toBeVisible()
})

test('a Confirmation without evidence shows no evidence rows', async () => {
  worker.use(
    emailConsent({
      confirmation: {
        provenance: 'double_opt_in',
        wording: null,
        source: null,
        brand: null,
        confirmedAt: NOW,
      },
    }),
  )

  const { screen } = await renderChannels()

  await expect.element(screen.getByRole('row', { name: 'How Double opt-in' })).toBeVisible()
  expect(screen.getByRole('row', { name: /^Consent wording/ }).query()).toBeNull()
  expect(screen.getByRole('row', { name: /^Source/ }).query()).toBeNull()
})

test('an address with no Confirmation says so', async () => {
  worker.use(emailConsent())

  const { screen } = await renderChannels()

  await expect.element(screen.getByText('No confirmation recorded')).toBeVisible()
})

const AUTOMATION_ID = testId(6)
const BROADCAST_ID = testId(5)

// The Workspace's Automation an opt-out names.
const WELCOME_SERIES: SiteAutomationResource = {
  archivedAt: null,
  id: AUTOMATION_ID,
  name: 'Welcome series',
  status: 'active',
  live: {
    number: 1,
    trigger: {
      kind: 'event',
      action: 'contact.created',
      entryPolicy: 'once',
      cooldownHours: 1,
      enrollmentKey: '',
    },
    exitEvents: [],
    goalEvent: null,
    steps: { id: stepId(1), steps: [] },
  },
  draft: null,
  revision: 1,
  ...TIMESTAMPS,
}

// The Workspace's Automation and Broadcast an opt-out names, read by their ids.
function serveSenders() {
  worker.use(
    handleSiteBroadcastsGet({ body: broadcastSummary({ id: BROADCAST_ID, name: 'Spring sale' }) }),
    handleSiteAutomationsGet({ body: WELCOME_SERIES }),
  )
}

const ONLY_THE_PERSON = 'Only the person can undo an opt-out'

test('an address that left only an Automation can receive, with the opt-out listed under it', async () => {
  serveSenders()
  worker.use(
    emailConsent({
      state: 'may_receive',
      optOuts: [
        {
          sendingSource: { kind: 'automation', automationId: AUTOMATION_ID },
          optedOutAt: NOW,
          via: 'link',
          message: { broadcastId: null, automationId: AUTOMATION_ID },
        },
      ],
    }),
  )

  const { screen } = await renderChannels()

  await screen.getByRole('button', { name: 'Can receive' }).click()
  await expect
    .element(screen.getByRole('dialog').getByText('Broadcasts reach this address'))
    .toBeVisible()
  const row = screen.getByRole('row', {
    name: /^Welcome series .* Unsubscribe link Welcome series$/,
  })
  await expect.element(row).toBeVisible()
  await expect
    .element(row.getByRole('link', { name: 'Welcome series' }).first())
    .toHaveAttribute('href', `/workspaces/101/automations/${AUTOMATION_ID}/report`)
  await expect.element(screen.getByText(ONLY_THE_PERSON)).toBeVisible()
  await expectAccessible()
})

test('each opt-out row names its source, how, and its message, a dash where there is none', async () => {
  serveSenders()
  worker.use(
    emailConsent({
      state: 'opted_out',
      optOuts: [
        { sendingSource: { kind: 'everything' }, optedOutAt: NOW, via: 'manual', message: null },
        {
          sendingSource: { kind: 'broadcasts' },
          optedOutAt: NOW,
          via: 'one_click',
          message: { broadcastId: BROADCAST_ID, automationId: null },
        },
      ],
    }),
  )

  const { screen } = await renderChannels()

  await expect
    .element(screen.getByRole('row', { name: /^Everything .* Recorded by hand —$/ }))
    .toBeVisible()
  const broadcasts = screen.getByRole('row', {
    name: /^All broadcasts .* One-click unsubscribe Spring sale$/,
  })
  await expect.element(broadcasts).toBeVisible()
  await expect
    .element(broadcasts.getByRole('link', { name: 'Spring sale' }))
    .toHaveAttribute('href', `/workspaces/101/broadcasts/email/${BROADCAST_ID}/report`)
  await expect.element(screen.getByText(ONLY_THE_PERSON)).toBeVisible()
})

test('an opt-out recorded before the way was kept shows a dash for how', async () => {
  worker.use(
    emailConsent({
      state: 'opted_out',
      optOuts: [
        { sendingSource: { kind: 'everything' }, optedOutAt: NOW, via: null, message: null },
      ],
    }),
  )

  const { screen } = await renderChannels()

  await expect.element(screen.getByRole('row', { name: /^Everything .* — —$/ })).toBeVisible()
})

test('with no opt-out standing there is no opt-out table and no line on undoing one', async () => {
  worker.use(
    emailConsent({
      state: 'suppressed',
      suppression: { reason: 'complaint', suppressedAt: NOW },
    }),
  )

  const { screen } = await renderChannels()

  await expect.element(screen.getByRole('button', { name: 'Suppressed' })).toBeVisible()
  expect(screen.getByRole('columnheader', { name: 'Opted out of' }).query()).toBeNull()
  expect(screen.getByText(ONLY_THE_PERSON).query()).toBeNull()
})

test('the section sends a confirmation request after confirming, and the address row has none', async () => {
  const asked: string[] = []
  worker.use(
    emailConsent({ state: 'needs_confirmation' }),
    handleSiteConfirmationRequestsCreate(({ params }) => {
      asked.push(params.contactId)
      return HttpResponse.json({ status: 'accepted' }, { status: 202 })
    }),
  )

  const { screen } = await renderChannels()

  await expect.element(screen.getByRole('heading', { name: 'Email' })).toBeVisible()
  expect(
    screen
      .getByRole('row', { name: /^Email ada@example.com/ })
      .getByRole('button', { name: 'Send confirmation request' })
      .query(),
  ).toBeNull()
  await screen.getByRole('button', { name: 'Send confirmation request' }).click()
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

test('a Contact without an email address has no email section', async () => {
  worker.use(
    handleSiteContactsGet({ body: { ...ADA, email: '' } }),
    handleSiteContactConsentsGet({
      body: { channels: [channelConsent({ channel: 'sms', destination: '+14155550810' })] },
    }),
  )

  const { screen } = await renderChannels()

  await expect.element(screen.getByRole('heading', { name: 'SMS' })).toBeVisible()
  expect(screen.getByRole('heading', { name: 'Email' }).query()).toBeNull()
  expect(screen.getByRole('button', { name: 'Send confirmation request' }).query()).toBeNull()
})

test('a name that fails to load shows a dash and leaves the rest of the section', async () => {
  worker.use(
    handleSiteAutomationsGet(() => problem(404, { title: 'Not found' })),
    emailConsent({
      state: 'may_receive',
      optOuts: [
        {
          sendingSource: { kind: 'automation', automationId: AUTOMATION_ID },
          optedOutAt: NOW,
          via: 'link',
          message: null,
        },
      ],
    }),
  )

  const { screen } = await renderChannels()

  await expect.element(screen.getByRole('row', { name: /^— .* Unsubscribe link —$/ })).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Can receive' })).toBeVisible()
  await expect.element(screen.getByText(ONLY_THE_PERSON)).toBeVisible()
})

// The consent read of Ada, which lists the opt-out the page records once its request is seen.
function recordingOptOut(recorded: StandingOptOut) {
  const bodies: unknown[] = []
  const targets: string[] = []
  worker.use(
    handleSiteContactConsentsGet(() =>
      HttpResponse.json({
        channels: [channelConsent({ optOuts: bodies.length > 0 ? [recorded] : [] })],
      }),
    ),
    handleSiteContactOptOutsCreate(async ({ request }) => {
      bodies.push(await request.json())
      return HttpResponse.json({ channels: [channelConsent({ optOuts: [recorded] })] })
    }),
    handleSiteAutomationsList(({ request }) => {
      targets.push(requestTarget(request))
      return HttpResponse.json(page([WELCOME_SERIES]))
    }),
  )
  return { bodies, targets }
}

test('Record opt-out offers each scope, asks first, and the new row appears in the section', async () => {
  serveSenders()
  const { bodies, targets } = recordingOptOut({
    sendingSource: { kind: 'automation', automationId: AUTOMATION_ID },
    optedOutAt: NOW,
    via: 'manual',
    message: null,
  })

  const { screen } = await renderChannels()

  await screen.getByRole('button', { name: 'Record opt-out' }).click()
  const menu = screen.getByRole('menu')
  await expect.element(menu.getByRole('menuitem', { name: 'All broadcasts' })).toBeVisible()
  await expect.element(menu.getByRole('menuitem', { name: 'Everything' })).toBeVisible()
  await menu.getByRole('menuitem', { name: 'Welcome series' }).click()
  const dialog = screen.getByRole('dialog')
  await expect.element(dialog.getByText(/Only the person can undo an opt-out/)).toBeVisible()
  await expect.element(dialog.getByText(/enrollment in it ends/)).toBeVisible()
  expect(bodies).toEqual([])
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Record opt-out' }).click()

  await expect.element(screen.getByText('Opt-out recorded')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('row', { name: /^Welcome series .* Recorded by hand —$/ }))
    .toBeVisible()
  expect(bodies).toEqual([
    { channel: 'email', sendingSource: { kind: 'automation', automationId: AUTOMATION_ID } },
  ])
  // Only the unarchived Automations that send email are offered: the list keeps them.
  expect(new Set(targets)).toEqual(
    new Set(['GET /site/workspaces/101/automations?sendsEmail=true&pageSize=100']),
  )
})

test('an opt-out of all broadcasts is recorded as one, after its confirmation', async () => {
  const { bodies } = recordingOptOut({
    sendingSource: { kind: 'broadcasts' },
    optedOutAt: NOW,
    via: 'manual',
    message: null,
  })

  const { screen } = await renderChannels()

  await screen.getByRole('button', { name: 'Record opt-out' }).click()
  await screen.getByRole('menuitem', { name: 'All broadcasts' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Record opt-out' }).click()

  await expect
    .element(screen.getByRole('row', { name: /^All broadcasts .* Recorded by hand —$/ }))
    .toBeVisible()
  expect(bodies).toEqual([{ channel: 'email', sendingSource: { kind: 'broadcasts' } }])
})

test('a scope the address already left is not offered again', async () => {
  serveSenders()
  worker.use(
    handleSiteAutomationsList({ body: page([WELCOME_SERIES]) }),
    emailConsent({
      state: 'opted_out',
      optOuts: [
        { sendingSource: { kind: 'broadcasts' }, optedOutAt: NOW, via: 'link', message: null },
        {
          sendingSource: { kind: 'automation', automationId: AUTOMATION_ID },
          optedOutAt: NOW,
          via: 'link',
          message: null,
        },
      ],
    }),
  )

  const { screen } = await renderChannels()

  await screen.getByRole('button', { name: 'Record opt-out' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Everything' })).toBeVisible()
  expect(screen.getByRole('menuitem', { name: 'All broadcasts' }).query()).toBeNull()
  expect(screen.getByRole('menuitem', { name: 'Welcome series' }).query()).toBeNull()
})

test('an address that opted out of everything offers no Record opt-out', async () => {
  worker.use(
    emailConsent({
      state: 'opted_out',
      optOuts: [
        { sendingSource: { kind: 'everything' }, optedOutAt: NOW, via: 'link', message: null },
      ],
    }),
  )

  const { screen } = await renderChannels()

  await expect.element(screen.getByRole('button', { name: 'Opted out' })).toBeVisible()
  expect(screen.getByRole('button', { name: 'Record opt-out' }).query()).toBeNull()
})
