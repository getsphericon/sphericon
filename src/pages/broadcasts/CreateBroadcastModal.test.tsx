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
  await screen.getByText('SMS').click()
  await screen.getByRole('button', { name: 'Create' }).click()

  await expect.poll(() => bodies).toEqual([{ name: 'Spring' }])
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(routeMount(smsEditRoute, { workspaceId: '101', broadcastId: testId(42) }).initialPath)
})

// Telegram has a create of its own too (ADR 0210), and its editor its own route. Here the
// Workspace's bot is enabled.
test('a Telegram broadcast is created through its own endpoint and opens on its own route', async () => {
  const bodies: unknown[] = []
  worker.use(
    handleSiteIntegrationsList({ body: [...SENDERS, BOT] }),
    handleSiteTelegramBroadcastsCreate(recording(bodies, { id: testId(42), name: 'News' }, 201)),
  )
  const { screen, router } = await renderWithRouter(
    <CreateBroadcastModal opened onClose={noop} />,
    LIST,
  )

  await screen.getByRole('textbox', { name: 'Name' }).fill('News')
  await screen.getByText('Telegram').click()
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
  await screen.getByRole('button', { name: 'Create' }).click()

  await expect.element(screen.getByText('A broadcast of this name exists')).toBeVisible()
  await expect
    .element(screen.getByRole('textbox', { name: 'Name' }))
    .toHaveAttribute('aria-invalid', 'true')
})

test('a Channel with no enabled Integration cannot be picked and links to its settings', async () => {
  worker.use(handleSiteIntegrationsList({ body: INTEGRATIONS }))
  const { screen } = await renderWithRouter(<CreateBroadcastModal opened onClose={noop} />, LIST)

  await expect.element(screen.getByRole('radio', { name: 'Telegram' })).toBeDisabled()
  await expect.element(screen.getByText(/^These channels have no provider yet:/)).toBeVisible()
  await expect
    .element(screen.getByRole('link', { name: 'Telegram' }))
    .toHaveAttribute('href', '/workspaces/101/settings/telegram')
})
