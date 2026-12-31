import { expect, test } from 'vitest'

import type {
  SiteEventBroadcastReference,
  SiteEventReference,
  SiteEventResource,
} from '../../generated/site-orval/models.ts'
import {
  getSiteEventsActionsMockHandler,
  getSiteEventsListMockHandler,
} from '../../generated/site-orval/site-events/site-events.msw.ts'
import { Route as activityRoute } from '../../routes/workspaces/$workspaceId/activity.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { eventActions, page, siteEvent, testId } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { ActivityPage } from './page.tsx'

const WORKSPACE_ID = '101'
const mount = routeMount(activityRoute, { workspaceId: WORKSPACE_ID })

// An Event as the feed answers it: what its row names comes resolved by the server, none unless
// a test spreads it in.
const event = (id: string, action: string, properties: Record<string, unknown>) =>
  siteEvent({ id, subjectId: `s:${id}`, action, properties })

// The Onboarding Automation and the Launch Broadcast as the Workspace has them.
const onboarding: SiteEventReference = { id: testId(7), name: 'Onboarding' }
const launch: SiteEventBroadcastReference = { id: testId(5), name: 'Launch', channel: 'email' }

function serve(...items: SiteEventResource[]) {
  worker.use(
    getSiteEventsActionsMockHandler(eventActions()),
    getSiteEventsListMockHandler(page(items)),
  )
}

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
  await expectAccessible()
})
