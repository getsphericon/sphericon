import { expect, test } from 'vitest'

import {
  getSiteBroadcastSeriesResourceMock,
  getSiteBroadcastSeriesReviewMock,
} from '../../../generated/site-orval/factories/index.faker.ts'
import type { RevisionInput } from '../../../generated/site-orval/models.ts'
import {
  getSiteBroadcastSeriesListMockHandler,
  getSiteBroadcastSeriesPublishMockHandler,
  getSiteBroadcastSeriesReviewMockHandler,
} from '../../../generated/site-orval/site-broadcast-series/site-broadcast-series.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as listRoute } from '../../../routes/workspaces/$workspaceId/broadcast-series.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { page, workspace } from '../../../test/payloads.ts'
import { confirmPublish } from '../../../test/publishConfirmation.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { BroadcastSeriesListPage } from './list.tsx'

// Publish from a row asks first, as on the page of the series, and arms the revision the review was of.
test('Publish from the row menu arms the reviewed draft', async () => {
  const published: RevisionInput[] = []
  const draft = getSiteBroadcastSeriesResourceMock({
    id: '7',
    activityState: 'inactive',
    archivedAt: null,
    liveVersion: null,
    draftVersion: 1,
    publicationDecision: 'publish',
    revision: 3,
  })
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ id: '101' })]),
    getSiteBroadcastSeriesListMockHandler(page([draft])),
    getSiteBroadcastSeriesReviewMockHandler(
      getSiteBroadcastSeriesReviewMock({ revision: 4, publicationDecision: 'publish' }),
    ),
    getSiteBroadcastSeriesPublishMockHandler(async ({ request }) => {
      published.push(await request.json())
      return draft
    }),
  )
  const { screen } = await renderWithRouter(
    <BroadcastSeriesListPage />,
    routeMount(listRoute, { workspaceId: '101' }),
  )

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Publish' }).click()
  await expect.element(screen.getByRole('dialog', { name: 'Publish this series?' })).toBeVisible()
  await expectAccessible()
  await confirmPublish(screen, 'Publish this series?')

  await expect.poll(() => published).toEqual([{ revision: 4 }])
})
