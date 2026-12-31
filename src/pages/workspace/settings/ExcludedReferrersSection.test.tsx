import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import type {
  Permission,
  SiteExcludedReferrersResource,
  SiteSetExcludedReferrersInput,
} from '../../../generated/site-orval/models.ts'
import { getSiteWorkspacesGetExcludedReferrersMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import {
  getSiteWorkspacesGetExcludedReferrersUrl,
  getSiteWorkspacesSetExcludedReferrersUrl,
} from '../../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { Route as websiteRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/website.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { workspace } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { settingOf } from '../../../test/settings.ts'
import { worker } from '../../../test/worker.ts'
import { ExcludedReferrersSection } from './ExcludedReferrersSection.tsx'

const MOUNT = routeMount(websiteRoute, { workspaceId: '101' })

test('an owner adds a payment page that is never a source', async () => {
  let stored: SiteExcludedReferrersResource = { excludedReferrers: [], revision: 1 }
  const bodies: unknown[] = []
  worker.use(
    http.get<{ workspaceId: string }>(
      getSiteWorkspacesGetExcludedReferrersUrl(':workspaceId'),
      () => HttpResponse.json(stored),
    ),
    http.put<{ workspaceId: string }, SiteSetExcludedReferrersInput>(
      getSiteWorkspacesSetExcludedReferrersUrl(':workspaceId'),
      async ({ request }) => {
        const body = await request.json()
        bodies.push(body)
        stored = { excludedReferrers: body.excludedReferrers, revision: 2 }
        return HttpResponse.json(stored)
      },
    ),
  )
  const owner = workspace({ permissions: ['workspace:update'] satisfies Permission[] })

  const { screen } = await renderWithRouter(<ExcludedReferrersSection workspace={owner} />, MOUNT)
  const setting = settingOf(screen, 'Added hosts')
  await expect.element(setting.getByText('None added')).toBeVisible()
  await screen.getByRole('button', { name: 'Edit excluded referrers' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Added hosts' })
  await expectAccessible()
  await dialog.getByRole('combobox', { name: 'Hosts' }).fill('pay.acme.test')
  await userEvent.keyboard('{Enter}')
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect.element(dialog).not.toBeInTheDocument()
  await expect.element(setting.getByText('pay.acme.test')).toBeVisible()
  expect(bodies).toEqual([expect.objectContaining({ excludedReferrers: ['pay.acme.test'] })])
})

test('a member sees the excluded referrers and cannot change them', async () => {
  worker.use(
    getSiteWorkspacesGetExcludedReferrersMockHandler({
      excludedReferrers: ['pay.acme.test'],
      revision: 1,
    }),
  )

  const { screen } = await renderWithRouter(
    <ExcludedReferrersSection workspace={workspace({ permissions: [] })} />,
    MOUNT,
  )

  await expect.element(screen.getByText('pay.acme.test')).toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Edit excluded referrers' }))
    .not.toBeInTheDocument()
})
