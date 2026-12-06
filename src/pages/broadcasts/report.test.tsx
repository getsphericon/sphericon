import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { page as browserPage } from 'vitest/browser'

import {
  handleSiteBroadcastLinksList,
  handleSiteBroadcastsGet,
  handleSiteEmailBroadcastsGet,
} from '../../generated/site/msw.gen.ts'
import { Route as broadcastsReportRoute } from '../../routes/workspaces/$workspaceId/broadcasts/$broadcastId/report.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { emailBroadcast, testId } from '../../test/payloads.ts'
import { appShell, renderApp } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'

// Every Channel's Broadcast is reported on a page of its own (ADR 0210); the shared report path, as
// a link made before they were might lead there, opens it.

const REPORT_ROUTE = routeMount(broadcastsReportRoute, {
  workspaceId: '101',
  broadcastId: testId(7),
})

test('an email broadcast at the shared report path opens its own report', async () => {
  const broadcast = emailBroadcast({ name: 'Big news', status: 'sent', segmentId: null })
  worker.use(
    ...appShell(),
    handleSiteBroadcastsGet(() => HttpResponse.json({ ...broadcast, channel: 'email' })),
    handleSiteEmailBroadcastsGet(() => HttpResponse.json(broadcast)),
    handleSiteBroadcastLinksList(() => HttpResponse.json({ items: [] })),
  )
  // The whole app, so the email report the shared path opens is rendered and checked too.
  const { router } = await renderApp(REPORT_ROUTE.initialPath)

  await expect
    .poll(() => router.state.location.pathname)
    .toBe(`/workspaces/101/broadcasts/email/${testId(7)}/report`)
  await expect.element(browserPage.getByRole('heading', { name: 'Big news' })).toBeVisible()
  await expectAccessible()
})
