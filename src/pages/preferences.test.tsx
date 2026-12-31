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

const smsPage: SitePreferencePage = { ...page, channel: 'sms', firstAction: everything }

test('an SMS page keeps its Channel-wide stop', async () => {
  worker.use(getSitePublicPreferencesReadMockHandler(smsPage))
  const { screen } = await renderWithRouter(<PreferencesPage />, mount)
  await expect
    .element(screen.getByRole('button').first())
    .toHaveAccessibleName('Stop text messages')
})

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
