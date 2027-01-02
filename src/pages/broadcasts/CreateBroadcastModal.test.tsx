import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type {
  SiteCreateSmsBroadcastInput,
  SiteCreateEmailBroadcastInput,
} from '../../generated/site-orval/models.ts'
import { getSiteBroadcastsListMockHandler } from '../../generated/site-orval/site-broadcasts/site-broadcasts.msw.ts'
import {
  getSiteSmsBroadcastsCreateUrl,
  getSiteEmailBroadcastsCreateUrl,
} from '../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { getSiteIntegrationsListMockHandler } from '../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteSegmentsGetMockHandler } from '../../generated/site-orval/site-segments/site-segments.msw.ts'
import { Route as broadcastsRoute } from '../../routes/workspaces/$workspaceId/broadcasts.tsx'
import { Route as newBroadcastRoute } from '../../routes/workspaces/$workspaceId/broadcasts/new.tsx'
import { Route as emailEditRoute } from '../../routes/workspaces/$workspaceId/email-broadcasts/$broadcastId/edit.tsx'
import { EVERYONE } from '../../test/broadcastEditor.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { leaveBeforeAnswer } from '../../test/leaveBeforeAnswer.ts'
import {
  emailBroadcast,
  smsBroadcast,
  DEFAULT_FOOTER,
  emailIntegration,
  page,
  testId,
} from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { routeMount, routePath, withSearch } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { NewBroadcastModal } from './CreateBroadcastModal.tsx'
import { BroadcastsListPage } from './list.tsx'

const LIST_ROUTE = routeMount(broadcastsRoute, { workspaceId: '101' })
const LIST = LIST_ROUTE.initialPath
const NEW = routePath(newBroadcastRoute, { workspaceId: '101' })
// The dialog opened from a segment: the router quotes an id of digits.
const NEW_TO_EVERYONE = withSearch(
  { initialPath: NEW },
  { segmentId: JSON.stringify(EVERYONE.id) },
).initialPath

async function renderBroadcasts(initialPath = NEW) {
  worker.use(getSiteBroadcastsListMockHandler(page([])))
  return renderWithRouter(<BroadcastsListPage />, {
    ...LIST_ROUTE,
    initialPath,
    destinations: [{ route: newBroadcastRoute, ui: <NewBroadcastModal /> }],
  })
}

type Screen = Awaited<ReturnType<typeof renderWithRouter>>['screen']

async function pickChannel(screen: Screen, name: RegExp) {
  await screen.getByRole('radiogroup', { name: 'Channel' }).getByRole('radio', { name }).click()
}

// The Workspace sends email and SMS; its Telegram bot is disabled.
const SENDERS = [
  emailIntegration(testId(1), 'Primary SMTP', { isDefault: true }),
  { ...emailIntegration(testId(2), 'Gateway'), channel: 'sms' as const },
]
const BOT = { ...emailIntegration(testId(3), 'Bot'), channel: 'telegram' as const }
const INTEGRATIONS = [...SENDERS, { ...BOT, enabled: false }]

test('a broadcast opened from a segment names it and starts with it as its audience', async () => {
  const bodies: unknown[] = []
  worker.use(
    getSiteIntegrationsListMockHandler(INTEGRATIONS),
    getSiteSegmentsGetMockHandler({ ...EVERYONE, name: 'Big spenders' }),
    http.post<{ workspaceId: string }, SiteCreateSmsBroadcastInput>(
      getSiteSmsBroadcastsCreateUrl(':workspaceId'),
      recording(bodies, smsBroadcast({ id: testId(42), name: 'Spring' }), 201),
    ),
  )
  const { screen } = await renderBroadcasts(NEW_TO_EVERYONE)

  await expect.element(screen.getByText('Audience: Big spenders')).toBeVisible()
  await expectAccessible()
  await screen.getByRole('textbox', { name: 'Name' }).fill('Spring')
  await pickChannel(screen, /^SMS/)
  await screen.getByRole('button', { name: 'Create' }).click()

  await expect.poll(() => bodies).toEqual([{ name: 'Spring', segmentId: EVERYONE.id }])
})

test('closing a broadcast opened from a segment leaves the list as it is, without the segment', async () => {
  worker.use(
    getSiteIntegrationsListMockHandler(INTEGRATIONS),
    getSiteSegmentsGetMockHandler(EVERYONE),
  )
  const { screen, router } = await renderBroadcasts(NEW_TO_EVERYONE)

  await screen.getByRole('button', { name: 'Cancel' }).click()

  await expect.poll(() => router.state.location.href).toBe(LIST)
})

// Email has a create of its own (ADR 0210) too, and its editor is on its own route.
test('an email broadcast is created from the list through its own endpoint, and Back does not return to the sent form', async () => {
  const bodies: unknown[] = []
  worker.use(
    getSiteIntegrationsListMockHandler(INTEGRATIONS),
    http.post<{ workspaceId: string }, SiteCreateEmailBroadcastInput>(
      getSiteEmailBroadcastsCreateUrl(':workspaceId'),
      recording(bodies, emailBroadcast({ id: testId(42), name: 'Spring' }), 201),
    ),
  )
  const { screen, router } = await renderBroadcasts(LIST)

  await screen.getByRole('link', { name: 'Add broadcast' }).first().click()
  await screen.getByRole('textbox', { name: 'Name' }).fill('Spring')
  await pickChannel(screen, /^Email/)
  await screen.getByRole('button', { name: 'Create' }).click()

  // The draft starts with the Brand kit's footer (ADR 0255), the default while the kit has none.
  await expect
    .poll(() => bodies)
    .toEqual([{ name: 'Spring', variants: [{ channel: 'email', doc: DEFAULT_FOOTER }] }])
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(routeMount(emailEditRoute, { workspaceId: '101', broadcastId: testId(42) }).initialPath)

  router.history.back()

  await expect.poll(() => router.state.location.pathname).toBe(LIST)
})

// The Channel cannot be changed once the draft exists, so none is picked for the person: Create
// without one names the field and writes nothing.
test('no Channel is picked until the person picks one', async () => {
  const bodies: unknown[] = []
  worker.use(
    getSiteIntegrationsListMockHandler(INTEGRATIONS),
    http.post<{ workspaceId: string }, SiteCreateEmailBroadcastInput>(
      getSiteEmailBroadcastsCreateUrl(':workspaceId'),
      recording(bodies, emailBroadcast({ id: testId(42), name: 'Spring' }), 201),
    ),
  )
  const { screen } = await renderBroadcasts()

  const channels = screen.getByRole('radiogroup', { name: 'Channel' })
  await expect.element(channels.getByRole('radio', { name: /^Email/ })).not.toBeChecked()
  await expect.element(channels.getByRole('radio', { name: /^SMS/ })).not.toBeChecked()
  await expect.element(channels.getByRole('radio', { name: /^Telegram/ })).not.toBeChecked()
  await screen.getByRole('textbox', { name: 'Name' }).fill('Spring')
  await screen.getByRole('button', { name: 'Create' }).click()

  await expect.element(channels).toHaveAttribute('aria-invalid', 'true')
  expect(bodies).toEqual([])
})

test('a success that arrives after the person left does not pull them back', async () => {
  worker.use(getSiteIntegrationsListMockHandler(INTEGRATIONS))
  const gate = requestGate()
  worker.use(
    http.post(getSiteEmailBroadcastsCreateUrl('101'), async () => {
      await gate.hold()
      return HttpResponse.json(emailBroadcast({ id: testId(42), name: 'Spring' }), { status: 201 })
    }),
  )
  const { screen, router, queryClient } = await renderBroadcasts()
  await screen.getByRole('textbox', { name: 'Name' }).fill('Spring')
  await pickChannel(screen, /^Email/)
  await screen.getByRole('button', { name: 'Create' }).click()
  await leaveBeforeAnswer({ gate, router, queryClient })
  expect(router.state.location.pathname).toBe('/elsewhere')
})
