import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  handleSiteIntegrationsCreate,
  handleSiteIntegrationsList,
  handleSiteIntegrationsUpdate,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
import type { Permission, SiteIntegrationResource } from '../../../generated/site/types.gen.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/test-inbox.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { emailIntegration, testId, workspace as workspacePayload } from '../../../test/payloads.ts'
import { recording } from '../../../test/recording.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { linkTarget, routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { TestInboxPage } from './test-inbox.tsx'

const smtp = emailIntegration(testId(1), 'Primary SMTP', { isDefault: true })
const inbox = (isDefault: boolean): SiteIntegrationResource =>
  emailIntegration(testId(2), 'Test inbox', {
    provider: 'generic',
    isDefault,
    config: { kind: 'generic', providerId: 'inbox', channel: 'email', values: {}, address: '' },
  })

async function render(permissions: Permission[], rows: SiteIntegrationResource[]) {
  const workspace = workspacePayload({ postalAddress: null, permissions, role: 'member' })
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteIntegrationsList(() => HttpResponse.json(rows)),
  )
  const { screen } = await renderWithRouter(
    <TestInboxPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )
  return { screen, workspaceId: workspace.id }
}

test('explains the Test inbox and turns it on without making it the default', async () => {
  const bodies: unknown[] = []
  const workspace = workspacePayload({
    postalAddress: null,
    permissions: ['integrations:manage'],
    role: 'member',
  })
  let rows: SiteIntegrationResource[] = [smtp]
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteIntegrationsList(() => HttpResponse.json(rows)),
    handleSiteIntegrationsCreate(async ({ request }) => {
      bodies.push(await request.json())
      rows = [smtp, inbox(false)]
      return HttpResponse.json(rows[1], { status: 201 })
    }),
  )
  const { screen } = await renderWithRouter(
    <TestInboxPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )

  await expect.element(screen.getByRole('heading', { level: 1, name: 'Test inbox' })).toBeVisible()
  await expect.element(screen.getByText('Sending provider', { exact: true })).toBeVisible()
  await expect.element(screen.getByText('Off', { exact: true })).toBeVisible()
  await expect
    .element(screen.getByRole('link', { name: 'Sending providers' }))
    .not.toBeInTheDocument()
  await expect
    .element(screen.getByText(/keeps every message it is given and delivers none/))
    .toBeVisible()
  await expect.element(screen.getByText(/before a real provider or DNS exists/)).toBeVisible()
  await expect
    .element(screen.getByText(/only when the Test inbox is chosen for it or is the default/))
    .toBeVisible()
  await expect
    .element(screen.getByRole('link', { name: 'Captured messages' }))
    .not.toBeInTheDocument()
  await expectAccessible()

  await screen.getByRole('button', { name: 'Turn on' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([{ config: { kind: 'generic', providerId: 'inbox', channel: 'email', values: {} } }])
  const link = screen.getByRole('link', { name: 'Captured messages' })
  await expect.element(link).toBeVisible()
  expect(linkTarget(link.element()).path).toBe(`/workspaces/${workspace.id}/captured-messages`)
  await expect.element(screen.getByRole('button', { name: 'Set as default' })).toBeVisible()
  await expect.element(screen.getByText(/is not delivered/)).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Turn on' })).not.toBeInTheDocument()
  await expectAccessible()
})

test('makes the Test inbox the default on request', async () => {
  const bodies: unknown[] = []
  const { screen } = await render(['integrations:manage'], [smtp, inbox(false)])
  worker.use(handleSiteIntegrationsUpdate(recording(bodies, inbox(true))))

  await screen.getByRole('button', { name: 'Set as default' }).click()

  await expect.poll(() => bodies).toEqual([{ isDefault: true }])
})

test('warns while the Test inbox is the default that email is not delivered', async () => {
  const { screen } = await render(['integrations:manage'], [inbox(true)])

  await expect
    .element(screen.getByText(/Email sent through the default is not delivered/))
    .toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Set as default' }))
    .not.toBeInTheDocument()
  await expectAccessible()
})

test('shows a Member without the permission to manage Integrations no control that changes it', async () => {
  const { screen } = await render([], [smtp])

  await expect.element(screen.getByText(/keeps every message it is given/)).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Turn on' })).not.toBeInTheDocument()
  await expectAccessible()
})

test('shows a Member the Captured messages link but no default control once it is on', async () => {
  const { screen } = await render([], [inbox(true)])

  await expect.element(screen.getByRole('link', { name: 'Captured messages' })).toBeVisible()
  await expect
    .element(screen.getByText(/Email sent through the default is not delivered/))
    .toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Set as default' }))
    .not.toBeInTheDocument()
})
