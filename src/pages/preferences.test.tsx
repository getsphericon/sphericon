import { omit } from 'es-toolkit'
import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type {
  SitePreferencePage,
  SitePreferenceOptOutInput,
  SitePreferenceSource,
} from '../generated/site-orval/models.ts'
import { getSitePublicPreferencesReadMockHandler } from '../generated/site-orval/site-consent/site-consent.msw.ts'
import {
  getSitePublicPreferencesReadUrl,
  getSitePublicPreferencesCreateEngagementTrackingRefusalUrl,
  getSitePublicPreferencesCreateEngagementTrackingGrantUrl,
  getSitePublicPreferencesCreateOptOutUrl,
  getSitePublicPreferencesCreateReturnUrl,
  getSitePublicPreferencesCreateFreshLinkUrl,
  getSitePublicPreferencesCreateConfirmationRequestUrl,
} from '../generated/site-orval/site-consent/site-consent.ts'
import { Route } from '../routes/preferences.tsx'
import { expectAccessible } from '../test/expectAccessible.ts'
import { hex } from '../test/payloads.ts'
import { recording } from '../test/recording.ts'
import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../test/routeMount.ts'
import { siteRefusal } from '../test/siteRefusal.ts'
import { worker } from '../test/worker.ts'
import { PreferencesPage } from './preferences.tsx'

const automation = { kind: 'automation', automationId: '1' } as const
const broadcasts = { kind: 'broadcasts' } as const
const everything = { kind: 'everything' } as const
const page: SitePreferencePage = {
  test: false,
  workspaceName: 'Acme',
  brand: {
    accentColor: hex('1a73e8'),
    textColor: hex('202124'),
    backgroundColor: hex('fff8ef'),
    bodyFont: 'Arial, sans-serif',
    buttonTextColor: hex('ffffff'),
    buttonRadius: 4,
    logoUrl: 'https://example.com/acme.png',
  },
  channel: 'email',
  destination: { label: 'a***@example.com' },
  firstAction: automation,
  sources: [
    { source: broadcasts, state: 'receiving', covered: false },
    { source: automation, publicName: 'Weekly tips', state: 'receiving', covered: false },
    { source: everything, state: 'receiving', covered: false },
  ],
  topics: [],
  hasContact: true,
  widening: 'unavailable',
}

const mount = withSearch(routeMount(Route), { token: 'preference-link' })

test('tracking choices update the recipient’s consent inline', async () => {
  let tracking: NonNullable<SitePreferencePage['tracking']> = {
    state: 'default',
    effective: 'track',
    grant: 'direct',
  }
  const requests: string[] = []
  worker.use(
    getSitePublicPreferencesReadMockHandler(() => ({ ...page, sources: [], tracking })),
    http.post<{ token: string }>(
      getSitePublicPreferencesCreateEngagementTrackingRefusalUrl(':token'),
      ({ params }) => {
        requests.push(params.token)
        tracking = { ...tracking, state: 'denied', effective: 'dont_track' }
        return HttpResponse.json({ test: false })
      },
    ),
    http.post<{ token: string }>(
      getSitePublicPreferencesCreateEngagementTrackingGrantUrl(':token'),
      ({ params }) => {
        requests.push(params.token)
        tracking = { ...tracking, state: 'granted', effective: 'track' }
        return HttpResponse.json({ test: false })
      },
    ),
  )
  const { screen } = await renderWithRouter(<PreferencesPage />, mount)
  await screen.getByRole('button', { name: 'Refuse tracking' }).click()
  await expect
    .element(screen.getByRole('status'))
    .toHaveTextContent('This sender cannot track whether you open a message or click a link.')
  await screen.getByRole('button', { name: 'Allow tracking' }).click()
  await expect
    .element(screen.getByRole('status'))
    .toHaveTextContent('This sender can track whether you open a message or click a link.')
  expect(requests).toEqual(['preference-link', 'preference-link'])
})

test('an older SMS link offers no tracking grant action', async () => {
  worker.use(
    getSitePublicPreferencesReadMockHandler({
      ...page,
      channel: 'sms',
      sources: [],
      tracking: { state: 'denied', effective: 'dont_track', grant: 'unavailable' },
    }),
  )
  const { screen } = await renderWithRouter(<PreferencesPage />, mount)
  await expect.element(screen.getByText('Open and click tracking')).toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Allow tracking' }))
    .not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Send me a new link' }))
    .not.toBeInTheDocument()
})

test('an older email link offers a fresh link to grant tracking', async () => {
  worker.use(
    getSitePublicPreferencesReadMockHandler({
      ...page,
      sources: [],
      tracking: { state: 'denied', effective: 'dont_track', grant: 'fresh_link' },
    }),
  )
  const { screen } = await renderWithRouter(<PreferencesPage />, mount)
  await expect.element(screen.getByRole('button', { name: 'Send me a new link' })).toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Allow tracking' }))
    .not.toBeInTheDocument()
})

test('the message source comes first and each press saves that selection inline', async () => {
  const selections: unknown[] = []
  let sources = page.sources
  worker.use(
    getSitePublicPreferencesReadMockHandler(() => ({ ...page, sources })),
    http.post<{ token: string }, SitePreferenceOptOutInput>(
      getSitePublicPreferencesCreateOptOutUrl(':token'),
      recording(selections, () => {
        sources = [
          { source: broadcasts, state: 'receiving', covered: false },
          { source: automation, publicName: 'Weekly tips', state: 'opted_out', covered: false },
          { source: everything, state: 'receiving', covered: false },
        ]
        return HttpResponse.json({ test: false })
      }),
    ),
  )
  const { screen } = await renderWithRouter(<PreferencesPage />, mount)
  const action = screen.getByRole('button', { name: 'Unsubscribe from Weekly tips' })
  await expect
    .element(screen.getByRole('button').first())
    .toHaveAccessibleName('Unsubscribe from Weekly tips')
  await expect.element(screen.getByText('a***@example.com')).toBeVisible()
  await expect
    .element(screen.getByAltText(''))
    .toHaveAttribute('src', 'https://example.com/acme.png')
  await expectAccessible()
  await action.click()
  await expect.element(screen.getByText('Weekly tips · Opted out')).toBeVisible()
  expect(selections).toEqual([{ source: automation }])
})

test('a recent link returns to one stopped source and restores its unsubscribe action', async () => {
  let choice: SitePreferencePage['sources'][number] = {
    source: automation,
    publicName: 'Weekly tips',
    state: 'opted_out',
    covered: false,
  }
  const selections: unknown[] = []
  worker.use(
    getSitePublicPreferencesReadMockHandler(() => ({
      ...page,
      widening: 'direct',
      sources: [choice],
    })),
    http.post<{ token: string }>(
      getSitePublicPreferencesCreateReturnUrl(':token'),
      recording(selections, () => {
        choice = { ...choice, state: 'receiving' }
        return HttpResponse.json({ test: false })
      }),
    ),
  )
  const { screen } = await renderWithRouter(<PreferencesPage />, mount)
  await expectAccessible()
  await screen.getByRole('button', { name: 'Return to Weekly tips' }).click()
  await expect
    .element(screen.getByRole('button', { name: 'Unsubscribe from Weekly tips' }))
    .toBeVisible()
  expect(selections).toEqual([{ source: automation }])
})

test('an older link asks for a new link and acknowledges the request', async () => {
  const requested: string[] = []
  worker.use(
    getSitePublicPreferencesReadMockHandler({
      ...page,
      widening: 'fresh_link',
      sources: [
        { source: automation, publicName: 'Weekly tips', state: 'opted_out', covered: false },
      ],
    }),
    http.post<{ token: string }>(
      getSitePublicPreferencesCreateFreshLinkUrl(':token'),
      ({ params }) => {
        requested.push(params.token)
        return HttpResponse.json({ test: false }, { status: 202 })
      },
    ),
  )
  const { screen } = await renderWithRouter(<PreferencesPage />, mount)
  await screen.getByRole('button', { name: 'Send me a new link' }).click()
  await expect.element(screen.getByText('Check for a new link from this sender.')).toBeVisible()
  expect(requested).toEqual(['preference-link'])
})

test('an older email link with no sender still offers opt-out', async () => {
  worker.use(getSitePublicPreferencesReadMockHandler({ ...page, wideningReason: 'no_sender' }))
  const { screen } = await renderWithRouter(<PreferencesPage />, mount)
  await expect
    .element(screen.getByText('The sender cannot send a new link at the moment.'))
    .toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Unsubscribe from Weekly tips' }))
    .toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Send me a new link' }))
    .not.toBeInTheDocument()
})

test.each([
  ['sms', 'start_keyword', 'Text START to the number to receive messages again.'],
  ['telegram', 'bot_start', 'Send /start to the bot to receive messages again.'],
] as const)('%s shows how to undo a Channel stop', async (channel, channelStop, text) => {
  worker.use(
    getSitePublicPreferencesReadMockHandler({
      ...page,
      channel,
      channelStop,
      firstAction: everything,
    }),
  )
  const { screen } = await renderWithRouter(<PreferencesPage />, mount)
  await expect.element(screen.getByText(text)).toBeVisible()
})

test('a suppressed Destination shows only a neutral delivery message', async () => {
  worker.use(
    getSitePublicPreferencesReadMockHandler({
      ...page,
      hasContact: false,
      wideningReason: 'cannot_deliver',
    }),
  )
  const { screen } = await renderWithRouter(<PreferencesPage />, mount)
  await expect
    .element(screen.getByText('The sender cannot deliver to this address at the moment.'))
    .toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Unsubscribe from Weekly tips' }))
    .toBeVisible()
})

test('a test link shows the test result without recipient details', async () => {
  worker.use(
    getSitePublicPreferencesReadMockHandler({
      test: true,
      workspaceName: page.workspaceName,
      brand: page.brand,
      sources: [],
      topics: [],
      hasContact: false,
      widening: 'unavailable',
    }),
    http.post<{ token: string }, SitePreferenceOptOutInput>(
      getSitePublicPreferencesCreateOptOutUrl(':token'),
      () => HttpResponse.json({ test: true }),
    ),
  )
  const { screen } = await renderWithRouter(<PreferencesPage />, mount)
  await expect.element(screen.getByText('This is a test link.')).toBeVisible()
  await screen.getByRole('button', { name: 'Test unsubscribe' }).click()
  await expect.element(screen.getByText('Nothing was changed.')).toBeVisible()
})

test('a refused token shows the invalid link page', async () => {
  worker.use(
    http.get<{ token: string }>(getSitePublicPreferencesReadUrl(':token'), () =>
      siteRefusal(400, { fields: {}, code: 'invalid_reference' }),
    ),
  )
  const { screen } = await renderWithRouter(<PreferencesPage />, mount)
  await expect
    .element(screen.getByRole('heading', { name: 'Invalid preference link' }))
    .toBeVisible()
})

test('the full opt-out keeps its name from the opt-out through a direct return', async () => {
  const receiving = { source: everything, state: 'receiving', covered: false } as const
  let choice: SitePreferencePage['sources'][number] = receiving
  const selections: unknown[] = []
  worker.use(
    getSitePublicPreferencesReadMockHandler(() => ({ ...page, sources: [choice] })),
    http.post<{ token: string }, SitePreferenceOptOutInput>(
      getSitePublicPreferencesCreateOptOutUrl(':token'),
      recording(selections, () => {
        choice = { source: everything, state: 'opted_out', covered: false, widening: 'direct' }
        return HttpResponse.json({ test: false })
      }),
    ),
    http.post<{ token: string }>(
      getSitePublicPreferencesCreateReturnUrl(':token'),
      recording(selections, () => {
        choice = receiving
        return HttpResponse.json({ test: false })
      }),
    ),
  )
  const { screen } = await renderWithRouter(<PreferencesPage />, mount)
  const optOut = screen.getByRole('button', { name: 'Unsubscribe from all marketing email' })
  await optOut.click()
  await expect.element(screen.getByText('All marketing email · Opted out')).toBeVisible()
  await screen.getByRole('button', { name: 'Return to All marketing email' }).click()
  await expect.element(optOut).toBeVisible()
  expect(selections).toEqual([{ source: everything }, { source: everything }])
})

test('an older email link offers confirmation to return from the full opt-out', async () => {
  const requested: string[] = []
  worker.use(
    getSitePublicPreferencesReadMockHandler({
      ...page,
      widening: 'fresh_link',
      sources: [
        { source: broadcasts, state: 'opted_out', covered: false },
        {
          source: everything,
          state: 'opted_out',
          covered: false,
          widening: 'confirmation_request',
        },
      ],
    }),
    http.post<{ token: string }>(
      getSitePublicPreferencesCreateConfirmationRequestUrl(':token'),
      ({ params }) => {
        requested.push(params.token)
        return HttpResponse.json({ test: false }, { status: 202 })
      },
    ),
  )
  const { screen } = await renderWithRouter(<PreferencesPage />, mount)
  await expect.element(screen.getByRole('button', { name: 'Send me a new link' })).toBeVisible()
  await screen.getByRole('button', { name: 'Send me a confirmation email' }).click()
  await expect
    .element(screen.getByText('Check your inbox for a confirmation email from this sender.'))
    .toBeVisible()
  expect(requested).toEqual(['preference-link'])
})

const promotions = { kind: 'topic', topicId: '7' } as const
const topicPage = (state: SitePreferenceSource['state']): SitePreferencePage => ({
  ...page,
  firstAction: promotions,
  sources: [
    { source: broadcasts, state: 'receiving', covered: false },
    { source: everything, state: 'receiving', covered: false },
  ],
  topics: [
    {
      source: { source: promotions, publicName: 'Promotions', state, covered: false },
      automations: [
        {
          source: automation,
          publicName: 'Weekly tips',
          state: 'receiving',
          covered: state === 'opted_out',
        },
      ],
    },
    {
      source: {
        source: { kind: 'topic', topicId: '8' },
        publicName: 'Product updates',
        state: 'receiving',
        covered: false,
      },
      automations: [],
    },
  ],
})

test('a Topic comes first with its Automations beneath it, and another Topic never received from is listed', async () => {
  const selections: unknown[] = []
  worker.use(
    getSitePublicPreferencesReadMockHandler(topicPage('receiving')),
    http.post<{ token: string }, SitePreferenceOptOutInput>(
      getSitePublicPreferencesCreateOptOutUrl(':token'),
      recording(selections, { test: false }),
    ),
  )
  const { screen } = await renderWithRouter(<PreferencesPage />, mount)
  await expect
    .element(screen.getByRole('button').first())
    .toHaveAccessibleName('Unsubscribe from Promotions')
  await expect
    .element(screen.getByRole('button', { name: 'Unsubscribe from Weekly tips' }))
    .toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Unsubscribe from Product updates' }))
    .toBeVisible()
  await expectAccessible()
  await screen.getByRole('button', { name: 'Unsubscribe from Product updates' }).click()
  await screen.getByRole('button', { name: 'Unsubscribe from Weekly tips' }).click()
  await expect
    .poll(() => selections)
    .toEqual([{ source: { kind: 'topic', topicId: '8' } }, { source: automation }])
})

test('what is under an opted-out Topic shows as covered and offers no return of its own', async () => {
  worker.use(
    getSitePublicPreferencesReadMockHandler({ ...topicPage('opted_out'), widening: 'direct' }),
  )
  const { screen } = await renderWithRouter(<PreferencesPage />, mount)
  await expect.element(screen.getByText('Promotions · Opted out')).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Return to Promotions' })).toBeVisible()
  await expect
    .element(
      screen.getByText(
        'Weekly tips · You do not receive it because you unsubscribed from its subject',
      ),
    )
    .toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Unsubscribe from Weekly tips' }))
    .not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Return to Weekly tips' }))
    .not.toBeInTheDocument()
})

test('an Automation in no Topic keeps a line of its own beside the Topics', async () => {
  worker.use(
    getSitePublicPreferencesReadMockHandler({
      ...omit(topicPage('receiving'), ['firstAction']),
      sources: [
        { source: broadcasts, state: 'receiving', covered: false },
        {
          source: { kind: 'automation', automationId: '2' },
          publicName: 'Receipts',
          state: 'receiving',
          covered: false,
        },
        { source: everything, state: 'receiving', covered: false },
      ],
    }),
  )
  const { screen } = await renderWithRouter(<PreferencesPage />, mount)
  await expect
    .element(screen.getByRole('button', { name: 'Unsubscribe from Receipts' }))
    .toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Unsubscribe from Promotions' }))
    .toBeVisible()
})

test('a link naming an Automation that joined a Topic since still puts it first', async () => {
  worker.use(
    getSitePublicPreferencesReadMockHandler({ ...topicPage('receiving'), firstAction: automation }),
  )
  const { screen } = await renderWithRouter(<PreferencesPage />, mount)
  await expect
    .element(screen.getByRole('button').first())
    .toHaveAccessibleName('Unsubscribe from Weekly tips')
  // Strict locators fail on a second match: the Automation is on top and not again under its Topic.
  await expect
    .element(screen.getByRole('button', { name: 'Unsubscribe from Weekly tips' }))
    .toBeVisible()
})

const stillArrives = 'Messages about your account and orders still arrive'

test('the full opt-out of an email page stands last, with what still arrives', async () => {
  worker.use(getSitePublicPreferencesReadMockHandler(page))
  const { screen } = await renderWithRouter(<PreferencesPage />, mount)
  await expect
    .element(screen.getByRole('button').last())
    .toHaveAccessibleName('Unsubscribe from all marketing email')
  await expect.element(screen.getByText(stillArrives)).toBeVisible()
  await expectAccessible()
})

test.each(['telegram', 'whatsapp'] as const)(
  'a %s page names the full opt-out by messages, with no line',
  async (channel) => {
    worker.use(getSitePublicPreferencesReadMockHandler({ ...page, channel }))
    const { screen } = await renderWithRouter(<PreferencesPage />, mount)
    await expect
      .element(screen.getByRole('button', { name: 'Unsubscribe from all marketing messages' }))
      .toBeVisible()
    await expect.element(screen.getByText(stillArrives)).not.toBeInTheDocument()
    await expect
      .element(screen.getByRole('button', { name: 'Unsubscribe from all marketing email' }))
      .not.toBeInTheDocument()
  },
)

test('a link of the full opt-out shows it first', async () => {
  worker.use(getSitePublicPreferencesReadMockHandler({ ...page, firstAction: everything }))
  const { screen } = await renderWithRouter(<PreferencesPage />, mount)
  await expect
    .element(screen.getByRole('button').first())
    .toHaveAccessibleName('Unsubscribe from all marketing email')
  await expect.element(screen.getByText(stillArrives)).toBeVisible()
})

test('a stopped Telegram page has no line of what still arrives', async () => {
  worker.use(
    getSitePublicPreferencesReadMockHandler({
      ...page,
      channel: 'telegram',
      sources: [{ source: everything, state: 'opted_out', covered: false }],
    }),
  )
  const { screen } = await renderWithRouter(<PreferencesPage />, mount)
  await expect.element(screen.getByText('All marketing messages · Opted out')).toBeVisible()
  await expect.element(screen.getByText(stillArrives)).not.toBeInTheDocument()
})

const smsPage: SitePreferencePage = { ...page, channel: 'sms', firstAction: everything }

test('an SMS page keeps its Channel-wide stop, with no line', async () => {
  worker.use(getSitePublicPreferencesReadMockHandler(smsPage))
  const { screen } = await renderWithRouter(<PreferencesPage />, mount)
  await expect
    .element(screen.getByRole('button').first())
    .toHaveAccessibleName('Stop text messages')
  await expect.element(screen.getByText(stillArrives)).not.toBeInTheDocument()
})

test('a stopped SMS page names the stop by all marketing messages', async () => {
  worker.use(
    getSitePublicPreferencesReadMockHandler({
      ...smsPage,
      channelStop: 'start_keyword',
      sources: [{ source: everything, state: 'opted_out', covered: false }],
    }),
  )
  const { screen } = await renderWithRouter(<PreferencesPage />, mount)
  await expect.element(screen.getByText('All marketing messages · Opted out')).toBeVisible()
  await expect.element(screen.getByText(stillArrives)).not.toBeInTheDocument()
})

const oldLinkToAddress =
  'The link you opened is an old one or cannot confirm that this address is yours. The sender can send a new one to this address to confirm it.'

test('each source says what the person receives, has left or has covered by all marketing', async () => {
  worker.use(
    getSitePublicPreferencesReadMockHandler({
      ...page,
      sources: [
        { source: broadcasts, state: 'receiving', covered: false },
        { source: automation, publicName: 'Weekly tips', state: 'opted_out', covered: false },
        { source: everything, state: 'opted_out', covered: false, widening: 'unavailable' },
      ],
    }),
  )
  const { screen } = await renderWithRouter(<PreferencesPage />, mount)
  await expect
    .element(
      screen.getByText(
        'All Broadcasts · You do not receive it because you unsubscribed from all marketing email',
      ),
    )
    .toBeVisible()
  await expect.element(screen.getByText('Weekly tips · Opted out')).toBeVisible()
  await expect.element(screen.getByText('All marketing email · Opted out')).toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Unsubscribe from All Broadcasts' }))
    .toBeVisible()
})

test('a Broadcast link offers leaving Broadcasts first and says what is received', async () => {
  worker.use(getSitePublicPreferencesReadMockHandler({ ...page, firstAction: broadcasts }))
  const { screen } = await renderWithRouter(<PreferencesPage />, mount)
  await expect
    .element(screen.getByRole('button').first())
    .toHaveAccessibleName('Unsubscribe from All Broadcasts')
  await expect.element(screen.getByText('All Broadcasts · Receiving')).toBeVisible()
  await expect.element(screen.getByText('Weekly tips · Receiving')).toBeVisible()
  await expect.element(screen.getByText('All marketing email · Receiving')).toBeVisible()
})

test('tracking that is on by default can be refused and not allowed', async () => {
  worker.use(
    getSitePublicPreferencesReadMockHandler({
      ...page,
      sources: [],
      tracking: { state: 'default', effective: 'track', grant: 'fresh_link' },
    }),
  )
  const { screen } = await renderWithRouter(<PreferencesPage />, mount)
  await expect.element(screen.getByRole('button', { name: 'Refuse tracking' })).toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Send me a new link' }))
    .not.toBeInTheDocument()
  await expect.element(screen.getByText(oldLinkToAddress)).not.toBeInTheDocument()
})

test.each([
  [
    'email tracking',
    { sources: [], tracking: { state: 'default', effective: 'dont_track', grant: 'fresh_link' } },
    oldLinkToAddress,
  ],
  [
    'an email return',
    {
      widening: 'fresh_link',
      sources: [{ source: broadcasts, state: 'opted_out', covered: false }],
    },
    oldLinkToAddress,
  ],
  [
    'a Telegram return',
    {
      channel: 'telegram',
      widening: 'fresh_link',
      sources: [{ source: broadcasts, state: 'opted_out', covered: false }],
    },
    'The link you opened is an old one or cannot confirm that this chat is yours. The sender can send a new one to this chat to confirm it.',
  ],
] as const)('an older link explains the new link for %s', async (_, shown, explanation) => {
  worker.use(
    getSitePublicPreferencesReadMockHandler({
      ...page,
      ...shown,
      sources: [...shown.sources],
    }),
  )
  const { screen } = await renderWithRouter(<PreferencesPage />, mount)
  await expect.element(screen.getByRole('button', { name: 'Send me a new link' })).toBeVisible()
  await expect.element(screen.getByText(explanation)).toBeVisible()
})

test.each([
  {
    channel: 'sms',
    action: 'Stop text messages',
    channelStop: 'start_keyword',
    firstAction: everything,
  },
  {
    channel: 'telegram',
    action: 'Unsubscribe from Weekly tips',
    channelStop: 'bot_start',
    firstAction: automation,
  },
  {
    channel: 'whatsapp',
    action: 'Unsubscribe from Weekly tips',
    channelStop: 'start_keyword',
    firstAction: automation,
  },
] as const)(
  'a $channel page keeps its actions and its Channel stop',
  async ({ action, ...shown }) => {
    worker.use(getSitePublicPreferencesReadMockHandler({ ...page, ...shown }))
    const { screen } = await renderWithRouter(<PreferencesPage />, mount)
    await expect.element(screen.getByRole('button', { name: action })).toBeVisible()
    await expect.element(screen.getByText(/to receive messages again/)).toBeVisible()
  },
)

test('an old WhatsApp link explains how to restore all sources without sending a fresh link', async () => {
  worker.use(
    getSitePublicPreferencesReadMockHandler({
      ...page,
      channel: 'whatsapp',
      widening: 'unavailable',
      sources: [
        { source: automation, publicName: 'Weekly tips', state: 'opted_out', covered: false },
      ],
    }),
  )
  const { screen } = await renderWithRouter(<PreferencesPage />, mount)
  await expect
    .element(
      screen.getByText(
        'Text START to the number to receive messages again from every WhatsApp source you left',
      ),
    )
    .toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Send me a new link' }))
    .not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: /Return to Weekly tips/ }))
    .not.toBeInTheDocument()
  await expectAccessible()
})

test('an old WhatsApp link with no opt-outs gives no START instructions', async () => {
  worker.use(getSitePublicPreferencesReadMockHandler({ ...page, channel: 'whatsapp' }))
  const { screen } = await renderWithRouter(<PreferencesPage />, mount)
  await expect
    .element(screen.getByRole('button', { name: 'Unsubscribe from Weekly tips' }))
    .toBeVisible()
  await expect.element(screen.getByText(/Text START/)).not.toBeInTheDocument()
})
