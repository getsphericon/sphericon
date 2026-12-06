import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { page as browserPage } from 'vitest/browser'

import {
  handleSiteBroadcastsGet,
  handleSiteEmailBroadcastsGet,
  handleSiteIntegrationsList,
  handleSiteSegmentsList,
  handleSiteSendingDomainsList,
  handleSiteTemplatesList,
} from '../../generated/site/msw.gen.ts'
import { Route as broadcastsEditRoute } from '../../routes/workspaces/$workspaceId/broadcasts/$broadcastId/edit.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { emailIntegration, page, testId } from '../../test/payloads.ts'
import { appShell, renderApp, renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { BroadcastEditPage } from './resource.tsx'

// Every Channel's Broadcast is edited on pages of its own (ADR 0210); the shared edit path, as a
// link made before they were might lead there, opens them.

const EDIT_ROUTE = routeMount(broadcastsEditRoute, {
  workspaceId: '101',
  broadcastId: testId(7),
})

// The Broadcast the shared endpoint reads, of the Channel the test is about.
function serveShared(channel: string, content: Record<string, unknown>) {
  worker.use(
    handleSiteBroadcastsGet(() =>
      HttpResponse.json({
        id: testId(7),
        name: 'Launch',
        channel,
        content: { channel, ...content },
        status: 'draft',
        revision: 1,
        segmentId: null,
        integrationId: null,
      }),
    ),
  )
}

test('an SMS broadcast at the shared edit path opens its own editor', async () => {
  serveShared('sms', { text: 'Hello', linkTracking: true })
  const { router } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)

  await expect
    .poll(() => router.state.location.pathname)
    .toBe(`/workspaces/101/broadcasts/sms/${testId(7)}/edit`)
})

test('a Telegram broadcast at the shared edit path opens its own editor', async () => {
  serveShared('telegram', { text: 'Hello', imageUrl: '', buttons: [], linkPreview: true })
  const { router } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)

  await expect
    .poll(() => router.state.location.pathname)
    .toBe(`/workspaces/101/broadcasts/telegram/${testId(7)}/edit`)
})

test('an email broadcast at the shared edit path opens its own editor', async () => {
  const content = {
    subject: 'Hello',
    fromName: 'Ada',
    fromEmail: 'ada@example.com',
    body: '<p></p>',
    doc: null,
  }
  serveShared('email', content)
  worker.use(
    handleSiteEmailBroadcastsGet(() =>
      HttpResponse.json({
        id: testId(7),
        name: 'Launch',
        content: { channel: 'email', ...content },
        editorVersion: null,
        status: 'draft',
        revision: 1,
        segmentId: null,
        integrationId: null,
      }),
    ),
    ...appShell(),
    handleSiteIntegrationsList({
      body: [emailIntegration(testId(1), 'Primary SMTP', { isDefault: true })],
    }),
    handleSiteSegmentsList(() => HttpResponse.json(page([]))),
    handleSiteTemplatesList(() => HttpResponse.json(page([]))),
    handleSiteSendingDomainsList(() => HttpResponse.json(page([]))),
  )
  // The whole app, so the email edit page the shared path opens is rendered and checked too.
  const { router } = await renderApp(EDIT_ROUTE.initialPath)

  await expect
    .poll(() => router.state.location.pathname)
    .toBe(`/workspaces/101/broadcasts/email/${testId(7)}/edit`)
  await expect.element(browserPage.getByRole('button', { name: 'Save' })).toBeVisible()
  await expectAccessible()
})
