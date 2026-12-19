import { noop } from 'es-toolkit'
import { expect, test } from 'vitest'

import {
  handleSiteEmailBroadcastsCreate,
  handleSiteIntegrationsList,
  handleSiteSmsBroadcastsCreate,
  handleSiteTelegramBroadcastsCreate,
} from '../../generated/site/msw.gen.ts'
import { Route as emailEditRoute } from '../../routes/workspaces/$workspaceId/broadcasts/email/$broadcastId/edit.tsx'
import { Route as broadcastsRoute } from '../../routes/workspaces/$workspaceId/broadcasts/index.tsx'
import { Route as smsEditRoute } from '../../routes/workspaces/$workspaceId/broadcasts/sms/$broadcastId/edit.tsx'
import { Route as telegramEditRoute } from '../../routes/workspaces/$workspaceId/broadcasts/telegram/$broadcastId/edit.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { DEFAULT_FOOTER, emailIntegration, testId } from '../../test/payloads.ts'
import { problem } from '../../test/problem.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { CreateBroadcastModal } from './CreateBroadcastModal.tsx'

const LIST = routeMount(broadcastsRoute, { workspaceId: '101' })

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
test('an SMS broadcast is created through its own endpoint and opens on its own route', async () => {
  const bodies: unknown[] = []
  worker.use(
    handleSiteIntegrationsList({ body: INTEGRATIONS }),
    handleSiteSmsBroadcastsCreate(recording(bodies, { id: testId(42), name: 'Spring' }, 201)),
  )
  const { screen, router } = await renderWithRouter(
    <CreateBroadcastModal opened onClose={noop} />,
    LIST,
  )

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
    handleSiteIntegrationsList({ body: [] }),
    handleSiteTelegramBroadcastsCreate(recording(bodies, { id: testId(42), name: 'News' }, 201)),
  )
  const { screen, router } = await renderWithRouter(
    <CreateBroadcastModal opened onClose={noop} />,
    LIST,
  )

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
    handleSiteIntegrationsList({ body: INTEGRATIONS }),
    handleSiteEmailBroadcastsCreate(recording(bodies, { id: testId(42), name: 'Spring' }, 201)),
  )
  const { screen, router } = await renderWithRouter(
    <CreateBroadcastModal opened onClose={noop} />,
    LIST,
  )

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
    handleSiteIntegrationsList({ body: INTEGRATIONS }),
    handleSiteEmailBroadcastsCreate(() =>
      problem(400, { errors: { name: ['A broadcast of this name exists'] } }),
    ),
  )
  const { screen } = await renderWithRouter(<CreateBroadcastModal opened onClose={noop} />, LIST)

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
    handleSiteIntegrationsList({ body: INTEGRATIONS }),
    handleSiteEmailBroadcastsCreate(recording(bodies, { id: testId(42), name: 'Spring' }, 201)),
  )
  const { screen } = await renderWithRouter(<CreateBroadcastModal opened onClose={noop} />, LIST)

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
test('the Channels that can send are listed before the ones not set up', async () => {
  worker.use(handleSiteIntegrationsList({ body: INTEGRATIONS }))
  const { screen } = await renderWithRouter(<CreateBroadcastModal opened onClose={noop} />, LIST)

  await screen.getByRole('combobox', { name: 'Channel' }).click()

  const ready = screen.getByRole('group', { name: 'Ready to send' })
  await expect.element(ready.getByRole('option', { name: /^Email/ })).toBeVisible()
  await expect.element(ready.getByRole('option', { name: /^SMS/ })).toBeVisible()
  const notSetUp = screen.getByRole('group', { name: 'Not set up yet' })
  await expect.element(notSetUp.getByRole('option', { name: /^Telegram/ })).toBeEnabled()
})
