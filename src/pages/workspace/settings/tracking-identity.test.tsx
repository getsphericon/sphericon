import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import { getSiteLiveEventsListMockHandler } from '../../../generated/site-orval/live-events/live-events.msw.ts'
import type {
  Permission,
  SiteLinkIdentityResource,
  SiteWorkspaceResource,
  SiteSetLinkIdentityInput,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteIdentitySecretGetMockHandler,
  getSiteIdentitySecretRegenerateMockHandler,
} from '../../../generated/site-orval/site-identity-secret/site-identity-secret.msw.ts'
import {
  getSiteIdentitySecretGetUrl,
  getSiteIdentitySecretRegenerateUrl,
} from '../../../generated/site-orval/site-identity-secret/site-identity-secret.ts'
import {
  getSiteWorkspacesListMockHandler,
  getSiteWorkspacesGetMockHandler,
  getSiteWorkspacesGetLinkIdentityMockHandler,
} from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import {
  getSiteWorkspacesListUrl,
  getSiteWorkspacesGetUrl,
  getSiteWorkspacesGetLinkIdentityUrl,
  getSiteWorkspacesSetLinkIdentityUrl,
} from '../../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { Route as identityRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/website.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { page, workspace as workspacePayload } from '../../../test/payloads.ts'
import { idle } from '../../../test/queryClients.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { settingOf } from '../../../test/settings.ts'
import { worker } from '../../../test/worker.ts'
import { WebsiteSourcePage } from './website-source.tsx'

const IDENTITY_ROUTE = routeMount(identityRoute, { workspaceId: '101' })

beforeEach(() => {
  worker.use(getSiteLiveEventsListMockHandler(page([])))
})

const workspace: SiteWorkspaceResource = workspacePayload({
  postalAddress: null,
})

// The Link identity singleton as the Workspace holds it.
const linkIdentityOf = (w: SiteWorkspaceResource): SiteLinkIdentityResource => ({
  linkIdentityEnabled: w.linkIdentityEnabled,
  linkIdentityHosts: w.linkIdentityHosts,
  revision: w.revision,
})

function serveWorkspace(served: SiteWorkspaceResource = workspace) {
  worker.use(
    getSiteWorkspacesListMockHandler([served]),
    getSiteWorkspacesGetMockHandler(served),
    getSiteWorkspacesGetLinkIdentityMockHandler(linkIdentityOf(served)),
  )
}

// The Identity secret (ADR 0171) is for those who hold tokens:manage: generating the first needs no
// confirmation, and the secret is then shown to copy.
test('generates the identity secret for an owner and shows it', async () => {
  let stored: { secret?: string } = {}
  worker.use(
    getSiteWorkspacesListMockHandler([{ ...workspace, permissions: ['tokens:manage'] }]),
    http.get<{ workspaceId: string }>(getSiteIdentitySecretGetUrl(':workspaceId'), () =>
      HttpResponse.json(stored),
    ),
    http.post<{ workspaceId: string }>(getSiteIdentitySecretRegenerateUrl(':workspaceId'), () => {
      stored = { secret: 'idsec_generated' }
      return HttpResponse.json(stored)
    }),
  )

  const { screen } = await renderWithRouter(<WebsiteSourcePage />, IDENTITY_ROUTE)

  await expect.element(screen.getByText(/No identity secret yet/)).toBeInTheDocument()
  await userEvent.click(screen.getByRole('button', { name: 'Generate secret' }))

  await expect.element(screen.getByText('idsec_generated')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Regenerate secret' }))
    .toBeInTheDocument()
})

test('regenerating the identity secret replaces it only once it is confirmed', async () => {
  const regenerated: string[] = []
  let stored = { secret: 'idsec_old' }
  worker.use(
    getSiteWorkspacesListMockHandler([{ ...workspace, permissions: ['tokens:manage'] }]),
    getSiteIdentitySecretGetMockHandler(() => stored),
    getSiteIdentitySecretRegenerateMockHandler(({ params }) => {
      regenerated.push(params.workspaceId)
      stored = { secret: 'idsec_new' }
      return stored
    }),
  )
  const { screen } = await renderWithRouter(<WebsiteSourcePage />, IDENTITY_ROUTE)
  const regenerate = screen.getByRole('button', { name: 'Regenerate secret' })
  const dialog = screen.getByRole('dialog')

  await regenerate.click()
  await dialog.getByRole('button', { name: 'Cancel' }).click()
  await expect.element(dialog).not.toBeInTheDocument()
  await idle()
  expect(regenerated).toEqual([])

  await regenerate.click()
  await dialog.getByRole('button', { name: 'Regenerate secret' }).click()
  await expect.element(screen.getByText('idsec_new')).toBeVisible()
  expect(regenerated).toEqual(['101'])
})

test('shows no identity secret to a member without tokens:manage', async () => {
  serveWorkspace()

  const { screen } = await renderWithRouter(<WebsiteSourcePage />, IDENTITY_ROUTE)

  await expect
    .element(screen.getByRole('heading', { name: 'Link identity tokens' }))
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('heading', { name: 'Identity verification' }))
    .not.toBeInTheDocument()
})

test('an owner turns link identity tokens on for their sites', async () => {
  const owner = { ...workspace, permissions: ['workspace:update'] satisfies Permission[] }
  let stored: SiteWorkspaceResource = owner
  const bodies: unknown[] = []
  worker.use(
    http.get(getSiteWorkspacesListUrl(), () => HttpResponse.json([stored])),
    http.get<{ workspaceId: string }>(getSiteWorkspacesGetUrl(':workspaceId'), () =>
      HttpResponse.json(stored),
    ),
    http.get<{ workspaceId: string }>(getSiteWorkspacesGetLinkIdentityUrl(':workspaceId'), () =>
      HttpResponse.json(linkIdentityOf(stored)),
    ),
    http.put<{ workspaceId: string }, SiteSetLinkIdentityInput>(
      getSiteWorkspacesSetLinkIdentityUrl(':workspaceId'),
      async ({ request }) => {
        const body = await request.json()
        bodies.push(body)
        stored = {
          ...stored,
          linkIdentityEnabled: body.linkIdentityEnabled,
          linkIdentityHosts: body.linkIdentityHosts,
          revision: stored.revision + 1,
        }
        return HttpResponse.json(linkIdentityOf(stored))
      },
    ),
  )

  const { screen } = await renderWithRouter(<WebsiteSourcePage />, IDENTITY_ROUTE)
  const setting = settingOf(screen, 'Tokens on tracked links')
  const pencil = screen.getByRole('button', { name: 'Edit link identity tokens' })
  await pencil.click()
  const dialog = screen.getByRole('dialog', { name: 'Tokens on tracked links' })
  await expectAccessible()
  await dialog.getByRole('checkbox', { name: 'Add link identity tokens to tracked links' }).click()
  await dialog.getByRole('combobox', { name: 'Your sites' }).fill('shop.acme.test')
  await userEvent.keyboard('{Enter}')
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect.element(dialog).not.toBeInTheDocument()
  await expect.element(setting.getByText('On for shop.acme.test')).toBeInTheDocument()
  expect(bodies).toEqual([
    expect.objectContaining({
      revision: owner.revision,
      linkIdentityEnabled: true,
      linkIdentityHosts: ['shop.acme.test'],
    }),
  ])
})
