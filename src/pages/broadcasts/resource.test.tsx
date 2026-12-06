import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  handleSiteBroadcastsCreate,
  handleSiteBroadcastsGet,
  handleSiteBroadcastsList,
  handleSiteBroadcastsReview,
  handleSiteBroadcastsSchedule,
  handleSiteBroadcastsSend,
  handleSiteBroadcastsUpdate,
  handleSiteIntegrationsList,
  handleSiteSegmentsGet,
  handleSiteSegmentsList,
  handleSiteSegmentsPreview,
  handleSiteSendingDomainsList,
  handleSiteTemplatesList,
  handleSiteWorkspacesList,
} from '../../generated/site/msw.gen.ts'
import type { SiteSegmentResource } from '../../generated/site/types.gen.ts'
import { Route as broadcastsEditRoute } from '../../routes/workspaces/$workspaceId/broadcasts/$broadcastId/edit.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  emailIntegration,
  page,
  TIMESTAMPS,
  testId,
  workspace as workspacePayload,
} from '../../test/payloads.ts'
import { recording, requestTarget } from '../../test/recording.ts'
import type { Screen } from '../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { BroadcastEditPage } from './resource.tsx'

const EDIT_ROUTE = routeMount(broadcastsEditRoute, {
  workspaceId: '101',
  broadcastId: testId(7),
})

// The Segment of all contacts: one with no conditions, the fixture Broadcast's audience.
const EVERYONE: SiteSegmentResource = {
  archivedAt: null,
  id: testId(8),
  name: 'All contacts',
  condition: { kind: 'group', combinator: 'and', entries: [] },
  authors: [],
  revision: 1,
  ...TIMESTAMPS,
}

// An email Broadcast; content overrides fields of its email content.
function broadcast(status: string, content: Record<string, unknown> = {}) {
  return {
    id: testId(7),
    name: 'Launch',
    channel: 'email',
    content: {
      channel: 'email',
      subject: 'Hello',
      fromName: 'Ada',
      fromEmail: 'ada@example.com',
      body: '<p></p>',
      doc: null,
      ...content,
    },
    editorVersion: null,
    status,
    revision: 1,
    segmentId: EVERYONE.id,
    integrationId: null,
  }
}

// The SMS Integration is disabled, so email is the one Channel a new Broadcast is offered; it is
// still listed, and never an email Broadcast's to send through.
const INTEGRATIONS = [
  emailIntegration(testId(1), 'Primary SMTP', { isDefault: true }),
  emailIntegration(testId(21), 'Postmark'),
  { ...emailIntegration(testId(30), 'SMS gateway'), channel: 'sms' as const, enabled: false },
]

const WORKSPACE = workspacePayload({
  postalAddress: null,
})

// The form reads the Workspace for its Send cap; this one has none, so nothing is counted.
const workspaces = handleSiteWorkspacesList({ body: [WORKSPACE] })

function empty() {
  return HttpResponse.json(page([]))
}

function sendingDomain(domain: string, verified: boolean) {
  return { id: domain, domain, dkimSelector: 'sphericon', verified }
}

function domainsPage(items: ReturnType<typeof sendingDomain>[]) {
  return HttpResponse.json({
    items,
    page: 1,
    pageSize: 100,
    totalItems: items.length,
    totalPages: 1,
  })
}

// The revision the review is read on: another than the read Broadcast's, so a test sees which one
// Send now and Schedule name.
const REVIEWED = 4

// Serves the broadcasts API: records write bodies and the list and detail requests. The Workspace
// has one verified Sending domain unless `domains` says otherwise.
function serve(status: string, domains = [sendingDomain('example.com', true)]) {
  const bodies: unknown[] = []
  const requests: { list: string[]; detail: string[] } = { list: [], detail: [] }
  worker.use(
    workspaces,
    handleSiteBroadcastsCreate(recording(bodies, { ...broadcast('draft'), id: testId(42) }, 201)),
    handleSiteBroadcastsUpdate(recording(bodies, broadcast(status))),
    handleSiteBroadcastsSend(() => HttpResponse.json(broadcast(status))),
    handleSiteBroadcastsList(({ request }) => {
      requests.list.push(requestTarget(request))
      return empty()
    }),
    handleSiteBroadcastsGet(({ request }) => {
      requests.detail.push(requestTarget(request))
      return HttpResponse.json(broadcast(status))
    }),
    handleSiteSegmentsList({ body: page([EVERYONE]) }),
    handleSiteSegmentsGet({ body: EVERYONE }),
    handleSiteTemplatesList(empty),
    handleSiteSendingDomainsList(() => domainsPage(domains)),
    handleSiteIntegrationsList({ body: INTEGRATIONS }),
    // What Schedule and Send now count and review before they deliver (ADR 0149, ADR 0132):
    // nobody and nowhere unless a test says so.
    handleSiteSegmentsPreview({ body: { count: 0, recipients: 0, unknownEngagement: 0 } }),
    // The review is read on a revision of its own, which Send now and Schedule name (ADR 0119).
    handleSiteBroadcastsReview({ body: { revision: REVIEWED, authors: [], hosts: [] } }),
  )
  return { bodies, requests }
}

// A row of the editor's checklist opens by its control, whose name starts with the row's label; the
// action row's Send test… starts like the Send row's and opens a dropdown too, so it is left out.
async function openRow(screen: Screen, label: string) {
  await screen
    .getByRole('button', { name: new RegExp(`^${label} (?!test…)`), expanded: false })
    .click()
}

// Schedule: the Send row's time, then the button it turns into, which asks first (ADR 0132).
async function scheduleAt(screen: Screen, at: string) {
  await openRow(screen, 'Send')
  await screen.getByText('At a time').click()
  await screen.getByLabelText('Schedule for').fill(at)
  await screen.getByRole('button', { name: 'Schedule…' }).click()
}

test('editing a Telegram draft loads its message content and clears what is emptied', async () => {
  const { bodies } = serve('draft')
  const read = {
    id: testId(7),
    name: 'News',
    channel: 'telegram',
    status: 'draft',
    revision: 1,
    segmentId: EVERYONE.id,
    integrationId: null,
    editorVersion: null,
    content: {
      channel: 'telegram',
      text: 'Hi',
      imageUrl: 'https://example.com/a.png',
      buttons: [{ label: 'Open', url: 'https://example.com/b' }],
      linkPreview: false,
      unsubscribeButton: 'Stop',
    },
  }
  worker.use(handleSiteBroadcastsGet(() => HttpResponse.json(read)))
  const { screen } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)

  await expect.element(screen.getByLabelText('Image URL')).toHaveValue('https://example.com/a.png')
  await expect.element(screen.getByRole('textbox', { name: 'Button 1 label' })).toHaveValue('Open')
  await expect
    .element(screen.getByRole('switch', { name: 'Show a preview of links in the text' }))
    .not.toBeChecked()
  await expect.element(screen.getByLabelText('Button label')).toHaveValue('Stop')
  await expectAccessible()

  await screen.getByLabelText('Image URL').fill('')
  await screen.getByRole('button', { name: 'Remove button 1' }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([{ ...read, content: { ...read.content, imageUrl: '', buttons: [] } }])
})

// A Broadcast of a Channel with pages of its own (ADR 0210) opens them from the shared path, as a
// link made before they were might lead there.
test('an SMS broadcast at the shared edit path opens its own editor', async () => {
  serveDraft({ text: 'Hello', linkTracking: true }, 'sms')
  const { router } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)

  await expect
    .poll(() => router.state.location.pathname)
    .toBe(`/workspaces/101/broadcasts/sms/${testId(7)}/edit`)
})

test('an email broadcast at the shared edit path opens its own editor', async () => {
  serveDraft()
  const { router } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)

  await expect
    .poll(() => router.state.location.pathname)
    .toBe(`/workspaces/101/broadcasts/email/${testId(7)}/edit`)
})

// The draft the edit page opens, of the Channel the test is about; `as` is it in another status.
function serveDraft(content?: Record<string, unknown>, channel = 'email') {
  serve('draft')
  const stored = content
    ? { ...broadcast('draft'), channel, content: { channel, ...content } }
    : broadcast('draft')
  worker.use(handleSiteBroadcastsGet(() => HttpResponse.json(stored)))
  return { as: (status: string) => ({ ...stored, status }) }
}

// Telegram has no Test send (ADR 0080): the action is not offered, and scheduling is.
test('a Telegram broadcast offers no test send and can be scheduled', async () => {
  const bodies: unknown[] = []
  const draft = serveDraft(
    { text: 'Hello', imageUrl: '', buttons: [], linkPreview: true, unsubscribeButton: '' },
    'telegram',
  )
  worker.use(
    handleSiteSegmentsPreview({ body: { count: 3, recipients: 2, unknownEngagement: 0 } }),
    handleSiteBroadcastsSchedule(recording(bodies, draft.as('scheduled'))),
  )
  const { screen } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)

  await scheduleAt(screen, '2030-05-06T07:08')
  await screen.getByRole('button', { name: 'Schedule broadcast' }).click()

  await expect.element(screen.getByText('Broadcast scheduled')).toBeInTheDocument()
  expect(bodies).toEqual([{ scheduledAt: '2030-05-06T07:08', revision: REVIEWED }])
  const sendATestToControl = screen.getByLabelText('Send a test to').elements()
  expect(sendATestToControl).toEqual([])
  const sendTestButton = screen.getByRole('button', { name: /Send test/ }).elements()
  expect(sendTestButton).toEqual([])
})
