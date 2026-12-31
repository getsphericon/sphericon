import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import type {
  ChannelConsent,
  StandingOptOut,
  ContactOptOutInput,
} from '../../generated/site-orval/models.ts'
import { getSiteAutomationsListUrl } from '../../generated/site-orval/site-automations/site-automations.ts'
import { getSiteContactConsentsGetMockHandler } from '../../generated/site-orval/site-consent/site-consent.msw.ts'
import {
  getSiteConfirmationRequestsCreateUrl,
  getSiteContactConsentsGetUrl,
  getSiteContactOptOutsCreateUrl,
} from '../../generated/site-orval/site-consent/site-consent.ts'
import { getSiteTopicChoicesListMockHandler } from '../../generated/site-orval/site-topics/site-topics.msw.ts'
import { answerOf } from '../../test/answers.ts'
import { renderChannels, serveContactChannels } from '../../test/contactChannels.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  channelConsent,
  contactConsent,
  liveAutomation,
  optOut,
  page,
  testId,
} from '../../test/payloads.ts'
import { recording, requestTarget } from '../../test/recording.ts'
import { worker } from '../../test/worker.ts'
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
function emailConsent(fields: Partial<ChannelConsent>) {
  return getSiteContactConsentsGetMockHandler(contactConsent([channelConsent(fields)], SENDERS))
}

// The Workspace's Automation that sends email, which Record opt-out offers.
const WELCOME_SERIES = liveAutomation({ id: AUTOMATION_ID })

test('the section sends a confirmation request after confirming', async () => {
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
