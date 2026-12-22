import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type {
  SiteCreateSmsBroadcastInput,
  SiteCreateTelegramBroadcastInput,
  SiteCreateEmailBroadcastInput,
} from '../../generated/site-orval/models.ts'
import { getSiteBroadcastsListMockHandler } from '../../generated/site-orval/site-broadcasts/site-broadcasts.msw.ts'
import {
  getSiteSmsBroadcastsCreateUrl,
  getSiteTelegramBroadcastsCreateUrl,
  getSiteEmailBroadcastsCreateUrl,
} from '../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { getSiteIntegrationsListMockHandler } from '../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { Route as broadcastsRoute } from '../../routes/workspaces/$workspaceId/broadcasts.tsx'
import { Route as newBroadcastRoute } from '../../routes/workspaces/$workspaceId/broadcasts/new.tsx'
import { Route as emailEditRoute } from '../../routes/workspaces/$workspaceId/email-broadcasts/$broadcastId/edit.tsx'
import { Route as smsEditRoute } from '../../routes/workspaces/$workspaceId/sms-broadcasts/$broadcastId/edit.tsx'
import { Route as telegramEditRoute } from '../../routes/workspaces/$workspaceId/telegram-broadcasts/$broadcastId/edit.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { leaveBeforeAnswer } from '../../test/leaveBeforeAnswer.ts'
import { DEFAULT_FOOTER, emailIntegration, page, testId } from '../../test/payloads.ts'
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
  await screen.getByRole('combobox', { name: 'Channel' }).click()
  await screen.getByRole('option', { name }).click()
}

// The Workspace sends email and SMS; its Telegram bot is disabled.
const SENDERS = [
  emailIntegration(testId(1), 'Primary SMTP', { isDefault: true }),
  { ...emailIntegration(testId(2), 'Gateway'), channel: 'sms' as const },
]
const BOT = { ...emailIntegration(testId(3), 'Bot'), channel: 'telegram' as const }
const INTEGRATIONS = [...SENDERS, { ...BOT, enabled: false }]

// A new Broadcast is its name and its Channel (ADR 0080): Create makes the draft and opens its
// editor. SMS has a create of its own (ADR 0210), which takes the name and leaves the text blank,
// and its editor is on its own route.
test('Add, in the header and in the empty list, leads to the address of a new broadcast', async () => {
  worker.use(getSiteIntegrationsListMockHandler(INTEGRATIONS))
  const { screen, router } = await renderBroadcasts(`${LIST}?page=2`)
  await expect.element(screen.getByText('No broadcasts yet')).toBeVisible()

  const links = screen.getByRole('link', { name: 'Add broadcast' })
  await expect.element(links.first()).toHaveAttribute('href', `${NEW}?page=2`)
  await expect.element(links.last()).toHaveAttribute('href', `${NEW}?page=2`)
  await links.last().click()

  await expect.element(screen.getByRole('dialog', { name: 'New broadcast' })).toBeVisible()
  expect(router.state.location.pathname).toBe(NEW)
  expect(router.state.location.search).toMatchObject({ page: 2 })
})

test('Cancel returns to the list as it was searched', async () => {
  worker.use(getSiteIntegrationsListMockHandler(INTEGRATIONS))
  const { screen, router } = await renderBroadcasts(`${NEW}?search=spring&page=2`)
  await screen.getByRole('textbox', { name: 'Name' }).fill('Half typed')

  await screen.getByRole('button', { name: 'Cancel' }).click()

  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
  expect(router.state.location.pathname).toBe(LIST)
  expect(router.state.location.search).toEqual({ search: 'spring', page: 2 })
})

test('Back after a broadcast is created does not return to the sent form', async () => {
  worker.use(
    getSiteIntegrationsListMockHandler(INTEGRATIONS),
    http.post<{ workspaceId: string }, SiteCreateEmailBroadcastInput>(
      getSiteEmailBroadcastsCreateUrl(':workspaceId'),
      recording([], { id: testId(42), name: 'Spring' }, 201),
    ),
  )
  const { screen, router } = await renderBroadcasts(LIST)
  await screen.getByRole('link', { name: 'Add broadcast' }).first().click()
  await screen.getByRole('textbox', { name: 'Name' }).fill('Spring')
  await pickChannel(screen, /^Email/)
  await screen.getByRole('button', { name: 'Create' }).click()
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(routeMount(emailEditRoute, { workspaceId: '101', broadcastId: testId(42) }).initialPath)

  router.history.back()

  await expect.poll(() => router.state.location.pathname).toBe(LIST)
})

test('an SMS broadcast is created through its own endpoint and opens on its own route', async () => {
  const bodies: unknown[] = []
  worker.use(
    getSiteIntegrationsListMockHandler(INTEGRATIONS),
    http.post<{ workspaceId: string }, SiteCreateSmsBroadcastInput>(
      getSiteSmsBroadcastsCreateUrl(':workspaceId'),
      recording(bodies, { id: testId(42), name: 'Spring' }, 201),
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

test('a Workspace without senders can create a Telegram draft and open its editor', async () => {
  const bodies: unknown[] = []
  worker.use(
    getSiteIntegrationsListMockHandler([]),
    http.post<{ workspaceId: string }, SiteCreateTelegramBroadcastInput>(
      getSiteTelegramBroadcastsCreateUrl(':workspaceId'),
      recording(bodies, { id: testId(42), name: 'News' }, 201),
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

// Email has a create of its own (ADR 0210) too, and its editor is on its own route.
test('an email broadcast is created through its own endpoint and opens on its own route', async () => {
  const bodies: unknown[] = []
  worker.use(
    getSiteIntegrationsListMockHandler(INTEGRATIONS),
    http.post<{ workspaceId: string }, SiteCreateEmailBroadcastInput>(
      getSiteEmailBroadcastsCreateUrl(':workspaceId'),
      recording(bodies, { id: testId(42), name: 'Spring' }, 201),
    ),
  )
  const { screen, router } = await renderBroadcasts()

  await screen.getByRole('textbox', { name: 'Name' }).fill('Spring')
  await pickChannel(screen, /^Email/)
  await screen.getByRole('button', { name: 'Create' }).click()

  // The draft starts with the Brand kit's footer (ADR 0255), the default while the kit has none.
  await expect
    .poll(() => bodies)
    .toEqual([{ name: 'Spring', content: { channel: 'email', doc: DEFAULT_FOOTER } }])
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(routeMount(emailEditRoute, { workspaceId: '101', broadcastId: testId(42) }).initialPath)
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
      recording(bodies, { id: testId(42), name: 'Spring' }, 201),
    ),
  )
  const { screen } = await renderBroadcasts()

  await expect.element(screen.getByRole('combobox', { name: 'Channel' })).toHaveValue('')
  await screen.getByRole('textbox', { name: 'Name' }).fill('Spring')
  await screen.getByRole('button', { name: 'Create' }).click()

  await expect
    .element(screen.getByRole('combobox', { name: 'Channel' }))
    .toHaveAttribute('aria-invalid', 'true')
  expect(bodies).toEqual([])
})

// Every Channel can be picked, the ones that can send first: a Channel without a provider gets one
// from its draft's editor (ADR 0299).
test('every Channel is listed, the ones that can send first', async () => {
  worker.use(getSiteIntegrationsListMockHandler(INTEGRATIONS))
  const { screen } = await renderBroadcasts()

  await screen.getByRole('combobox', { name: 'Channel' }).click()

  const options = screen.getByRole('option')
  await expect
    .poll(() => options.elements().map((o) => o.querySelector('p')?.textContent ?? null))
    .toEqual(['Email', 'SMS', 'Telegram'])
  await expect.element(screen.getByRole('option', { name: /^Telegram/ })).toBeEnabled()
})

test('a success that arrives after the person left does not pull them back', async () => {
  worker.use(getSiteIntegrationsListMockHandler(INTEGRATIONS))
  const gate = requestGate()
  worker.use(
    http.post(getSiteEmailBroadcastsCreateUrl('101'), async () => {
      await gate.hold()
      return HttpResponse.json({ id: testId(42), name: 'Spring' }, { status: 201 })
    }),
  )
  const { screen, router, queryClient } = await renderBroadcasts()
  await screen.getByRole('textbox', { name: 'Name' }).fill('Spring')
  await pickChannel(screen, /^Email/)
  await screen.getByRole('button', { name: 'Create' }).click()
  await leaveBeforeAnswer({ gate, router, queryClient })
  expect(router.state.location.pathname).toBe('/elsewhere')
})
