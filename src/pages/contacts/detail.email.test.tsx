import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import type {
  ChannelConsent,
  StandingOptOut,
  ContactOptOutInput,
} from '../../generated/site-orval/models.ts'
import { getSiteAutomationsListMockHandler } from '../../generated/site-orval/site-automations/site-automations.msw.ts'
import { getSiteAutomationsListUrl } from '../../generated/site-orval/site-automations/site-automations.ts'
import { getSiteContactConsentsGetMockHandler } from '../../generated/site-orval/site-consent/site-consent.msw.ts'
import {
  getSiteConfirmationRequestsCreateUrl,
  getSiteContactConsentsGetUrl,
  getSiteContactOptOutsCreateUrl,
} from '../../generated/site-orval/site-consent/site-consent.ts'
import { getSiteContactsGetMockHandler } from '../../generated/site-orval/site-contacts/site-contacts.msw.ts'
import { getSiteTopicChoicesListMockHandler } from '../../generated/site-orval/site-topics/site-topics.msw.ts'
import { answerOf } from '../../test/answers.ts'
import { ADA, renderChannels, serveContactChannels } from '../../test/contactChannels.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  channelConsent,
  contactConsent,
  liveAutomation,
  optOut,
  page,
  testId,
  TIMESTAMPS,
} from '../../test/payloads.ts'
import { recording, requestTarget } from '../../test/recording.ts'
import { settingOf } from '../../test/settings.ts'
import { worker } from '../../test/worker.ts'
import { formatDateTime } from '../../utils/datetime.ts'
import type { ConsentNames } from './consentNames.tsx'

// The email section of a Contact's Channels tab (ADR 0141, ADR 0213): the address's Channel state
// with its details, its Confirmation, its standing opt-outs and the actions on it.

const AUTOMATION_ID = testId(6)
const BROADCAST_ID = testId(5)
const TOPIC_ID = testId(8)

// The names the consent read gives the Workspace's Automation and Broadcast an opt-out names.
const SENDERS: ConsentNames = {
  automations: [{ id: AUTOMATION_ID, name: 'Welcome series' }],
  broadcasts: [{ id: BROADCAST_ID, name: 'Spring sale', channel: 'email' }],
  topics: [{ id: TOPIC_ID, name: 'Promotions' }],
}

beforeEach(() => {
  serveContactChannels()
})

// The consent read of Ada: her address's email entry, with the fields given, and the names of the
// Workspace's senders.
function emailConsent(fields: Partial<ChannelConsent> = {}, names: ConsentNames = SENDERS) {
  return getSiteContactConsentsGetMockHandler(contactConsent([channelConsent(fields)], names))
}

test('an address waiting for its Confirmation says so', async () => {
  worker.use(emailConsent({ state: 'needs_confirmation' }))

  const { screen } = await renderChannels()

  await screen.getByRole('button', { name: 'Needs confirmation' }).click()
  await expect
    .element(screen.getByText('No broadcast reaches this address until the person confirms it'))
    .toBeInTheDocument()
})

test('an unverified address the Workspace holds back says so', async () => {
  worker.use(emailConsent({ state: 'not_verified' }))

  const { screen } = await renderChannels()

  await screen.getByRole('button', { name: 'Not verified' }).click()
  await expect
    .element(screen.getByText('No broadcast reaches this address until it is verified'))
    .toBeInTheDocument()
})

// The Workspace may hold such an address back or not: what the site has not said is the same.
test.each(['not_verified', 'may_receive'] as const)(
  'an unverified address that is %s says what the site has not said, and what to do',
  async (state) => {
    worker.use(emailConsent({ state }))

    const { screen } = await renderChannels()

    await expect
      .element(screen.getByText(/^Your site has not said that this address is verified/))
      .toBeVisible()
    await expect
      .element(screen.getByRole('link', { name: 'Verified addresses guide' }))
      .toHaveAttribute('href', 'https://getsphericon.com/docs/guide/verified-address')
    await expectAccessible()
  },
)

// Verifying changes nothing there, and a Confirmation request is refused.
const KEPT_AWAY: { kept: string; consent: Partial<ChannelConsent> }[] = [
  {
    kept: 'suppressed',
    consent: {
      state: 'suppressed',
      suppression: { reason: 'bounce', suppressedAt: '2026-03-04T10:00:00Z' },
    },
  },
  {
    kept: 'opted out of everything',
    consent: { state: 'opted_out', optOuts: [optOut({ kind: 'everything' })] },
  },
]

test.each(KEPT_AWAY)(
  'an unverified address that is $kept asks for no verification',
  async ({ consent }) => {
    worker.use(emailConsent(consent))

    const { screen } = await renderChannels()

    await expect.element(settingOf(screen, 'Address')).toHaveTextContent('Not verified')
    await expect.element(screen.getByText(/^Your site has not said/)).not.toBeInTheDocument()
    await expectAccessible()
  },
)

const BROADCASTS_OPT_OUT = optOut(
  { kind: 'broadcasts' },
  { optedOutAt: '2026-03-04T10:00:00Z', via: 'link' },
)

test('the details name the opt-out the read says keeps mail away', async () => {
  const everything = optOut({ kind: 'everything' }, { optedOutAt: '2026-03-04T10:00:00Z' })
  worker.use(
    emailConsent({
      state: 'opted_out',
      optOuts: [BROADCASTS_OPT_OUT, everything],
      optedOutBy: everything,
    }),
  )

  const { screen } = await renderChannels()

  await screen.getByRole('button', { name: 'Opted out' }).click()
  await expect
    .element(screen.getByRole('dialog').getByText('Opted out of everything'))
    .toBeInTheDocument()
  await expect.element(screen.getByRole('dialog').getByText(/^Since .*2026/)).toBeInTheDocument()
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

test('a verified address says how and when, apart from a consent nobody recorded', async () => {
  serveContactChannels({
    ...ADA,
    emailVerification: { via: 'server', verifiedAt: TIMESTAMPS.createdAt, captured: false },
  })
  worker.use(emailConsent({ confirmation: null }))

  const { screen } = await renderChannels()

  await expect
    .element(settingOf(screen, 'Address'))
    .toHaveTextContent(`Verified by your server, ${formatDateTime(TIMESTAMPS.createdAt, 'en')}`)
  await expect.element(screen.getByText('No confirmation recorded')).toBeInTheDocument()
  await expect.element(screen.getByText(/^Your site has not said/)).not.toBeInTheDocument()
})

test('an address confirmed in a Captured message says that only a Test inbox counts it', async () => {
  serveContactChannels({
    ...ADA,
    emailVerification: { via: 'person', verifiedAt: TIMESTAMPS.createdAt, captured: true },
  })
  worker.use(emailConsent({ confirmation: null }))

  const { screen } = await renderChannels()

  await expect
    .element(settingOf(screen, 'Address'))
    .toHaveTextContent('Given through a Captured message: counts only for Test inbox sends')
  await expect
    .element(screen.getByText(/^Your site has not said that this address is verified/))
    .toBeVisible()
  await expectAccessible()
})

test('an address that rests on a vouched Connection names it', async () => {
  serveContactChannels({
    ...ADA,
    emailVerification: { via: 'connection', verifiedAt: TIMESTAMPS.createdAt, captured: false },
  })
  worker.use(
    getSiteContactConsentsGetMockHandler(
      contactConsent([channelConsent({})], {
        emailVerifiedThrough: { id: testId(12), name: 'Spring newsletter' },
      }),
    ),
  )

  const { screen } = await renderChannels()

  await expect
    .element(settingOf(screen, 'Address'))
    .toHaveTextContent(
      `Verified because your team vouched for the subscribers of Spring newsletter, ${formatDateTime(TIMESTAMPS.createdAt, 'en')}`,
    )
  await expectAccessible()
})

test('an address with a recorded consent can still be not verified', async () => {
  worker.use(
    emailConsent({
      confirmation: {
        provenance: 'imported',
        wording: null,
        source: null,
        brand: null,
        confirmedAt: TIMESTAMPS.createdAt,
        captured: false,
      },
    }),
  )

  const { screen } = await renderChannels()

  await expect.element(settingOf(screen, 'Address')).toHaveTextContent('Not verified')
  await expect
    .element(settingOf(screen, 'Confirmed'))
    .toHaveTextContent(formatDateTime(TIMESTAMPS.createdAt, 'en'))
})

test('the Confirmation shows how and when, and its evidence when it carries some', async () => {
  worker.use(
    emailConsent({
      confirmation: {
        provenance: 'imported',
        wording: 'Send me the Acme newsletter',
        source: 'checkout form',
        brand: 'Acme',
        confirmedAt: TIMESTAMPS.createdAt,
        captured: false,
      },
    }),
  )

  const { screen } = await renderChannels()

  await expect
    .element(settingOf(screen, 'Confirmed'))
    .toHaveTextContent(formatDateTime(TIMESTAMPS.createdAt, 'en'))
  await expect.element(settingOf(screen, 'How')).toHaveTextContent('Recorded with evidence')
  await expect
    .element(settingOf(screen, 'Consent wording'))
    .toHaveTextContent('Send me the Acme newsletter')
  await expect.element(settingOf(screen, 'Source')).toHaveTextContent('checkout form')
  await expect.element(settingOf(screen, 'Brand')).toHaveTextContent('Acme')
})

test('a Confirmation without evidence shows no evidence rows', async () => {
  worker.use(
    emailConsent({
      confirmation: {
        provenance: 'double_opt_in',
        wording: null,
        source: null,
        brand: null,
        confirmedAt: TIMESTAMPS.createdAt,
        captured: false,
      },
    }),
  )

  const { screen } = await renderChannels()

  await expect.element(settingOf(screen, 'How')).toHaveTextContent('Double opt-in')
  expect(settingOf(screen, 'Consent wording').query()).toBeNull()
  expect(settingOf(screen, 'Source').query()).toBeNull()
})

// The Workspace's Automation that sends email, which Record opt-out offers.
const WELCOME_SERIES = liveAutomation({ id: AUTOMATION_ID })

const ONLY_THE_PERSON = 'Only the person can undo an opt-out'

test('an address that left only an Automation can receive, with the opt-out listed under it', async () => {
  worker.use(
    emailConsent({
      state: 'may_receive',
      optOuts: [
        optOut(
          { kind: 'automation', automationId: AUTOMATION_ID },
          { via: 'link', message: { broadcastId: null, automationId: AUTOMATION_ID } },
        ),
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
  worker.use(
    emailConsent({
      state: 'opted_out',
      optOuts: [
        optOut({ kind: 'everything' }),
        optOut(
          { kind: 'broadcasts' },
          { via: 'one_click', message: { broadcastId: BROADCAST_ID, automationId: null } },
        ),
      ],
    }),
  )

  const { screen } = await renderChannels()

  await expect
    .element(screen.getByRole('row', { name: /^Everything .* Recorded by hand -$/ }))
    .toBeVisible()
  const broadcasts = screen.getByRole('row', {
    name: /^All broadcasts .* One-click unsubscribe Spring sale$/,
  })
  await expect.element(broadcasts).toBeVisible()
  await expect
    .element(broadcasts.getByRole('link', { name: 'Spring sale' }))
    .toHaveAttribute('href', `/workspaces/101/email-broadcasts/${BROADCAST_ID}/report`)
  await expect.element(screen.getByText(ONLY_THE_PERSON)).toBeVisible()
})

test('an opt-out recorded before the way was kept shows a dash for how', async () => {
  worker.use(
    emailConsent({
      state: 'opted_out',
      optOuts: [optOut({ kind: 'everything' }, { via: null })],
    }),
  )

  const { screen } = await renderChannels()

  await expect.element(screen.getByRole('row', { name: /^Everything .* - -$/ })).toBeVisible()
})

test('the section sends a confirmation request after confirming, and the address row has none', async () => {
  const asked: string[] = []
  worker.use(
    emailConsent({ state: 'needs_confirmation' }),
    http.post<{ workspaceId: string; contactId: string }>(
      getSiteConfirmationRequestsCreateUrl(':workspaceId', ':contactId'),
      ({ params }) => {
        asked.push(params.contactId)
        return HttpResponse.json({ outcome: 'sent' })
      },
    ),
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
    getSiteContactsGetMockHandler({ ...ADA, email: '' }),
    getSiteContactConsentsGetMockHandler(
      contactConsent([channelConsent({ channel: 'sms', destination: '+14155550810' })]),
    ),
  )

  const { screen } = await renderChannels()

  await expect.element(screen.getByRole('heading', { name: 'SMS' })).toBeVisible()
  expect(screen.getByRole('heading', { name: 'Email' }).query()).toBeNull()
  expect(screen.getByRole('button', { name: 'Send confirmation request' }).query()).toBeNull()
})

test('an Automation the read does not name (gone since) shows a dash', async () => {
  worker.use(
    emailConsent(
      {
        state: 'may_receive',
        optOuts: [optOut({ kind: 'automation', automationId: AUTOMATION_ID }, { via: 'link' })],
      },
      { automations: [], broadcasts: [], topics: [] },
    ),
  )

  const { screen } = await renderChannels()

  await expect.element(screen.getByRole('row', { name: /^- .* Unsubscribe link -$/ })).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Can receive' })).toBeVisible()
  await expect.element(screen.getByText(ONLY_THE_PERSON)).toBeVisible()
})

// The consent read of Ada, which lists the opt-out the page records once its request is seen.
function recordingOptOut(recorded: StandingOptOut) {
  const bodies: unknown[] = []
  const targets: string[] = []
  worker.use(
    http.get<{ workspaceId: string; contactId: string }>(
      getSiteContactConsentsGetUrl(':workspaceId', ':contactId'),
      () =>
        HttpResponse.json(
          contactConsent(
            [channelConsent({ optOuts: bodies.length > 0 ? [recorded] : [] })],
            SENDERS,
          ),
        ),
    ),
    http.post<{ workspaceId: string; contactId: string }, ContactOptOutInput>(
      getSiteContactOptOutsCreateUrl(':workspaceId', ':contactId'),
      recording(bodies),
    ),
    http.get<{ workspaceId: string }>(getSiteAutomationsListUrl(':workspaceId'), ({ request }) => {
      targets.push(requestTarget(request))
      return HttpResponse.json(page([WELCOME_SERIES]))
    }),
  )
  return { bodies, targets }
}

test('Record opt-out offers each scope, asks first, and the new row appears in the section', async () => {
  const { bodies, targets } = recordingOptOut(
    optOut({ kind: 'automation', automationId: AUTOMATION_ID }),
  )

  const { screen } = await renderChannels()

  await screen.getByRole('button', { name: 'Record opt-out' }).click()
  const menu = screen.getByRole('menu')
  await expect.element(menu.getByRole('menuitem', { name: 'All broadcasts' })).toBeVisible()
  await expect.element(menu.getByRole('menuitem', { name: 'Everything' })).toBeVisible()
  await menu.getByRole('menuitem', { name: 'Welcome series' }).click()
  const dialog = screen.getByRole('dialog')
  await expect.element(dialog.getByText(/Only the person can undo this opt-out/)).toBeVisible()
  await expect.element(dialog.getByText(/A matching exit event ends the enrollment/)).toBeVisible()
  expect(bodies).toEqual([])
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Record opt-out' }).click()

  await expect.element(screen.getByText('Opt-out recorded')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('row', { name: /^Welcome series .* Recorded by hand -$/ }))
    .toBeVisible()
  expect(bodies).toEqual([
    { channel: 'email', sendingSource: { kind: 'automation', automationId: AUTOMATION_ID } },
  ])
  // Only the unarchived Automations that send email are offered: the list keeps them.
  expect(new Set(targets)).toEqual(
    new Set(['GET /ui/workspaces/101/automations?sendsEmail=true&pageSize=100']),
  )
})

test('an opt-out of a Topic is recorded as one, named by the Topic, and leaves the address able to receive', async () => {
  const { bodies } = recordingOptOut(optOut({ kind: 'topic', topicId: TOPIC_ID }))
  worker.use(
    getSiteTopicChoicesListMockHandler(({ request }) =>
      answerOf(
        new Map([['true', page([{ id: TOPIC_ID, name: 'Promotions', archived: true }])]]),
        new URL(request.url).searchParams.get('includeArchived'),
      ),
    ),
  )

  const { screen } = await renderChannels()

  await screen.getByRole('button', { name: 'Record opt-out' }).click()
  await screen.getByRole('menuitem', { name: 'Choose a topic' }).click()
  await screen.getByRole('combobox', { name: 'Topic' }).click()
  await screen.getByRole('option', { name: 'Promotions (archived)' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Record opt-out' }).click()

  await expect
    .element(screen.getByRole('row', { name: /^Promotions .* Recorded by hand -$/ }))
    .toBeVisible()
  expect(bodies).toEqual([
    { channel: 'email', sendingSource: { kind: 'topic', topicId: TOPIC_ID } },
  ])
})

test('an opt-out of all broadcasts is recorded as one, after its confirmation', async () => {
  const { bodies } = recordingOptOut(optOut({ kind: 'broadcasts' }))

  const { screen } = await renderChannels()

  await screen.getByRole('button', { name: 'Record opt-out' }).click()
  await screen.getByRole('menuitem', { name: 'All broadcasts' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Record opt-out' }).click()

  await expect
    .element(screen.getByRole('row', { name: /^All broadcasts .* Recorded by hand -$/ }))
    .toBeVisible()
  expect(bodies).toEqual([{ channel: 'email', sendingSource: { kind: 'broadcasts' } }])
})

test('a scope the address already left is not offered again', async () => {
  worker.use(
    getSiteAutomationsListMockHandler(page([WELCOME_SERIES])),
    emailConsent({
      state: 'opted_out',
      optOuts: [
        optOut({ kind: 'broadcasts' }, { via: 'link' }),
        optOut({ kind: 'automation', automationId: AUTOMATION_ID }, { via: 'link' }),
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
  const everything = optOut({ kind: 'everything' }, { via: 'link' })
  worker.use(emailConsent({ state: 'opted_out', optOuts: [everything], optedOutBy: everything }))

  const { screen } = await renderChannels()

  await expect.element(screen.getByRole('button', { name: 'Opted out' })).toBeVisible()
  expect(screen.getByRole('button', { name: 'Record opt-out' }).query()).toBeNull()
})
