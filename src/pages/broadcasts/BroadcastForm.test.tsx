import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  handleSiteBroadcastsGet,
  handleSiteBroadcastsUpdate,
  handleSiteIntegrationsList,
  handleSiteSegmentsList,
  handleSiteSegmentsPreview,
  handleSiteSendingDomainsList,
  handleSiteTemplatesGet,
  handleSiteTemplatesList,
  handleSiteWorkspacesList,
} from '../../generated/site/msw.gen.ts'
import type { BroadcastChannel, SegmentCondition, SendCap } from '../../generated/site/types.gen.ts'
import { Route as broadcastsEditRoute } from '../../routes/workspaces/$workspaceId/broadcasts/$broadcastId/edit.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  emailIntegration,
  page,
  testId,
  TIMESTAMPS,
  workspace as workspacePayload,
} from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { BroadcastEditPage } from './resource.tsx'

const mount = routeMount(broadcastsEditRoute, { workspaceId: '101', broadcastId: testId(7) })

// The Segment of all contacts: one with no conditions.
const EVERYONE = {
  id: testId(8),
  name: 'All contacts',
  condition: { kind: 'group', combinator: 'and', entries: [] } satisfies SegmentCondition,
}

// A draft as the create modal leaves it, its audience (the Segment of all contacts) chosen since:
// no content, as `/site` reads it.
const BLANK: Record<BroadcastChannel, object> = {
  email: { channel: 'email', subject: '', fromName: '', fromEmail: '', body: '', doc: null },
  telegram: {
    channel: 'telegram',
    text: '',
    imageUrl: '',
    buttons: [],
    linkPreview: true,
    unsubscribeButton: '',
  },
  sms: { channel: 'sms', text: '', linkTracking: true },
}

function draft(channel: BroadcastChannel) {
  return {
    id: testId(7),
    name: 'Launch',
    channel,
    status: 'draft',
    revision: 1,
    segmentId: EVERYONE.id,
    integrationId: null,
    editorVersion: null,
    content: BLANK[channel],
  }
}

const DOC = {
  type: 'doc',
  content: [{ type: 'paragraph', content: [{ type: 'text', text: 'Hello there' }] }],
}

const template = (n: number, subject: string, doc: object | null = null) => ({
  id: testId(n),
  name: `Template ${n}`,
  subject,
  body: `<p>${n}</p>`,
  doc,
  editorVersion: doc ? '1.7.14' : null,
  ...TIMESTAMPS,
})

const workspace = workspacePayload({
  postalAddress: null,
})

const VIPS: SegmentCondition = {
  kind: 'group',
  combinator: 'and',
  entries: [
    {
      kind: 'attribute',
      attribute: 'email',
      test: { kind: 'text', operator: 'contains', value: 'vip' },
    },
  ],
}

// The Workspace's one Integration: email is the Channel a new Broadcast is offered.
const EMAIL_INTEGRATION = emailIntegration(testId(1), 'Primary SMTP', { isDefault: true })

// Where the edit page's Saves are recorded: the bodies `serve` was given.
let saved: unknown[] = []

// The draft's edit page, on its Channel's editor.
async function openEditor(channel: BroadcastChannel = 'email') {
  worker.use(
    handleSiteBroadcastsGet(() => HttpResponse.json(draft(channel))),
    handleSiteBroadcastsUpdate(recording(saved, draft(channel))),
  )
  const { screen } = await renderWithRouter(<BroadcastEditPage />, mount)
  return screen
}

type Screen = Awaited<ReturnType<typeof openEditor>>

// A row of the editor's checklist opens by its control, whose name starts with the row's label.
async function openRow(screen: Screen, label: string) {
  await screen.getByRole('button', { name: new RegExp(`^${label} `), expanded: false }).click()
}

// Picks the audience in the open To row.
async function chooseAudience(screen: Screen, audience: string) {
  await screen.getByRole('combobox', { name: /^Audience/ }).click()
  await screen.getByRole('option', { name: audience }).click()
}

// Picks a Template for the message: its menu beside the merge tags.
async function pickTemplate(screen: Screen, name: string) {
  await screen.getByRole('button', { name: 'Start from template' }).click()
  await screen.getByRole('menuitem', { name }).click()
}

function serve(
  templates: ReturnType<typeof template>[],
  bodies: unknown[] = [],
  sendCap: SendCap | null = null,
) {
  saved = bodies
  worker.use(
    handleSiteWorkspacesList({ body: [{ ...workspace, sendCap }] }),
    handleSiteSegmentsList(() =>
      HttpResponse.json(page([EVERYONE, { id: testId(9), name: 'VIPs', condition: VIPS }])),
    ),
    handleSiteTemplatesList(() => HttpResponse.json(page(templates))),
    // A Template is copied as it is stored when it is picked (ADR 0003).
    handleSiteTemplatesGet(({ params }) =>
      HttpResponse.json(templates.find((tpl) => tpl.id === params.id)),
    ),
    handleSiteSendingDomainsList(() => HttpResponse.json(page([]))),
    handleSiteIntegrationsList({ body: [EMAIL_INTEGRATION] }),
  )
}

// A Save sends the content as the form holds it (ADR 0203): the server renders the body from a
// document, and a message written as HTML has none.
test('picking a template copies its subject, document and body, and saves them as they are', async () => {
  const bodies: unknown[] = []
  serve([template(1, 'Welcome aboard', DOC)], bodies)
  const screen = await openEditor()

  await pickTemplate(screen, 'Template 1')
  await openRow(screen, 'Subject')
  await expect
    .element(screen.getByRole('textbox', { name: 'Subject', exact: true }))
    .toHaveValue('Welcome aboard')
  await expectAccessible()
  await expect.element(screen.getByRole('button', { name: 'Insert a merge tag' })).toBeEnabled()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toMatchObject([
      { content: { channel: 'email', subject: 'Welcome aboard', doc: DOC, body: '<p>1</p>' } },
    ])
})

test('a template written as HTML is copied as source and saves its body with no document', async () => {
  const bodies: unknown[] = []
  serve([template(2, 'Plain')], bodies)
  const screen = await openEditor()

  await pickTemplate(screen, 'Template 2')
  await expect.element(screen.getByLabelText('Body')).toHaveValue('<p>2</p>')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toMatchObject([
      { content: { channel: 'email', subject: 'Plain', body: '<p>2</p>', doc: null } },
    ])
})

test('a template without a subject keeps the subject already typed', async () => {
  serve([template(3, '')])
  const screen = await openEditor()

  await openRow(screen, 'Subject')
  await screen.getByRole('textbox', { name: 'Subject', exact: true }).fill('My subject')
  await pickTemplate(screen, 'Template 3')

  await expect.element(screen.getByLabelText('Body')).toHaveValue('<p>3</p>')
  await expect
    .element(screen.getByRole('textbox', { name: 'Subject', exact: true }))
    .toHaveValue('My subject')
})

test('the template picker is hidden when the workspace has no templates', async () => {
  serve([])
  const screen = await openEditor()

  await openRow(screen, 'Subject')
  await expect
    .element(screen.getByRole('textbox', { name: 'Subject', exact: true }))
    .toBeInTheDocument()
  const startFromTemplateMessage = screen.getByText('Start from template').elements()
  expect(startFromTemplateMessage).toEqual([])
})

// No preview handler is installed: a count asked without a Send cap fails the test as an unmocked
// request once it settles.
test('without a Send cap nothing is warned about and the audience is not counted', async () => {
  serve([])
  const screen = await openEditor()

  await openRow(screen, 'To')
  await expect
    .element(screen.getByRole('combobox', { name: /^Audience/ }))
    .toHaveValue('All contacts')
  const sendCapMessage = screen.getByText(/Send cap/).elements()
  expect(sendCapMessage).toEqual([])
})

// Each Segment is counted by its condition, all contacts' as any other.
test('the chosen Segment is counted by its condition', async () => {
  const previews: unknown[] = []
  // The count of each condition by its number of entries: all contacts' has none.
  const counts = new Map([
    [EVERYONE.condition.entries.length, 3000],
    [VIPS.entries.length, 20_000],
  ])
  serve([], [], { perDay: 5000, sentLast24h: 0 })
  worker.use(
    handleSiteSegmentsPreview(async ({ request }) => {
      const body = await request.json()
      previews.push(body)
      return HttpResponse.json({ count: counts.get(body.condition?.entries.length ?? 0) })
    }),
  )
  const screen = await openEditor()

  await openRow(screen, 'To')
  await expect.poll(() => previews).toEqual([{ condition: EVERYONE.condition }])
  await chooseAudience(screen, 'VIPs')

  await expect.element(screen.getByText(/20,000 contacts.*about 3 days/)).toBeInTheDocument()
  expect(previews).toEqual([{ condition: EVERYONE.condition }, { condition: VIPS }])
})

test('the Send cap warning does not stop the Broadcast from being saved', async () => {
  const bodies: unknown[] = []
  serve([], bodies, { perDay: 5000, sentLast24h: 0 })
  worker.use(handleSiteSegmentsPreview({ body: { count: 12_000, unknownEngagement: 0 } }))
  const screen = await openEditor()

  await openRow(screen, 'To')
  await expect.element(screen.getByText(/about 2 days/)).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toMatchObject([{ name: 'Launch', segmentId: EVERYONE.id, content: { channel: 'email' } }])
})
