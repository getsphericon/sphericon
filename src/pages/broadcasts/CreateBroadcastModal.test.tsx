import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type {
  SiteCreateSmsBroadcastInput,
  SiteCreateTelegramBroadcastInput,
  SiteCreateEmailBroadcastInput,
  SiteCreateWhatsAppBroadcastInput,
} from '../../generated/site-orval/models.ts'
import { getSiteBroadcastsListMockHandler } from '../../generated/site-orval/site-broadcasts/site-broadcasts.msw.ts'
import {
  getSiteSmsBroadcastsCreateUrl,
  getSiteTelegramBroadcastsCreateUrl,
  getSiteEmailBroadcastsCreateUrl,
  getSiteWhatsAppBroadcastsCreateUrl,
} from '../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { getSiteIntegrationsListMockHandler } from '../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteSegmentsGetMockHandler } from '../../generated/site-orval/site-segments/site-segments.msw.ts'
import { Route as broadcastsRoute } from '../../routes/workspaces/$workspaceId/broadcasts.tsx'
import { Route as newBroadcastRoute } from '../../routes/workspaces/$workspaceId/broadcasts/new.tsx'
import { Route as emailEditRoute } from '../../routes/workspaces/$workspaceId/email-broadcasts/$broadcastId/edit.tsx'
import { Route as smsEditRoute } from '../../routes/workspaces/$workspaceId/sms-broadcasts/$broadcastId/edit.tsx'
import { Route as telegramEditRoute } from '../../routes/workspaces/$workspaceId/telegram-broadcasts/$broadcastId/edit.tsx'
import { Route as whatsappEditRoute } from '../../routes/workspaces/$workspaceId/whatsapp-broadcasts/$broadcastId/edit.tsx'
import { EVERYONE } from '../../test/broadcastEditor.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { leaveBeforeAnswer } from '../../test/leaveBeforeAnswer.ts'
import {
  emailBroadcast,
  smsBroadcast,
  telegramBroadcast,
  whatsAppBroadcast,
  DEFAULT_FOOTER,
  emailIntegration,
  page,
  testId,
} from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { NewBroadcastModal } from './CreateBroadcastModal.tsx'
import { BroadcastsListPage } from './list.tsx'

const LIST_ROUTE = routeMount(broadcastsRoute, { workspaceId: '101' })
const LIST = '/workspaces/101/broadcasts'
const NEW = `${LIST}/new`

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

test('an SMS broadcast is created through its own endpoint and opens on its own route', async () => {
  const bodies: unknown[] = []
  worker.use(
    getSiteIntegrationsListMockHandler(INTEGRATIONS),
    http.post<{ workspaceId: string }, SiteCreateSmsBroadcastInput>(
      getSiteSmsBroadcastsCreateUrl(':workspaceId'),
      recording(bodies, smsBroadcast({ id: testId(42), name: 'Spring' }), 201),
    ),
  )
  const { screen, router } = await renderBroadcasts()

  await expect.element(screen.getByRole('dialog', { name: 'New broadcast' })).toBeVisible()
  await expectAccessible()
  await screen.getByRole('textbox', { name: 'Name' }).fill('Spring')
  await pickChannel(screen, /^SMS/)
  await screen.getByRole('button', { name: 'Create' }).click()

  await expect.poll(() => bodies).toEqual([{ name: 'Spring' }])
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(routeMount(smsEditRoute, { workspaceId: '101', broadcastId: testId(42) }).initialPath)
})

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
  const { screen } = await renderBroadcasts(
    `${NEW}?segmentId=${encodeURIComponent(JSON.stringify(EVERYONE.id))}`,
  )

  await expect.element(screen.getByText('Audience: Big spenders')).toBeVisible()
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
  const { screen, router } = await renderBroadcasts(
    `${NEW}?segmentId=${encodeURIComponent(JSON.stringify(EVERYONE.id))}`,
  )

  await screen.getByRole('button', { name: 'Cancel' }).click()

  await expect.poll(() => router.state.location.href).toBe(LIST)
})

test('a Workspace without senders can create a Telegram draft and open its editor', async () => {
  const bodies: unknown[] = []
  worker.use(
    getSiteIntegrationsListMockHandler([]),
    http.post<{ workspaceId: string }, SiteCreateTelegramBroadcastInput>(
      getSiteTelegramBroadcastsCreateUrl(':workspaceId'),
      recording(bodies, telegramBroadcast({ id: testId(42), name: 'News' }), 201),
    ),
  )
  const { screen, router } = await renderBroadcasts()

  await screen.getByRole('textbox', { name: 'Name' }).fill('News')
  await pickChannel(screen, /^Telegram/)
  await screen.getByRole('button', { name: 'Create' }).click()

  await expect.poll(() => bodies).toEqual([{ name: 'News' }])
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(
      routeMount(telegramEditRoute, { workspaceId: '101', broadcastId: testId(42) }).initialPath,
    )
})

test('a WhatsApp broadcast is created through its own endpoint and opens on its own route', async () => {
  const bodies: unknown[] = []
  worker.use(
    getSiteIntegrationsListMockHandler(INTEGRATIONS),
    http.post<{ workspaceId: string }, SiteCreateWhatsAppBroadcastInput>(
      getSiteWhatsAppBroadcastsCreateUrl(':workspaceId'),
      recording(bodies, whatsAppBroadcast({ id: testId(42), name: 'Offer' }), 201),
    ),
  )
  const { screen, router } = await renderBroadcasts()

  await screen.getByRole('textbox', { name: 'Name' }).fill('Offer')
  await pickChannel(screen, /^WhatsApp/)
  await screen.getByRole('button', { name: 'Create' }).click()

  await expect.poll(() => bodies).toEqual([{ name: 'Offer' }])
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(
      routeMount(whatsappEditRoute, { workspaceId: '101', broadcastId: testId(42) }).initialPath,
    )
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

// A refusal the server names the name by shows under it, not as a toast.
test('a refused name shows under its field', async () => {
  worker.use(
    getSiteIntegrationsListMockHandler(INTEGRATIONS),
    http.post<{ workspaceId: string }, SiteCreateEmailBroadcastInput>(
      getSiteEmailBroadcastsCreateUrl(':workspaceId'),
      () => siteRefusal(400, { fields: { name: 'A broadcast of this name exists' } }),
    ),
  )
  const { screen } = await renderBroadcasts()

  await screen.getByRole('textbox', { name: 'Name' }).fill('Spring')
  await pickChannel(screen, /^Email/)
  await screen.getByRole('button', { name: 'Create' }).click()

  await expect.element(screen.getByText('A broadcast of this name exists')).toBeVisible()
  await expect
    .element(screen.getByRole('textbox', { name: 'Name' }))
    .toHaveAttribute('aria-invalid', 'true')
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
