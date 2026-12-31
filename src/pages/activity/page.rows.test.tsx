import { expect, test, vi } from 'vitest'

import { BroadcastChannel } from '../../generated/site-orval/models.ts'
import type {
  SiteEventBroadcastReference,
  SiteEventReference,
  SiteEventResource,
} from '../../generated/site-orval/models.ts'
import {
  getSiteEventsActionsMockHandler,
  getSiteEventsListMockHandler,
} from '../../generated/site-orval/site-events/site-events.msw.ts'
import { showPage } from '../../i18n.ts'
import { Route as activityRoute } from '../../routes/workspaces/$workspaceId/activity.tsx'
import { Route as automationReportRoute } from '../../routes/workspaces/$workspaceId/automations_/$automationId/report.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { eventActions, page, siteEvent, testId } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { broadcastRoutes } from '../../utils/broadcastRoutes.ts'
import { ActivityPage } from './page.tsx'

const WORKSPACE_ID = '101'
const mount = routeMount(activityRoute, { workspaceId: WORKSPACE_ID })

// An Event as the feed answers it: what its row names comes resolved by the server, none unless
// a test spreads it in.
const event = (id: string, action: string, properties: Record<string, unknown>) =>
  siteEvent({ id, subjectId: `s:${id}`, action, properties })

// The vip Tag, the plan field named Plan, the Onboarding Automation and the Launch Broadcast as the
// Workspace has them; a Tag or a field it no longer has keeps the name or the key the Event recorded.
const vip: SiteEventReference = { id: testId(1), name: 'vip' }
const plan: SiteEventReference = { id: testId(1), name: 'Plan' }
const onboarding: SiteEventReference = { id: testId(7), name: 'Onboarding' }
const launch: SiteEventBroadcastReference = { id: testId(5), name: 'Launch', channel: 'email' }

function serve(...items: SiteEventResource[]) {
  worker.use(
    getSiteEventsActionsMockHandler(eventActions()),
    getSiteEventsListMockHandler(page(items)),
  )
}

test('a Tag change names the Tag, linked while it exists', async () => {
  serve(
    { ...event(testId(1), 'contact.tagged', { tag: 'vip' }), tag: vip },
    { ...event(testId(2), 'contact.untagged', { tag: 'gone' }), tag: { id: null, name: 'gone' } },
  )
  const { screen } = await renderWithRouter(<ActivityPage />, mount)

  await expect.element(screen.getByRole('link', { name: '"vip"' })).toBeVisible()
  await expectAccessible()
  await expect.element(screen.getByRole('row', { name: /Untagged "gone"/ })).toBeVisible()
  await expect.element(screen.getByRole('link', { name: '"gone"' })).not.toBeInTheDocument()
})

test.each([
  ['en', 'Email address verified'],
  ['es', 'Dirección de correo verificada'],
  ['ru', 'Адрес email проверен'],
])('a verified address is worded in %s', async (language, words) => {
  serve(event(testId(1), 'email.verified', { via: 'server' }))
  vi.stubGlobal('__APP_LOCALE__', language)
  await showPage({ recipient: false })
  try {
    const { screen } = await renderWithRouter(<ActivityPage />, mount)

    await expect.element(screen.getByText(words)).toBeVisible()
  } finally {
    vi.unstubAllGlobals()
    await showPage({ recipient: false })
  }
})

test('a Custom field change names the field by its name, and a clear says so', async () => {
  serve(
    {
      ...event(testId(1), 'contact.field_changed', {
        fieldKind: 'custom',
        customFieldKey: 'plan',
        operation: 'set',
        newValue: 'pro',
      }),
      customField: plan,
    },
    {
      ...event(testId(2), 'contact.field_changed', {
        fieldKind: 'custom',
        customFieldKey: 'plan',
        operation: 'cleared',
      }),
      customField: plan,
    },
  )
  const { screen } = await renderWithRouter(<ActivityPage />, mount)

  await expect.element(screen.getByText('Set Plan to "pro"')).toBeVisible()
  await expect.element(screen.getByText('Cleared Plan')).toBeVisible()
})

test('a Custom field no longer defined is named by its key, its value as JSON', async () => {
  serve({
    ...event(testId(1), 'contact.field_changed', {
      fieldKind: 'custom',
      customFieldKey: 'seats',
      operation: 'set',
      newValue: 4,
    }),
    customField: { id: null, name: 'seats' },
  })
  const { screen } = await renderWithRouter(<ActivityPage />, mount)

  await expect.element(screen.getByText('Set seats to "4"')).toBeVisible()
})

test('an Enrollment names its Automation, and one that is gone by the words of its action', async () => {
  serve(
    {
      ...event(testId(1), 'automation.goal_reached', { automationId: testId(7) }),
      automation: onboarding,
    },
    event(testId(2), 'automation.exited', { automationId: testId(8) }),
    {
      ...event(testId(3), 'automation.enrolled', { automationId: testId(7) }),
      automation: onboarding,
    },
    {
      ...event(testId(4), 'automation.completed', { automationId: testId(7) }),
      automation: onboarding,
    },
  )
  const { screen } = await renderWithRouter(<ActivityPage />, mount)

  const linked = (row: RegExp) =>
    screen.getByRole('row', { name: row }).getByRole('link', { name: '"Onboarding"' })
  await expect.element(linked(/Entered "Onboarding"/)).toBeVisible()
  await expect.element(linked(/Completed "Onboarding"/)).toBeVisible()
  await expect.element(linked(/Reached the goal of "Onboarding"/)).toBeVisible()
  await expect.element(screen.getByText('Left an automation')).toBeVisible()
})

test('a page view names the page by its title, the path when it has none', async () => {
  serve(
    event(testId(1), 'page.view', {
      title: 'Pricing',
      path: '/pricing',
      url: 'https://x.test/pricing',
    }),
    event(testId(2), 'page.view', { path: '/docs' }),
  )
  const { screen } = await renderWithRouter(<ActivityPage />, mount)

  await expect.element(screen.getByText('Visited "Pricing"')).toBeVisible()
  await expect.element(screen.getByText('Visited "/docs"')).toBeVisible()
})

// An email Event carries the subject its message kept, and the Broadcast that sent it, unless a
// test spreads in another sender or none.
const emailEvent = (
  id: string,
  action: string,
  properties: Record<string, unknown>,
): SiteEventResource => ({
  ...event(id, action, properties),
  emailSubject: 'Welcome to Hexlet',
  broadcast: launch,
})

// A message that kept no subject: erased with its Contact.
const subjectless = (id: string, action: string, properties: Record<string, unknown>) => ({
  ...emailEvent(id, action, properties),
  emailSubject: null,
})

test('an email Event names the email by its subject, linked to the Broadcast while it exists', async () => {
  serve(
    emailEvent(testId(1), 'email.opened', { broadcastId: testId(5) }),
    {
      ...emailEvent(testId(2), 'message.delivered', { broadcastId: testId(6) }),
      broadcast: null,
      channel: 'email',
    },
    {
      ...emailEvent(testId(3), 'message.sent', { automationId: testId(7) }),
      channel: 'email',
      broadcast: null,
      automation: onboarding,
    },
    emailEvent(testId(5), 'email.complained', { broadcastId: testId(5) }),
  )
  const { screen } = await renderWithRouter(<ActivityPage />, mount)

  await expect
    .element(
      screen
        .getByRole('row', { name: /Opened "Welcome to Hexlet"/ })
        .getByRole('link', { name: '"Welcome to Hexlet"' }),
    )
    .toBeVisible()
  await expect
    .element(screen.getByRole('row', { name: /Marked "Welcome to Hexlet" as spam/ }))
    .toBeVisible()
  // The Broadcast is gone: the subject stays, plain.
  const delivered = screen.getByRole('row', { name: /Received "Welcome to Hexlet"/ })
  await expect.element(delivered).toBeVisible()
  await expect.element(delivered.getByRole('link')).not.toBeInTheDocument()
  // An Automation's email is linked to the Automation.
  await expect
    .element(
      screen
        .getByRole('row', { name: /Was sent "Welcome to Hexlet"/ })
        .getByRole('link', { name: '"Welcome to Hexlet"' }),
    )
    .toBeVisible()
})

// An email unsubscribe names the kind of the Sending source the address left, and the Automation of
// an Automation's source; the email it answered is named by its subject, unless it answered none
// (recorded by hand or imported). An SMS or a Telegram one is always of everything on its Channel,
// and names the Broadcast or the Automation of the text or the message it answered, if any.
const unsubscribes: { scope: string; unsubscribe: SiteEventResource; row: string }[] = [
  {
    scope: 'all Broadcasts, by an email',
    unsubscribe: emailEvent(testId(1), 'email.unsubscribed', {
      sendingSource: 'broadcasts',
      broadcastId: testId(5),
    }),
    row: 'Unsubscribed from all broadcasts by "Welcome to Hexlet"',
  },
  {
    scope: 'all Broadcasts, by hand',
    unsubscribe: event(testId(1), 'email.unsubscribed', { sendingSource: 'broadcasts' }),
    row: 'Unsubscribed from all broadcasts',
  },
  {
    scope: 'an Automation, by its email',
    unsubscribe: {
      ...emailEvent(testId(1), 'email.unsubscribed', {
        sendingSource: 'automation',
        automationId: testId(7),
      }),
      broadcast: null,
      automation: onboarding,
    },
    row: 'Unsubscribed from "Onboarding" by "Welcome to Hexlet"',
  },
  {
    scope: 'an Automation, by hand',
    unsubscribe: {
      ...event(testId(1), 'email.unsubscribed', {
        sendingSource: 'automation',
        automationId: testId(7),
      }),
      automation: onboarding,
    },
    row: 'Unsubscribed from "Onboarding"',
  },
  {
    scope: 'everything, by an email',
    unsubscribe: emailEvent(testId(1), 'email.unsubscribed', {
      sendingSource: 'everything',
      broadcastId: testId(5),
    }),
    row: 'Unsubscribed from everything by "Welcome to Hexlet"',
  },
  {
    scope: 'everything, by hand',
    unsubscribe: event(testId(1), 'email.unsubscribed', { sendingSource: 'everything' }),
    row: 'Unsubscribed from everything',
  },
  {
    scope: 'everything on SMS, by a text of a Broadcast',
    unsubscribe: {
      ...event(testId(1), 'sms.unsubscribed', { via: 'link', broadcastId: testId(5) }),
      broadcast: { ...launch, channel: 'sms' },
    },
    row: 'Unsubscribed from everything on SMS by "Launch"',
  },
  {
    scope: 'everything on SMS, by a keyword',
    unsubscribe: event(testId(1), 'sms.unsubscribed', { via: 'keyword' }),
    row: 'Unsubscribed from everything on SMS',
  },
  {
    scope: 'everything on Telegram, by a message of an Automation',
    unsubscribe: {
      ...event(testId(1), 'telegram.unsubscribed', { via: 'button', automationId: testId(7) }),
      automation: onboarding,
    },
    row: 'Unsubscribed from everything on Telegram by "Onboarding"',
  },
  {
    scope: 'everything on Telegram, by blocking the bot',
    unsubscribe: event(testId(1), 'telegram.unsubscribed', { via: 'block' }),
    row: 'Unsubscribed from everything on Telegram',
  },
]

// Each unsubscribe is one Event of its own, its subject the id its row ends with.
test('an unsubscribe names what was left and the message', async () => {
  const events = unsubscribes.map(({ unsubscribe }, index) => ({
    ...unsubscribe,
    id: testId(index + 1),
    subjectId: `s:${testId(index + 1)}`,
  }))
  serve(...events)
  const { screen } = await renderWithRouter(<ActivityPage />, mount)

  // The row's next cell is the subject the Event belongs to: nothing follows the words.
  await Promise.all(
    unsubscribes.map(async ({ row }, index) =>
      expect
        .element(screen.getByRole('row', { name: new RegExp(`${row} s:${testId(index + 1)}\\b`) }))
        .toBeVisible(),
    ),
  )
})

// A return names the Sending source the address came back to: everything by a confirmed link, or the
// one source the customer's server lifted.
const returns: { event: SiteEventResource; row: string }[] = [
  {
    event: event(testId(1), 'email.resubscribed', { source: 'everything', via: 'confirmation' }),
    row: 'Returned to everything',
  },
  {
    event: event(testId(1), 'email.resubscribed', { source: 'broadcasts', via: 'api' }),
    row: 'Returned to all broadcasts',
  },
  {
    event: {
      ...event(testId(1), 'email.resubscribed', { source: 'automation', via: 'api' }),
      automation: onboarding,
    },
    row: 'Returned to "Onboarding"',
  },
]

test('a return names the Sending source the address came back to', async () => {
  serve(
    ...returns.map(({ event: returned }, index) => ({
      ...returned,
      id: testId(index + 1),
      subjectId: `s:${testId(index + 1)}`,
    })),
  )
  const { screen } = await renderWithRouter(<ActivityPage />, mount)

  await Promise.all(
    returns.map(async ({ row }, index) =>
      expect
        .element(screen.getByRole('row', { name: new RegExp(`${row} s:${testId(index + 1)}\\b`) }))
        .toBeVisible(),
    ),
  )
})

test('an unsubscribe links the Automation it left and the Broadcast of the email it answered', async () => {
  serve(
    {
      ...emailEvent(testId(1), 'email.unsubscribed', {
        sendingSource: 'automation',
        automationId: testId(7),
      }),
      broadcast: null,
      automation: onboarding,
    },
    emailEvent(testId(2), 'email.unsubscribed', {
      sendingSource: 'broadcasts',
      broadcastId: testId(5),
    }),
  )
  const { screen, router } = await renderWithRouter(<ActivityPage />, mount)

  const automationReport = router.buildLocation({
    to: automationReportRoute.to,
    params: { workspaceId: WORKSPACE_ID, automationId: onboarding.id ?? '' },
  }).href
  const left = screen.getByRole('row', { name: /Unsubscribed from "Onboarding"/ })
  await expect
    .element(left.getByRole('link', { name: '"Onboarding"' }))
    .toHaveAttribute('href', automationReport)
  // The email of an Automation's source links to the Automation that sent it.
  await expect
    .element(left.getByRole('link', { name: '"Welcome to Hexlet"' }))
    .toHaveAttribute('href', automationReport)
  await expect
    .element(
      screen
        .getByRole('row', { name: /Unsubscribed from all broadcasts/ })
        .getByRole('link', { name: '"Welcome to Hexlet"' }),
    )
    .toHaveAttribute(
      'href',
      router.buildLocation({
        to: broadcastRoutes.email.report,
        params: { workspaceId: WORKSPACE_ID, broadcastId: launch.id },
      }).href,
    )
})

test('an unsubscribe from an Automation no longer named shows the words of its action', async () => {
  serve(
    event(testId(1), 'email.unsubscribed', {
      sendingSource: 'automation',
      automationId: testId(8),
    }),
  )
  const { screen } = await renderWithRouter(<ActivityPage />, mount)

  await expect.element(screen.getByText('Unsubscribed', { exact: true })).toBeVisible()
})

test('the Broadcast an Event names links to the report of its Channel', async () => {
  const channels = Object.values(BroadcastChannel)
  serve(
    ...channels.map((channel, index) => ({
      ...emailEvent(testId(index + 1), 'email.opened', {}),
      broadcast: { ...launch, channel },
    })),
  )
  const { screen, router } = await renderWithRouter(<ActivityPage />, mount)

  await Promise.all(
    channels.map(async (channel, index) => {
      const { href } = router.buildLocation({
        to: broadcastRoutes[channel].report,
        params: { workspaceId: WORKSPACE_ID, broadcastId: launch.id },
      })
      return expect
        .element(
          screen
            .getByRole('row', { name: new RegExp(`s:${testId(index + 1)}\\b`) })
            .getByRole('link', { name: '"Welcome to Hexlet"' }),
        )
        .toHaveAttribute('href', href)
    }),
  )
})

test('a click names its link without the scheme, the whole one on hover, and the email', async () => {
  serve(
    emailEvent(testId(1), 'message.clicked', {
      broadcastId: testId(5),
      url: 'https://hexlet.io/courses',
    }),
    emailEvent(testId(2), 'message.clicked', {
      broadcastId: testId(5),
      url: 'https://hexlet.io/courses/python/lessons/loops-and-conditions?utm=mail',
    }),
  )
  const { screen } = await renderWithRouter(<ActivityPage />, mount)

  await expect
    .element(
      screen.getByRole('row', { name: /Clicked hexlet\.io\/courses in "Welcome to Hexlet"/ }),
    )
    .toBeVisible()
  const long = screen.getByText(/hexlet\.io\/courses\/python.*…/)
  await expect.element(long).toBeVisible()
  await long.hover()
  await expect
    .element(
      screen.getByText('https://hexlet.io/courses/python/lessons/loops-and-conditions?utm=mail'),
    )
    .toBeVisible()
})

test('a bounce says whether it was hard, soft or a rejection of the sender, and one of no known kind only that it bounced', async () => {
  serve(
    emailEvent(testId(1), 'email.bounced', { broadcastId: testId(5), bounceKind: 'hard' }),
    emailEvent(testId(2), 'email.bounced', { broadcastId: testId(5), bounceKind: 'soft' }),
    emailEvent(testId(3), 'email.bounced', { broadcastId: testId(5) }),
    emailEvent(testId(4), 'email.bounced', { broadcastId: testId(5), bounceKind: 'sender' }),
  )
  const { screen } = await renderWithRouter(<ActivityPage />, mount)

  await expect
    .element(screen.getByRole('row', { name: /Bounced \(hard\): "Welcome to Hexlet"/ }))
    .toBeVisible()
  await expect
    .element(screen.getByRole('row', { name: /Bounced \(soft\): "Welcome to Hexlet"/ }))
    .toBeVisible()
  await expect
    .element(screen.getByRole('row', { name: /Bounced: "Welcome to Hexlet"/ }))
    .toBeVisible()
  await expect
    .element(screen.getByRole('row', { name: /Sender or message rejected: "Welcome to Hexlet"/ }))
    .toBeVisible()
})

test('a delayed and a dropped email say so', async () => {
  serve(
    emailEvent(testId(1), 'email.delayed', { broadcastId: testId(5) }),
    emailEvent(testId(2), 'email.dropped', { broadcastId: testId(5) }),
  )
  const { screen } = await renderWithRouter(<ActivityPage />, mount)

  await expect
    .element(screen.getByRole('row', { name: /Delayed "Welcome to Hexlet"/ }))
    .toBeVisible()
  await expect
    .element(screen.getByRole('row', { name: /Dropped "Welcome to Hexlet"/ }))
    .toBeVisible()
})

test('an email Event whose message kept no subject shows the words of its action', async () => {
  serve(
    subjectless('1', 'email.opened', { broadcastId: testId(5) }),
    subjectless('2', 'message.clicked', { broadcastId: testId(5) }),
    subjectless('3', 'email.bounced', { broadcastId: testId(5), bounceKind: 'hard' }),
  )
  const { screen } = await renderWithRouter(<ActivityPage />, mount)

  await expect.element(screen.getByText('Opened an email')).toBeVisible()
  await expect.element(screen.getByText('Clicked a link in a message')).toBeVisible()
  await expect.element(screen.getByText('Bounced', { exact: true })).toBeVisible()
})

test('an Event without what its row names shows the words of its action', async () => {
  serve(
    event(testId(1), 'contact.tagged', {}),
    event(testId(2), 'contact.field_changed', { customFieldKey: '' }),
    event(testId(3), 'automation.enrolled', {}),
    event(testId(4), 'page.view', { title: null }),
  )
  const { screen } = await renderWithRouter(<ActivityPage />, mount)

  await expect.element(screen.getByText('Was tagged')).toBeVisible()
  await expect.element(screen.getByText('Had a custom field changed')).toBeVisible()
  await expect.element(screen.getByText('Entered an automation')).toBeVisible()
  await expect.element(screen.getByText('Visited a page')).toBeVisible()
})

test("an SMS message's delivery state shows, an undelivered one with the provider's error code", async () => {
  serve(
    event(testId(1), 'message.sent', { destination: '+14155550177' }),
    event(testId(2), 'message.delivered', { destination: '+14155550177' }),
    event(testId(3), 'message.undelivered', { destination: '+14155550177', errorCode: '30003' }),
    event(testId(4), 'message.undelivered', { destination: '+14155550177' }),
  )
  const { screen } = await renderWithRouter(<ActivityPage />, mount)

  await expect.element(screen.getByText('Message accepted')).toBeVisible()
  await expect.element(screen.getByText('Message delivered')).toBeVisible()
  await expect
    .element(screen.getByText('Text message not delivered (error 30003)', { exact: true }))
    .toBeVisible()
  await expect.element(screen.getByText('Message not delivered', { exact: true })).toBeVisible()
})
