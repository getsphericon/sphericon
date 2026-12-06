import { useQuery } from '@tanstack/react-query'
import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  siteBroadcastsGetOptions,
  siteBroadcastsListOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import {
  handleSiteBroadcastsCreate,
  handleSiteBroadcastsGet,
  handleSiteBroadcastsList,
  handleSiteBroadcastsOutsideWindow,
  handleSiteBroadcastsReview,
  handleSiteBroadcastsSchedule,
  handleSiteBroadcastsSend,
  handleSiteBroadcastsTestSend,
  handleSiteBroadcastsUpdate,
  handleSiteIntegrationsList,
  handleSiteSegmentsGet,
  handleSiteSegmentsList,
  handleSiteSegmentsPreview,
  handleSiteSendingDomainsList,
  handleSiteTemplatesList,
  handleSiteWorkspacesList,
} from '../../generated/site/msw.gen.ts'
import { HostUse } from '../../generated/site/types.gen.ts'
import type {
  Author,
  BroadcastReview,
  SegmentCondition,
  SiteSegmentResource,
} from '../../generated/site/types.gen.ts'
import { Route as broadcastsEditRoute } from '../../routes/workspaces/$workspaceId/broadcasts/$broadcastId/edit.tsx'
import { Route as broadcastsReportRoute } from '../../routes/workspaces/$workspaceId/broadcasts/$broadcastId/report.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  emailIntegration,
  page,
  TIMESTAMPS,
  testId,
  workspace as workspacePayload,
} from '../../test/payloads.ts'
import { problem } from '../../test/problem.ts'
import { recording, requestTarget } from '../../test/recording.ts'
import type { Screen } from '../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { formatDateTime } from '../../utils/datetime.ts'
import { BroadcastEditPage } from './resource.tsx'

const EDIT_ROUTE = routeMount(broadcastsEditRoute, {
  workspaceId: '101',
  broadcastId: testId(7),
})

const LIST_REQUEST = 'GET /site/workspaces/101/broadcasts'
const DETAIL_REQUEST = `GET /site/workspaces/101/broadcasts/${testId(7)}`

// Where a sent or scheduled broadcast takes the person: its report.
const REPORT = routeMount(broadcastsReportRoute, {
  workspaceId: '101',
  broadcastId: testId(7),
}).initialPath

function ListProbe() {
  useQuery(siteBroadcastsListOptions({ path: { workspaceId: '101' } }))
  return null
}

function DetailProbe() {
  useQuery(siteBroadcastsGetOptions({ path: { workspaceId: '101', id: testId(7) } }))
  return null
}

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

// Send now asks first (ADR 0132): the click, then the confirmation's own button.
async function confirmSendNow(screen: Screen) {
  await screen.getByRole('button', { name: 'Send now…' }).click()
  await screen
    .getByRole('dialog', { name: 'Send this broadcast now?' })
    .getByRole('button', { name: 'Send broadcast' })
    .click()
}

// A Save sends the Broadcast as the form holds it (ADR 0203, ADR 0206): an emptied text is empty,
// and the rest is written back as it was read.
test('editing a draft; a cleared sender name is sent empty and the rest as it was read', async () => {
  const { bodies, requests } = serve('draft')

  const { screen } = await renderWithRouter(
    <>
      <ListProbe />
      <DetailProbe />
      <BroadcastEditPage />
    </>,
    EDIT_ROUTE,
  )

  await openRow(screen, 'Name')
  await expect
    .element(screen.getByRole('textbox', { name: 'Name', exact: true }))
    .toHaveValue('Launch')
  await expect.element(screen.getByLabelText('From name')).toHaveValue('Ada')

  await openRow(screen, 'From')
  await screen.getByLabelText('From name').fill('')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => bodies).toEqual([broadcast('draft', { fromName: '' })])
  await expect.element(screen.getByText('Broadcast updated')).toBeInTheDocument()
  await expect.poll(() => requests.list).toEqual([LIST_REQUEST, LIST_REQUEST])
  await expect.poll(() => requests.detail).toEqual([DETAIL_REQUEST, DETAIL_REQUEST])
})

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

  await screen.getByLabelText('Image URL').fill('')
  await screen.getByRole('button', { name: 'Remove button 1' }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([{ ...read, content: { ...read.content, imageUrl: '', buttons: [] } }])
})

test('a draft can be sent now', async () => {
  serve('draft')
  const { screen, router } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)

  const send = screen.getByRole('button', { name: 'Send now…' })
  await expect.element(send).toBeEnabled()
  await send.click()
  await expect
    .element(screen.getByRole('dialog', { name: 'Send this broadcast now?' }))
    .toBeVisible()
  await expectAccessible()
  await screen
    .getByRole('dialog', { name: 'Send this broadcast now?' })
    .getByRole('button', { name: 'Send broadcast' })
    .click()

  await expect.element(screen.getByText('Broadcast is sending')).toBeInTheDocument()
  await expect.poll(() => router.state.location.pathname).toBe(REPORT)
})

test('a draft larger than the Send cap is warned about and can still be sent now', async () => {
  serve('draft')
  worker.use(
    handleSiteWorkspacesList({
      body: [{ ...WORKSPACE, sendCap: { perDay: 1000, sentLast24h: 0 } }],
    }),
    handleSiteSegmentsPreview({ body: { count: 2500, unknownEngagement: 0 } }),
  )
  const { screen, router } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)
  await openRow(screen, 'To')

  // 1000 go at once, 1000 more within the day and the last 500 on the second.
  await expect.element(screen.getByText(/2,500 contacts.*about 2 days/)).toBeInTheDocument()
  const send = screen.getByRole('button', { name: 'Send now…' })
  await expect.element(send).toBeEnabled()
  await confirmSendNow(screen)

  await expect.element(screen.getByText('Broadcast is sending')).toBeInTheDocument()
  await expect.poll(() => router.state.location.pathname).toBe(REPORT)
})

const DOC = {
  type: 'doc',
  content: [{ type: 'paragraph', content: [{ type: 'text', text: 'Hello there' }] }],
}

// The server renders the body from the document (ADR 0203): the form sends both as it holds them.
test('saving a broadcast written in the editor sends its document beside the body it was read with', async () => {
  const { bodies } = serve('draft')
  worker.use(
    workspaces,
    handleSiteBroadcastsGet(() =>
      HttpResponse.json(broadcast('draft', { body: '<p>Hello there</p>', doc: DOC })),
    ),
  )

  const { screen } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)
  await expect.element(screen.getByRole('button', { name: 'Insert a merge tag' })).toBeEnabled()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([broadcast('draft', { body: '<p>Hello there</p>', doc: DOC })])
})

// Send now saves an edited draft first; one the editor opened untouched is not saved again.
test('a broadcast written in the editor opens clean: Send now asks without a Save', async () => {
  const written = broadcast('draft', { body: '<p>Hello there</p>', doc: DOC })
  const saves: unknown[] = []
  serve('draft')
  worker.use(
    handleSiteBroadcastsGet(() => HttpResponse.json(written)),
    handleSiteBroadcastsUpdate(recording(saves, written)),
  )

  const { screen } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)
  await expect.element(screen.getByRole('button', { name: 'Insert a merge tag' })).toBeEnabled()
  await screen.getByRole('button', { name: 'Send now…' }).click()

  await expect
    .element(screen.getByRole('dialog', { name: 'Send this broadcast now?' }))
    .toBeVisible()
  expect(saves).toEqual([])
})

test('a broadcast with no document opens as editable source', async () => {
  serve('draft')
  worker.use(
    workspaces,
    handleSiteBroadcastsGet(() =>
      HttpResponse.json(broadcast('draft', { body: '<table><tr><td>Hi</td></tr></table>' })),
    ),
  )

  const { screen } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)

  await expect
    .element(screen.getByLabelText('Body'))
    .toHaveValue('<table><tr><td>Hi</td></tr></table>')
})

test('a refused save shows the reason the server gave', async () => {
  serve('draft')
  worker.use(
    workspaces,
    handleSiteBroadcastsGet(() => HttpResponse.json(broadcast('draft', { doc: DOC }))),
    handleSiteBroadcastsUpdate(() => problem(422, { detail: 'heading level 9 is not allowed' })),
  )

  const { screen } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText('heading level 9 is not allowed')).toBeInTheDocument()
})

test('the From is a local part on a verified Sending domain', async () => {
  const { bodies } = serve('draft', [
    sendingDomain('news.example.com', true),
    sendingDomain('pending.example.com', false),
  ])
  worker.use(
    handleSiteBroadcastsGet(() =>
      HttpResponse.json(broadcast('draft', { fromName: '', fromEmail: '' })),
    ),
  )

  const { screen } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)
  await openRow(screen, 'From')
  await screen.getByLabelText('From address').fill('news')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toMatchObject([{ content: { channel: 'email', fromEmail: 'news@news.example.com' } }])
})

test('a workspace with no verified Sending domain sees a hint with a link to set one up', async () => {
  serve('draft', [sendingDomain('pending.example.com', false)])
  worker.use(
    handleSiteBroadcastsGet(() =>
      HttpResponse.json(broadcast('draft', { fromName: '', fromEmail: '' })),
    ),
  )

  const { screen } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)
  await openRow(screen, 'From')

  await expect.element(screen.getByText(/Verify a sending domain/)).toBeInTheDocument()
  await expect.element(screen.getByRole('link', { name: 'Sending domains' })).toBeInTheDocument()
  await expect.element(screen.getByLabelText('From address')).toBeDisabled()
})

test('a saved From whose domain lost verification stays visible, marked, and saves as it is', async () => {
  const { bodies } = serve('draft', [sendingDomain('news.example.com', true)])

  const { screen } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)

  await openRow(screen, 'From')
  await expect.element(screen.getByLabelText('From address')).toHaveValue('ada')
  await expect
    .element(screen.getByRole('combobox', { name: 'From domain' }))
    .toHaveValue('example.com (not verified)')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => bodies).toMatchObject([{ content: { fromEmail: 'ada@example.com' } }])
})

test('the Integration a broadcast sends through is chosen among the email ones and saved', async () => {
  const { bodies } = serve('draft')

  const { screen } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)
  await openRow(screen, 'From')
  const picker = screen.getByRole('combobox', { name: 'Send through' })
  await expect.element(picker).toHaveAttribute('placeholder', 'Workspace default')
  await picker.click()
  const smsGatewayOption = screen.getByRole('option', { name: 'SMS gateway' }).elements()
  expect(smsGatewayOption).toEqual([])
  await screen.getByRole('option', { name: 'Postmark' }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => bodies).toMatchObject([{ integrationId: testId(21) }])
})

test('a saved Integration is shown, and switching back to the default clears it', async () => {
  const { bodies } = serve('draft')
  worker.use(
    workspaces,
    handleSiteBroadcastsGet(() =>
      HttpResponse.json({ ...broadcast('draft'), integrationId: testId(21) }),
    ),
  )

  const { screen } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)
  await openRow(screen, 'From')
  const picker = screen.getByRole('combobox', { name: 'Send through' })
  await expect.element(picker).toHaveValue('Postmark')
  await picker.click()
  await screen.getByRole('option', { name: 'Postmark' }).click()
  await expect.element(picker).toHaveAttribute('placeholder', 'Workspace default')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => bodies).toMatchObject([{ integrationId: null }])
})

// Only a draft is edited: one past it, or an archived one (ADR 0100), opens its report by its edit
// URL instead of a form whose Save would answer 409.
test.each([
  ['a sent broadcast', broadcast('sent')],
  ['an archived draft', { ...broadcast('draft'), archivedAt: '2026-01-02T00:00:00Z' }],
])('%s opens its report instead of the form', async (_, stored) => {
  serve('draft')
  worker.use(handleSiteBroadcastsGet(() => HttpResponse.json(stored)))

  const { screen, router } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)

  await expect.poll(() => router.state.location.pathname).toBe(REPORT)
  const canReturnToPreviousPage = router.history.canGoBack()
  expect(canReturnToPreviousPage).toBe(false)
  await expect.element(screen.getByRole('button', { name: 'Save' })).not.toBeInTheDocument()
})

const SEND_FAILED = 'Failed to send broadcast'

// The draft the edit page opens, of the Channel the test is about; `as` is it in another status.
function serveDraft(content?: Record<string, unknown>, channel = 'email') {
  serve('draft')
  const stored = content
    ? { ...broadcast('draft'), channel, content: { channel, ...content } }
    : broadcast('draft')
  worker.use(handleSiteBroadcastsGet(() => HttpResponse.json(stored)))
  return { as: (status: string) => ({ ...stored, status }) }
}

// Send now delivers the saved draft (ADR 0205): it waits while the form holds an edit, until a Save
// stores it.
test('Send now waits for an edit to be saved, then asks', async () => {
  const saves: unknown[] = []
  serveDraft()
  worker.use(
    handleSiteBroadcastsUpdate(
      recording(saves, { ...broadcast('draft'), name: 'Launch, edited', revision: 2 }),
    ),
  )
  const { screen } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)

  await openRow(screen, 'Name')
  await screen.getByRole('textbox', { name: 'Name', exact: true }).fill('Launch, edited')
  await expect.element(screen.getByRole('button', { name: 'Send now…' })).toBeDisabled()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => saves).toMatchObject([{ name: 'Launch, edited' }])
  await screen.getByRole('button', { name: 'Send now…' }).click()
  await expect
    .element(screen.getByRole('dialog', { name: 'Send this broadcast now?' }))
    .toBeVisible()
})

// A Save blocks the form (ADR 0205): Send now waits for it, then delivers what it saved.
test('Send now waits for a pending Save, then delivers what it saved', async () => {
  const gate = requestGate()
  const sent: string[] = []
  serveDraft()
  worker.use(
    handleSiteBroadcastsUpdate(async () => {
      await gate.hold()
      return HttpResponse.json({ ...broadcast('draft'), name: 'Launch, edited' })
    }),
    handleSiteBroadcastsSend(({ params }) => {
      sent.push(params.id)
      return HttpResponse.json(broadcast('sending'))
    }),
  )
  const { screen, router } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)
  await openRow(screen, 'Name')
  await screen.getByRole('textbox', { name: 'Name', exact: true }).fill('Launch, edited')
  await screen.getByRole('button', { name: 'Save' }).click()
  await gate.received
  await expect.element(screen.getByRole('button', { name: 'Send now…' })).toBeDisabled()
  gate.release()

  await expect.element(screen.getByText('Broadcast updated')).toBeInTheDocument()
  await confirmSendNow(screen)
  await expect.poll(() => sent).toEqual([testId(7)])
  await expect.poll(() => router.state.location.pathname).toBe(REPORT)
})

// The time is the Workspace's clock (ADR 0206): it is sent as it was picked, and the review's
// revision with it (ADR 0119).
test("scheduling a draft posts the chosen time as the Workspace's clock reads it and opens the report", async () => {
  const bodies: unknown[] = []
  serveDraft()
  worker.use(
    handleSiteSegmentsPreview({ body: { count: 3, recipients: 2, unknownEngagement: 0 } }),
    handleSiteBroadcastsSchedule(recording(bodies, broadcast('scheduled'))),
  )
  const { screen, router } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)

  await scheduleAt(screen, '2030-05-06T07:08')
  await screen.getByRole('button', { name: 'Schedule broadcast' }).click()

  await expect.element(screen.getByText('Broadcast scheduled')).toBeInTheDocument()
  expect(bodies).toEqual([{ scheduledAt: '2030-05-06T07:08', revision: REVIEWED }])
  await expect.poll(() => router.state.location.pathname).toBe(REPORT)
})

// Schedule first shows the Recipients the saved Broadcast would take now (ADR 0149), on a Workspace
// without a Send cap too: the preview of its Segment (all contacts here) on its Channel. Nothing
// is scheduled until it is confirmed.
test('scheduling first shows the recipients counted now, without a Send cap', async () => {
  const previews: unknown[] = []
  const bodies: unknown[] = []
  serveDraft()
  worker.use(
    handleSiteSegmentsPreview(recording(previews, { count: 1500, recipients: 1234 })),
    handleSiteBroadcastsSchedule(recording(bodies, broadcast('scheduled'))),
  )
  const { screen } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)

  await scheduleAt(screen, '2030-05-06T07:08')

  await expect.element(screen.getByText(/1,234 recipients/)).toBeVisible()
  expect(previews).toEqual([{ condition: EVERYONE.condition, channel: 'email' }])
  expect(bodies).toEqual([])
  await screen.getByRole('button', { name: 'Schedule broadcast' }).click()
  await expect.poll(() => bodies).toEqual([{ scheduledAt: '2030-05-06T07:08', revision: REVIEWED }])
})

// A Broadcast to a Segment through a chosen Integration is counted by the Segment's Condition as it
// is now, on that Integration: the figure Schedule answers too.
const VIPS: SegmentCondition = {
  kind: 'group',
  combinator: 'and',
  entries: [{ kind: 'tag', name: 'vip', operator: 'has' }],
}

const VIP_SEGMENT: SiteSegmentResource = {
  archivedAt: null,
  id: testId(9),
  name: 'VIPs',
  condition: VIPS,
  authors: [],
  revision: 3,
  ...TIMESTAMPS,
}

test("scheduling a Segment's broadcast counts the Segment's recipients on its Integration", async () => {
  const previews: unknown[] = []
  serve('draft')
  worker.use(
    handleSiteBroadcastsGet(() =>
      HttpResponse.json({
        ...broadcast('draft'),
        segmentId: VIP_SEGMENT.id,
        integrationId: testId(21),
      }),
    ),
    handleSiteSegmentsList({ body: page([VIP_SEGMENT]) }),
    handleSiteSegmentsGet({ body: VIP_SEGMENT }),
    handleSiteSegmentsPreview(recording(previews, { count: 40, recipients: 37 })),
  )
  const { screen } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)

  await scheduleAt(screen, '2030-05-06T07:08')

  await expect.element(screen.getByText(/37 recipients/)).toBeVisible()
  expect(previews).toEqual([{ condition: VIPS, channel: 'email', integrationId: testId(21) }])
})

// Before Schedule, an SMS Broadcast says how many of its recipients the Sending window would hold
// at the moment chosen and when the last of them is reached (ADR 0134): asked of the same audience
// as the count, so the share reads against it.
test('scheduling an SMS broadcast shows the share its Sending window holds and when the last is reached', async () => {
  const asked: unknown[] = []
  serveDraft({ text: 'Hello' }, 'sms')
  worker.use(
    handleSiteSegmentsPreview({ body: { count: 12, recipients: 10, unknownEngagement: 0 } }),
    handleSiteBroadcastsOutsideWindow(
      recording(asked, { held: 4, reachedAt: '2030-05-07T12:00:00Z' }),
    ),
  )
  const { screen } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)

  await scheduleAt(screen, '2030-05-06T21:00')

  await expect.element(screen.getByText(/10 recipients/)).toBeVisible()
  await expect
    .element(screen.getByText(/4 of them \(40%\) would wait for their sending window/))
    .toBeVisible()
  await expect
    .element(
      screen.getByText(new RegExp(`reached on ${formatDateTime('2030-05-07T12:00:00Z', 'en')}`)),
    )
    .toBeVisible()
  expect(asked).toEqual([
    {
      condition: EVERYONE.condition,
      channel: 'sms',
      scheduledAt: '2030-05-06T21:00',
    },
  ])
})

// An email Broadcast meets no Sending window: nothing is asked or said of one.
test('scheduling an email broadcast says nothing of a Sending window', async () => {
  const asked: unknown[] = []
  serveDraft()
  worker.use(
    handleSiteSegmentsPreview({ body: { count: 12, recipients: 10, unknownEngagement: 0 } }),
    handleSiteBroadcastsOutsideWindow(recording(asked, { held: 0 })),
  )
  const { screen } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)

  await scheduleAt(screen, '2030-05-06T21:00')

  await expect.element(screen.getByText(/10 recipients/)).toBeVisible()
  await expect.element(screen.getByText(/sending window/i)).not.toBeInTheDocument()
  expect(asked).toEqual([])
})

test('a refused Send now shows the error toast and stays on the page', async () => {
  serveDraft()
  worker.use(
    handleSiteBroadcastsSend(() => problem(409, { title: 'Conflict', detail: 'Already sending' })),
  )
  const { screen, router } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)

  await confirmSendNow(screen)

  await expect.element(screen.getByText(SEND_FAILED)).toBeInTheDocument()
  await expect.element(screen.getByText('Already sending')).toBeInTheDocument()
  expect(router.state.location.pathname).toBe(EDIT_ROUTE.initialPath)
  expect(router.state.location.search).toEqual({})
})

// Send now names the revision its review was read on (ADR 0119). A draft changed since (its segment
// set through the API, say) is refused: nothing is sent, the page stays, and the refusal is said.
test('Send now names the revision its review was read on, and a draft changed since is refused and said so', async () => {
  const bodies: unknown[] = []
  serveDraft()
  worker.use(
    handleSiteBroadcastsSend(async ({ request }) => {
      bodies.push(await request.json())
      return problem(409, { title: 'Changed', code: 'revision_changed' })
    }),
  )
  const { screen, router } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)

  await confirmSendNow(screen)

  await expect.poll(() => bodies).toEqual([{ revision: REVIEWED }])
  await expect.element(screen.getByText(SEND_FAILED)).toBeInTheDocument()
  expect(router.state.location.pathname).toBe(EDIT_ROUTE.initialPath)
  expect(router.state.location.search).toEqual({})
})

// The test send opens from the action row; its form is in a dropdown.
async function openTestSend(screen: Screen) {
  await screen.getByRole('button', { name: 'Send test…' }).click()
}

// A test usually goes to its author: the address starts as the signed-in User's (src/test/worker.ts).
test('a test send goes to the signed-in User unless another address is typed', async () => {
  const bodies: unknown[] = []
  serveDraft()
  worker.use(handleSiteBroadcastsTestSend(recording(bodies, { captured: false })))
  const { screen } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)

  await openTestSend(screen)
  await expect.element(screen.getByLabelText('Send a test to')).toHaveValue('user@example.test')
  await screen.getByRole('button', { name: 'Send test', exact: true }).click()

  await expect.poll(() => bodies).toEqual([{ email: 'user@example.test' }])
})

// A test sends the saved Broadcast, so it waits while the editor holds changes, as Send now does.
test('the test send waits while the editor holds unsaved changes', async () => {
  serveDraft()
  const { screen } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)

  await expect.element(screen.getByRole('button', { name: 'Send test…' })).toBeEnabled()
  await openRow(screen, 'Name')
  await screen.getByRole('textbox', { name: 'Name', exact: true }).fill('Launch, edited')

  await expect.element(screen.getByRole('button', { name: 'Send test…' })).toBeDisabled()
})

test('a test send posts the typed address and confirms without navigating', async () => {
  const bodies: unknown[] = []
  serveDraft()
  worker.use(
    handleSiteBroadcastsTestSend(
      recording(bodies, { from: 'noreply@sphericon.test', captured: false }),
    ),
  )
  const { screen, router } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)

  await openTestSend(screen)
  await screen.getByLabelText('Send a test to').fill('qa@example.com')
  await screen.getByRole('button', { name: 'Send test', exact: true }).click()

  await expect.element(screen.getByText('Test email sent')).toBeInTheDocument()
  await expect.element(screen.getByText(/Sent from noreply@sphericon\.test/)).toBeInTheDocument()
  expect(bodies).toEqual([{ email: 'qa@example.com' }])
  expect(router.state.location.pathname).toBe(EDIT_ROUTE.initialPath)
  expect(router.state.location.search).toEqual({})
})

test('a test send captured by a Test inbox says it was not sent to the address named', async () => {
  serveDraft()
  worker.use(
    handleSiteBroadcastsTestSend(() =>
      HttpResponse.json({ from: 'hello@acme.test', captured: true }),
    ),
  )
  const { screen } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)

  await openTestSend(screen)
  await screen.getByLabelText('Send a test to').fill('qa@example.com')
  await screen.getByRole('button', { name: 'Send test', exact: true }).click()

  await expect
    .element(screen.getByText('Captured in your Test inbox, not sent to the address you named'))
    .toBeInTheDocument()
  await expect.element(screen.getByText(/Sent from/)).not.toBeInTheDocument()
})

test('a rejected test send shows the error toast', async () => {
  serveDraft()
  worker.use(
    handleSiteBroadcastsTestSend(() => problem(422, { title: 'Bad', detail: 'No integration' })),
  )
  const { screen } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)

  await openTestSend(screen)
  await screen.getByLabelText('Send a test to').fill('qa@example.com')
  await screen.getByRole('button', { name: 'Send test', exact: true }).click()

  await expect.element(screen.getByText(SEND_FAILED)).toBeInTheDocument()
})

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

// An SMS Broadcast is tested on a phone number the author types (ADR 0080), then scheduled.
test('an SMS broadcast is test-sent to the typed number, then scheduled', async () => {
  const bodies: unknown[] = []
  const schedules: unknown[] = []
  const draft = serveDraft({ text: 'Hello', linkTracking: true }, 'sms')
  worker.use(
    handleSiteBroadcastsTestSend(recording(bodies, { captured: false })),
    handleSiteSegmentsPreview({ body: { count: 3, recipients: 2, unknownEngagement: 0 } }),
    handleSiteBroadcastsOutsideWindow({ body: { held: 0 } }),
    handleSiteBroadcastsSchedule(recording(schedules, draft.as('scheduled'))),
  )
  const { screen } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)

  await openTestSend(screen)
  await screen.getByLabelText('Send a test text to').fill('+1 415 555 0100')
  await screen.getByRole('button', { name: 'Send test', exact: true }).click()

  await expect.element(screen.getByText('Test text sent')).toBeInTheDocument()
  expect(bodies).toEqual([{ phone: '+1 415 555 0100' }])
  const sendATestToControl = screen.getByLabelText('Send a test to').elements()
  expect(sendATestToControl).toEqual([])
  await expect.element(screen.getByText(/Sent from/)).not.toBeInTheDocument()

  await scheduleAt(screen, '2030-05-06T07:08')
  await screen.getByRole('button', { name: 'Schedule broadcast' }).click()

  await expect.element(screen.getByText('Broadcast scheduled')).toBeInTheDocument()
  expect(schedules).toEqual([{ scheduledAt: '2030-05-06T07:08', revision: REVIEWED }])
})

// The lint's warnings of a save (ADR 0040), as the server words them: never a refusal.
const missingAlt = {
  code: 'missing_alt' as const,
  message: 'Image has no alt text',
  element: '<img src="https://cdn.example.com/hero.png">',
}

test('a save shows the warnings it answers, each with its message and element', async () => {
  serve('draft')
  const warned = () => ({ ...broadcast('draft'), revision: 2, warnings: [missingAlt] })
  let stored = broadcast('draft')
  worker.use(
    handleSiteBroadcastsUpdate(() => {
      stored = warned()
      return HttpResponse.json(warned())
    }),
    handleSiteBroadcastsGet(() => HttpResponse.json(stored)),
  )
  const { screen } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)
  await expect.element(screen.getByLabelText('Subject')).toHaveValue('Hello')
  await expect.element(screen.getByText('Image has no alt text')).not.toBeInTheDocument()

  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText('Broadcast updated')).toBeInTheDocument()
  await expect.element(screen.getByText('Image has no alt text')).toBeVisible()
  await expect.element(screen.getByText(missingAlt.element)).toBeVisible()
})

test('scheduling shows the warnings of the saved message and still schedules', async () => {
  const bodies: unknown[] = []
  serve('draft')
  worker.use(
    handleSiteBroadcastsGet(() =>
      HttpResponse.json({ ...broadcast('draft'), warnings: [missingAlt] }),
    ),
    handleSiteSegmentsPreview({ body: { count: 3, recipients: 2, unknownEngagement: 0 } }),
    handleSiteBroadcastsSchedule(recording(bodies, broadcast('scheduled'))),
  )
  const { screen, router } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)

  await scheduleAt(screen, '2030-05-06T07:08')

  const dialog = screen.getByRole('dialog', { name: 'Schedule this broadcast?' })
  await expect.element(dialog.getByText('Image has no alt text')).toBeVisible()
  await expectAccessible()
  await expect.element(dialog.getByText(missingAlt.element)).toBeVisible()
  await dialog.getByRole('button', { name: 'Schedule broadcast' }).click()

  await expect.element(screen.getByText('Broadcast scheduled')).toBeInTheDocument()
  expect(bodies).toEqual([{ scheduledAt: '2030-05-06T07:08', revision: REVIEWED }])
  await expect.poll(() => router.state.location.pathname).toBe(REPORT)
})

// The review of what is about to be armed (ADR 0132): every author since the last Schedule or Send,
// who last changed the Segment, and every host the message reaches. Names come as the API sends
// them; the client's name and host are what the client declared.
const WRITES = { firstWriteAt: '2030-01-01T10:00:00Z', lastWriteAt: '2030-01-02T10:00:00Z' }

const inApp = (name: string): Author => ({ kind: 'user', user: { name }, ...WRITES })

const personalToken: Author = {
  kind: 'api_token',
  user: { id: testId(3), name: 'Mel Rowe' },
  token: { id: testId(4), name: 'Nightly sync' },
  ...WRITES,
}

const workspaceToken: Author = {
  kind: 'api_token',
  token: { id: testId(8), name: 'Shop integration' },
  ...WRITES,
}

const agent = (host: string | null): Author => ({
  kind: 'connection',
  user: { id: testId(5), name: 'Lena Park' },
  token: { id: testId(6), name: 'Example Agent' },
  client: { name: 'Example Agent', host },
  ...WRITES,
})

const PER_RECIPIENT_URL = 'https://{{ contact.shop }}/cart?a=1&b=2'

const REVIEW: BroadcastReview = {
  revision: REVIEWED,
  authors: [agent('agent.example'), inApp('Ada Lovelace'), personalToken, workspaceToken],
  segmentAuthor: inApp('Grace Hopper'),
  hosts: [
    { host: 'acme.com', new: false, uses: [HostUse.LINK] },
    { host: 'shopfront.io', new: true, uses: [HostUse.LINK, HostUse.IMAGE] },
    { new: false, uses: [HostUse.LINK], url: PER_RECIPIENT_URL },
  ],
}

test('scheduling shows the review beside the count, a new host marked, and still schedules', async () => {
  const bodies: unknown[] = []
  serve('draft')
  worker.use(
    handleSiteBroadcastsGet(() =>
      HttpResponse.json({ ...broadcast('draft'), segmentId: VIP_SEGMENT.id }),
    ),
    handleSiteSegmentsList({ body: page([VIP_SEGMENT]) }),
    handleSiteSegmentsGet({ body: VIP_SEGMENT }),
    handleSiteSegmentsPreview({ body: { count: 40, recipients: 37, unknownEngagement: 0 } }),
    handleSiteBroadcastsReview({ body: REVIEW }),
    handleSiteBroadcastsSchedule(recording(bodies, broadcast('scheduled'))),
  )
  const { screen } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)

  await scheduleAt(screen, '2030-05-06T07:08')

  const dialog = screen.getByRole('dialog', { name: 'Schedule this broadcast?' })
  await expect.element(dialog.getByText(/37 recipients/)).toBeVisible()
  const authors = dialog.getByRole('list', { name: 'Authors' })
  await expect.element(authors.getByText('Connection acting for Lena Park')).toBeVisible()
  await expect.element(authors.getByText('Example Agent', { exact: true })).toBeVisible()
  await expect.element(authors.getByText('agent.example', { exact: true })).toBeVisible()
  await expect.element(authors.getByText('Ada Lovelace in the app')).toBeVisible()
  await expect.element(authors.getByText('API token Nightly sync of Mel Rowe')).toBeVisible()
  await expect.element(authors.getByText('API token Shop integration')).toBeVisible()
  await expect
    .element(
      dialog.getByRole('list', { name: 'Segment last changed by' }).getByText(/Grace Hopper/),
    )
    .toBeVisible()
  const hosts = dialog.getByRole('list', { name: 'Hosts' }).getByRole('listitem')
  const acme = hosts.filter({ hasText: 'acme.com' })
  const shopfront = hosts.filter({ hasText: 'shopfront.io' })
  await expect.element(acme.getByText('acme.com', { exact: true })).toBeVisible()
  await expect.element(acme.getByText('New', { exact: true })).not.toBeInTheDocument()
  await expect.element(shopfront.getByText('shopfront.io', { exact: true })).toBeVisible()
  await expect.element(shopfront.getByText('New', { exact: true })).toBeVisible()
  expect(bodies).toEqual([])

  await dialog.getByRole('button', { name: 'Schedule broadcast' }).click()
  await expect.poll(() => bodies).toEqual([{ scheduledAt: '2030-05-06T07:08', revision: REVIEWED }])
})

// A Connection whose client declared no host says so, and a link whose host a merge tag decides
// shows the URL exactly as it was written.
test('the review shows a client with no host and a per-recipient link as written', async () => {
  serveDraft()
  worker.use(
    handleSiteSegmentsPreview({ body: { count: 3, recipients: 2, unknownEngagement: 0 } }),
    handleSiteBroadcastsReview({
      body: { revision: REVIEWED, authors: [agent(null)], hosts: REVIEW.hosts },
    }),
  )
  const { screen } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)

  await scheduleAt(screen, '2030-05-06T07:08')

  const dialog = screen.getByRole('dialog', { name: 'Schedule this broadcast?' })
  await expect
    .element(dialog.getByRole('list', { name: 'Authors' }).getByText('no host'))
    .toBeVisible()
  const perRecipient = dialog
    .getByRole('list', { name: 'Hosts' })
    .getByRole('listitem')
    .filter({ hasText: 'Decided per recipient' })
  await expect.element(perRecipient.getByText('Decided per recipient')).toBeVisible()
  await expect.element(perRecipient.getByText(PER_RECIPIENT_URL, { exact: true })).toBeVisible()
  await expect.element(dialog.getByText('Segment last changed by')).not.toBeInTheDocument()
})

// Send now is not the unreviewed path: it asks first, with the same review, and sends only once
// confirmed. Cancel sends nothing.
test('Send now asks for confirmation with the review and sends only once confirmed', async () => {
  const sent: unknown[] = []
  serveDraft()
  worker.use(
    handleSiteSegmentsPreview({ body: { count: 3, recipients: 2, unknownEngagement: 0 } }),
    handleSiteBroadcastsReview({ body: REVIEW }),
    handleSiteBroadcastsSend(recording(sent, broadcast('sending'))),
  )
  const { screen, router } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)

  await screen.getByRole('button', { name: 'Send now…' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Send this broadcast now?' })
  await expect.element(dialog.getByText(/2 recipients/)).toBeVisible()
  await expect
    .element(dialog.getByRole('list', { name: 'Authors' }).getByText('Ada Lovelace in the app'))
    .toBeVisible()
  await expect
    .element(dialog.getByRole('list', { name: 'Hosts' }).getByText('shopfront.io', { exact: true }))
    .toBeVisible()
  await dialog.getByRole('button', { name: 'Cancel' }).click()
  await expect.element(dialog).not.toBeInTheDocument()
  expect(sent).toEqual([])

  await screen.getByRole('button', { name: 'Send now…' }).click()
  await screen
    .getByRole('dialog', { name: 'Send this broadcast now?' })
    .getByRole('button', { name: 'Send broadcast' })
    .click()

  await expect.poll(() => sent).toEqual([{ revision: REVIEWED }])
  await expect.poll(() => router.state.location.pathname).toBe(REPORT)
})

// Each confirmation reads the review afresh (spec story 29): reopened at once, Send now and Schedule
// do not show the review an earlier opening read, which an edit by someone else may have outdated.
test('every Send now and Schedule confirmation reads the review again', async () => {
  const reviewed: string[] = []
  serveDraft()
  worker.use(
    handleSiteBroadcastsReview(({ params }) => {
      reviewed.push(params.id)
      return HttpResponse.json(REVIEW)
    }),
  )
  const { screen } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)

  await screen.getByRole('button', { name: 'Send now…' }).click()
  const send = screen.getByRole('dialog', { name: 'Send this broadcast now?' })
  await expect.element(send.getByRole('list', { name: 'Authors' })).toBeVisible()
  await send.getByRole('button', { name: 'Cancel' }).click()
  await screen.getByRole('button', { name: 'Send now…' }).click()
  await expect.element(send.getByRole('list', { name: 'Authors' })).toBeVisible()
  await send.getByRole('button', { name: 'Cancel' }).click()
  await scheduleAt(screen, '2030-05-07T12:00')
  const schedule = screen.getByRole('dialog', { name: 'Schedule this broadcast?' })
  await expect.element(schedule.getByRole('list', { name: 'Authors' })).toBeVisible()

  expect(reviewed).toEqual([testId(7), testId(7), testId(7)])
})

// On SMS, Send now's confirmation reads the Sending window at the moment it opened, beside the
// review.
test('Send now on an SMS broadcast shows the share its Sending window holds now', async () => {
  const asked: unknown[] = []
  serveDraft({ text: 'Hello' }, 'sms')
  worker.use(
    handleSiteSegmentsPreview({ body: { count: 12, recipients: 10, unknownEngagement: 0 } }),
    handleSiteBroadcastsOutsideWindow(
      recording(asked, { held: 4, reachedAt: '2030-05-07T12:00:00Z' }),
    ),
  )
  const { screen } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)

  await screen.getByRole('button', { name: 'Send now…' }).click()

  const dialog = screen.getByRole('dialog', { name: 'Send this broadcast now?' })
  await expect
    .element(dialog.getByText(/4 of them \(40%\) would wait for their sending window/))
    .toBeVisible()
  expect(asked).toEqual([{ condition: EVERYONE.condition, channel: 'sms' }])
})

// A field in a closed row is out of sight (ADR 0205): a refusal the server names it by lands on it,
// and the row says it in place of what it holds, with no toast and no confirmation.
test("a draft with no audience is refused at Send now, in the closed To row's place", async () => {
  serveDraft()
  worker.use(
    handleSiteBroadcastsReview(() =>
      problem(422, { errors: { segmentId: ['Choose who it goes to'] } }),
    ),
  )
  const { screen } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)

  await screen.getByRole('button', { name: 'Send now…' }).click()

  await expect
    .element(screen.getByRole('button', { name: /^To Choose who it goes to/, expanded: false }))
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('dialog', { name: 'Send this broadcast now?' }))
    .not.toBeInTheDocument()
  await expect.element(screen.getByText(SEND_FAILED)).not.toBeInTheDocument()
})

// The time is picked on the Workspace's clock (ADR 0206), which the field names, and the Send row
// shows it as it was picked, whatever zone the browser is in.
test("a time is picked on the Workspace's clock and shown as it was picked", async () => {
  serveDraft()
  worker.use(handleSiteWorkspacesList({ body: [{ ...WORKSPACE, timezone: 'America/New_York' }] }))
  const { screen } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)

  await openRow(screen, 'Send')
  await screen.getByText('At a time').click()
  await expect.element(screen.getByText("On the workspace's clock: America/New_York")).toBeVisible()
  await screen.getByLabelText('Schedule for').fill('2030-05-06T07:08')

  await expect
    .element(
      screen.getByRole('button', {
        name: `Send ${formatDateTime('2030-05-06T07:08:00Z', 'en', 'UTC')}`,
      }),
    )
    .toBeInTheDocument()
})

// Schedule asks for its time first: without one, nothing is reviewed or scheduled.
test('Schedule without a time asks for one and schedules nothing', async () => {
  const reviewed: string[] = []
  serveDraft()
  worker.use(
    handleSiteBroadcastsReview(({ params }) => {
      reviewed.push(params.id)
      return HttpResponse.json(REVIEW)
    }),
  )
  const { screen } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)

  await openRow(screen, 'Send')
  await screen.getByText('At a time').click()
  await screen.getByRole('button', { name: 'Schedule…' }).click()

  await expect
    .element(screen.getByLabelText('Schedule for'))
    .toHaveAttribute('aria-invalid', 'true')
  expect(reviewed).toEqual([])
})

test("the header links to the broadcast's report", async () => {
  serveDraft()
  const { screen } = await renderWithRouter(<BroadcastEditPage />, EDIT_ROUTE)

  await expect.element(screen.getByRole('link', { name: 'Report' })).toHaveAttribute('href', REPORT)
})
