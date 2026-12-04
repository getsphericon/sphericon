import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  handleSiteBrandKitGet,
  handleSiteBrandKitRecreateStarterTemplates,
  handleSiteBrandKitSave,
  handleSiteWorkspacesList,
} from '../../generated/site/msw.gen.ts'
import type {
  Permission,
  BrandKitResource,
  SiteWorkspaceResource,
} from '../../generated/site/types.gen.ts'
import { Route as brandKitRoute } from '../../routes/workspaces/$workspaceId/brand-kit.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { hex, workspace as workspacePayload } from '../../test/payloads.ts'
import { problem } from '../../test/problem.ts'
import { recording, requestTarget } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { BrandKitPage } from './page.tsx'

const workspace = (permissions: Permission[]): SiteWorkspaceResource =>
  workspacePayload({
    id: '1',
    collectKey: 'ck',
    postalAddress: null,
    permissions,
    mcpUrl: 'https://example.com/mcp',
    role: 'member',
  })

const renderPage = async (permissions: Permission[]) => {
  worker.use(handleSiteWorkspacesList({ body: [workspace(permissions)] }))
  return renderWithRouter(<BrandKitPage />, routeMount(brandKitRoute, { workspaceId: '1' }))
}

const KIT: BrandKitResource = {
  saved: true,
  accentColor: hex('ff5500'),
  textColor: hex('102030'),
  backgroundColor: hex('f0f4f8'),
  headingFont: 'Georgia, serif',
  bodyFont: 'Verdana, sans-serif',
  logoUrl: 'https://cdn.acme.co/logo.png',
  websiteUrl: 'https://acme.co',
  buttonTextColor: hex('fefefe'),
  buttonRadius: 12,
  footerText: 'Acme Inc',
  updatedAt: '2026-01-01T00:00:00Z',
  revision: 2,
}

const UNSAVED: BrandKitResource = {
  ...KIT,
  saved: false,
  accentColor: hex('2563eb'),
  logoUrl: '',
  websiteUrl: '',
  footerText: '',
  updatedAt: null,
  revision: 1,
}

test('brand_kit:manage saves the Brand kit and the first save announces the starter templates', async () => {
  const bodies: unknown[] = []
  worker.use(
    handleSiteBrandKitGet({ body: UNSAVED }),
    handleSiteBrandKitSave(recording(bodies, KIT)),
  )
  const { screen } = await renderPage(['brand_kit:manage'])

  await expect.element(screen.getByText(/also creates four starter templates/)).toBeInTheDocument()
  await expectAccessible()
  await expect
    .element(screen.getByRole('button', { name: 'Recreate the starter templates' }))
    .not.toBeInTheDocument()
  await screen.getByLabelText('Footer').fill('Acme Inc')
  await screen.getByLabelText('Website').fill(' https://acme.co/shop ')
  await screen.getByRole('button', { name: 'Save' }).click()

  // The kit goes as read with the edits, the website as typed: the server trims it (ADR 0206).
  await expect
    .poll(() => bodies)
    .toEqual([{ ...UNSAVED, footerText: 'Acme Inc', websiteUrl: ' https://acme.co/shop ' }])
})

test('a saved kit is recreated into starter templates only after a confirmation', async () => {
  const recreateRequests: string[] = []
  worker.use(
    handleSiteBrandKitGet({ body: KIT }),
    handleSiteBrandKitRecreateStarterTemplates(({ request }) => {
      recreateRequests.push(requestTarget(request))
      return HttpResponse.json([], { status: 201 })
    }),
  )
  const { screen } = await renderPage(['brand_kit:manage'])

  await screen.getByRole('button', { name: 'Recreate the starter templates' }).click()
  await expect.element(screen.getByText(/Templates and messages that already exist/)).toBeVisible()
  await screen.getByRole('button', { name: 'Cancel' }).click()
  expect(recreateRequests).toEqual([])

  await screen.getByRole('button', { name: 'Recreate the starter templates' }).click()
  await screen.getByRole('button', { name: 'Recreate', exact: true }).click()
  await expect
    .poll(() => recreateRequests)
    .toEqual(['POST /site/workspaces/1/brand-kit/starter-templates'])
})

test('the recreation waits while the form holds a change, and a Save makes the form clean', async () => {
  let current = KIT
  worker.use(
    handleSiteBrandKitGet(() => HttpResponse.json(current)),
    handleSiteBrandKitSave(async ({ request }) => {
      current = { ...KIT, ...((await request.json()) as object), revision: 3 }
      return HttpResponse.json(current)
    }),
  )
  const { screen } = await renderPage(['brand_kit:manage'])
  const recreate = screen.getByRole('button', { name: 'Recreate the starter templates' })
  await expect.element(recreate).toBeEnabled()

  await screen.getByLabelText('Footer').fill('Mine')
  await expect.element(recreate).toBeDisabled()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText('Brand kit saved')).toBeInTheDocument()
  await expect.element(screen.getByLabelText('Footer')).toHaveValue('Mine')
  await expect.element(recreate).toBeEnabled()
})

test('without brand_kit:manage the Brand kit shows but does not change', async () => {
  worker.use(handleSiteBrandKitGet({ body: KIT }))
  const { screen } = await renderPage([])

  await expect.element(screen.getByLabelText('Footer')).toHaveValue('Acme Inc')
  await expect.element(screen.getByLabelText('Footer')).toBeDisabled()
  await expect
    .element(screen.getByText('Only owners and admins can change the Brand kit'))
    .toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Save' })).not.toBeInTheDocument()
})

test('a refused value shows the reason the server gave', async () => {
  worker.use(
    handleSiteBrandKitGet({ body: KIT }),
    handleSiteBrandKitSave(() =>
      problem(422, { detail: 'accentColor must be a color like #1a2b3c' }),
    ),
  )
  const { screen } = await renderPage(['brand_kit:manage'])

  await expect.element(screen.getByLabelText('Footer')).toHaveValue('Acme Inc')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .element(screen.getByText('accentColor must be a color like #1a2b3c'))
    .toBeInTheDocument()
})
