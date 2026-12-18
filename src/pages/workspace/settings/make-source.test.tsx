import { expect, test } from 'vitest'

import {
  handleSiteEventsActions,
  handleSiteEventsList,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
import { Route as activityRoute } from '../../../routes/workspaces/$workspaceId/activity.tsx'
import { Route as makeRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/make.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { eventActions, page, testId, workspace } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { ActivityPage } from '../../activity/page.tsx'
import { MakeSourcePage } from './make-source.tsx'

test('a Member without permissions reads how to send events from Make', async () => {
  worker.use(handleSiteWorkspacesList({ body: [workspace({ role: 'member' })] }))
  const { screen } = await renderWithRouter(
    <MakeSourcePage />,
    routeMount(makeRoute, { workspaceId: '101' }),
  )

  await expect.element(screen.getByRole('heading', { name: 'Make', exact: true })).toBeVisible()
  await expect.element(screen.getByRole('heading', { name: 'Authentication' })).toBeVisible()
  await expect.element(screen.getByText('events:write', { exact: true })).toBeVisible()
  await expect
    .element(screen.getByRole('textbox', { name: 'URL' }))
    .toHaveValue(`${window.location.origin}/api/events`)
  await expect
    .element(screen.getByRole('textbox', { name: 'API key header' }))
    .toHaveValue('Authorization')
  await expect.element(screen.getByText(/"action": "spreadsheet.row_added"/)).toBeVisible()
  await expect
    .element(screen.getByRole('link', { name: 'API access' }))
    .toHaveAttribute('href', '/workspaces/101/settings/api-keys')
  await expect
    .element(screen.getByRole('link', { name: 'Open Activity' }))
    .toHaveAttribute('href', expect.stringContaining('/activity?action=spreadsheet.row_added'))
  await expectAccessible()
})

test('unrelated API events do not make the Make guide claim a connection or last delivery', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [workspace({ permissions: ['tokens:manage'] })] }),
    handleSiteEventsActions({ body: eventActions() }),
    handleSiteEventsList({
      body: page([
        {
          id: testId(2),
          subjectId: 'customer-42',
          action: 'spreadsheet.row_added',
          properties: {},
          occurredAt: '2026-01-02T00:00:00Z',
          createdAt: '2026-01-02T00:00:00Z',
          contactId: null,
          email: null,
          emailSubject: null,
          tag: null,
          customField: null,
          automation: null,
          topic: null,
          broadcast: null,
        },
      ]),
    }),
  )
  const { screen, router } = await renderWithRouter(<ActivityPage />, {
    ...routeMount(activityRoute, { workspaceId: '101' }),
    destinations: [{ route: makeRoute, ui: <MakeSourcePage /> }],
  })

  await expect.element(screen.getByText('spreadsheet.row_added')).toBeVisible()
  await router.navigate({ to: makeRoute.to, params: { workspaceId: '101' } })
  await expect.element(screen.getByRole('heading', { name: 'Authentication' })).toBeVisible()
  await expect
    .element(screen.getByText(/cannot attribute API activity to a specific workflow/))
    .toBeVisible()
  const activity = screen.getByRole('link', { name: 'Open Activity' })
  await expect.element(activity).toHaveAttribute('target', '_blank')
  await expect
    .element(activity)
    .toHaveAttribute('href', expect.stringContaining('/activity?action=spreadsheet.row_added'))
  await expectAccessible()
})
