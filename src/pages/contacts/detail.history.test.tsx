import { beforeEach, expect, test } from 'vitest'

import type {
  ChannelConsent,
  DestinationConsentHistory,
  SiteContactResource,
} from '../../generated/site-orval/models.ts'
import { getSiteContactConsentsGetMockHandler } from '../../generated/site-orval/site-consent/site-consent.msw.ts'
import { getSiteContactsGetMockHandler } from '../../generated/site-orval/site-contacts/site-contacts.msw.ts'
import { getSiteTelegramListBindingsMockHandler } from '../../generated/site-orval/site-telegram/site-telegram.msw.ts'
import { ADA, renderChannels, serveContactChannels } from '../../test/contactChannels.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  channelConsent,
  consentHistoryEntry,
  contactConsent,
  testId,
  TIMESTAMPS,
} from '../../test/payloads.ts'
import { worker } from '../../test/worker.ts'

// The Consent history of each Channel section of a Contact's Channels tab (ADR 0141): closed until
// asked for, grouped by Destination with past ones marked, and alone for a Channel the Contact has
// no Destination on now.

// Ada with a phone number too: her Destinations are an email address and a number.
const ADA_WITH_PHONE: SiteContactResource = { ...ADA, phone: '+14155550810' }

// The history of the address an Update replaced, which opted out of all Broadcasts.
const PAST_ADDRESS: DestinationConsentHistory = {
  destination: 'ada.before@example.com',
  current: false,
  entries: [consentHistoryEntry({ sendingSource: { kind: 'broadcasts' }, via: 'imported' })],
}

// The history of Ada's address: confirmed, opted out, a stop that changed nothing, and a return;
// then the past one.
const ADDRESS_HISTORY: DestinationConsentHistory[] = [
  {
    destination: 'ada@example.com',
    current: true,
    entries: [
      consentHistoryEntry({
        kind: 'confirmed',
        occurredAt: '2026-01-01T00:00:00Z',
        provenance: 'double_opt_in',
        sendingSource: null,
        via: null,
      }),
      consentHistoryEntry({ occurredAt: '2026-01-02T00:00:00Z', via: 'link' }),
      consentHistoryEntry({
        occurredAt: '2026-01-02T12:00:00Z',
        changedNothing: true,
        sendingSource: null,
        via: 'one_click',
      }),
      consentHistoryEntry({ kind: 'returned', occurredAt: '2026-01-03T00:00:00Z', via: null }),
    ],
  },
  PAST_ADDRESS,
]

beforeEach(() => {
  serveContactChannels(ADA_WITH_PHONE)
})

function consentOf(...channels: ChannelConsent[]) {
  return getSiteContactConsentsGetMockHandler(contactConsent(channels))
}

test('the email section keeps its history closed and opens it, the past address marked', async () => {
  worker.use(consentOf(channelConsent({ history: ADDRESS_HISTORY })))

  const { screen } = await renderChannels()

  const toggle = screen.getByRole('button', { name: 'Consent history' })
  await expect.element(toggle).toHaveAttribute('aria-expanded', 'false')
  await expect.element(screen.getByText('ada.before@example.com')).not.toBeVisible()

  await toggle.click()

  await expect.element(toggle).toHaveAttribute('aria-expanded', 'true')
  await expect.element(screen.getByText('ada.before@example.com')).toBeVisible()
  await expect.element(screen.getByText('Past')).toBeVisible()
  await expect.element(screen.getByText('Confirmed')).toBeVisible()
  await expect.element(screen.getByText('Returned')).toBeVisible()
  await expect.element(screen.getByText('How: Double opt-in')).toBeVisible()
  await expect.element(screen.getByText('How: Unsubscribe link')).toBeVisible()
  await expect.element(screen.getByText('Sending source: All broadcasts')).toBeVisible()
  await expect
    .element(screen.getByText('Occurred before the decision that stands, so it changed nothing'))
    .toBeVisible()
  await expectAccessible()
})

test('a Contact whose only email facts are of a past address shows the history without a state', async () => {
  worker.use(
    getSiteContactsGetMockHandler({ ...ADA, email: '' }),
    consentOf(
      channelConsent({
        destination: null,
        state: 'none',
        history: [PAST_ADDRESS],
      }),
    ),
  )

  const { screen } = await renderChannels()

  await expect.element(screen.getByRole('heading', { name: 'Email' })).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Consent history' }).click()
  await expect.element(screen.getByText('ada.before@example.com')).toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'No destination' }))
    .not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Send confirmation request' }))
    .not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Record opt-out' }))
    .not.toBeInTheDocument()
})

test('the SMS section keeps the history of its number closed and opens it', async () => {
  worker.use(
    consentOf(
      channelConsent({
        channel: 'sms',
        destination: '+14155550810',
        state: 'opted_out',
        history: [
          {
            destination: '+14155550810',
            current: true,
            entries: [consentHistoryEntry({ via: 'keyword' })],
          },
        ],
      }),
    ),
  )

  const { screen } = await renderChannels()

  await expect.element(screen.getByRole('heading', { name: 'SMS' })).toBeInTheDocument()
  await expect.element(screen.getByText('How: Texted STOP')).not.toBeVisible()
  await screen.getByRole('button', { name: 'Consent history' }).click()
  await expect.element(screen.getByText('How: Texted STOP')).toBeVisible()
})

test('the Telegram section keeps the history of its user closed and opens it', async () => {
  worker.use(
    getSiteTelegramListBindingsMockHandler([
      {
        id: testId(1),
        integrationId: testId(9),
        integrationName: 'Acme bot',
        botUsername: 'acme_bot',
        boundAt: TIMESTAMPS.createdAt,
      },
    ]),
    consentOf(
      channelConsent({
        channel: 'telegram',
        destination: '4242',
        state: 'opted_out',
        history: [
          {
            destination: '4242',
            current: true,
            entries: [consentHistoryEntry({ via: 'block' })],
          },
        ],
      }),
    ),
  )

  const { screen } = await renderChannels()

  await expect.element(screen.getByText('@acme_bot')).toBeInTheDocument()
  await expect.element(screen.getByText('How: Blocked the bot')).not.toBeVisible()
  await screen.getByRole('button', { name: 'Consent history' }).click()
  await expect.element(screen.getByText('How: Blocked the bot')).toBeVisible()
})

test('a Telegram section of a past chat alone offers no opt-out to record', async () => {
  worker.use(
    consentOf(
      channelConsent({
        channel: 'telegram',
        destination: null,
        state: 'none',
        history: [
          {
            destination: '4242',
            current: false,
            entries: [consentHistoryEntry({ via: 'block' })],
          },
        ],
      }),
    ),
  )

  const { screen } = await renderChannels()

  await expect.element(screen.getByRole('heading', { name: 'Telegram' })).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Consent history' })).toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Record opt-out' }))
    .not.toBeInTheDocument()
})
