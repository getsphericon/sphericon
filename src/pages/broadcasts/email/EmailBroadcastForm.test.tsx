import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import {
  handleSiteEmailBroadcastsGet,
  handleSiteEmailBroadcastsUpdate,
  handleSiteIntegrationsList,
  handleSiteSegmentsList,
  handleSiteSegmentsPreview,
  handleSiteSendingDomainsList,
  handleSiteTemplatesGet,
  handleSiteTemplatesList,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
import type {
  MessageStyle,
  SegmentCondition,
  SendCap,
  SiteEmailTemplateResource,
} from '../../../generated/site/types.gen.ts'
import { zSiteUpdateEmailBroadcastInput } from '../../../generated/site/zod.gen.ts'
import { Route as emailEditRoute } from '../../../routes/workspaces/$workspaceId/broadcasts/email/$broadcastId/edit.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  DEFAULT_STYLE,
  emailIntegration,
  emailTemplate,
  hex,
  page,
  paragraphBlocks,
  testId,
  workspace as workspacePayload,
} from '../../../test/payloads.ts'
import { recording } from '../../../test/recording.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { EmailBroadcastEditPage } from './edit.tsx'

const mount = routeMount(emailEditRoute, { workspaceId: '101', broadcastId: testId(7) })

// The Segment of all contacts: one with no conditions.
const EVERYONE = {
  id: testId(8),
  name: 'All contacts',
  condition: { kind: 'group', combinator: 'and', entries: [] } satisfies SegmentCondition,
}

// A draft as the create modal leaves it, its audience (the Segment of all contacts) chosen since:
// no content, as email's endpoint reads it (ADR 0210).
const DRAFT = {
  id: testId(7),
  name: 'Launch',
  status: 'draft',
  revision: 1,
  segmentId: EVERYONE.id,
  integrationId: null,
  content: {
    channel: 'email',
    subject: '',
    previewText: '',
    style: DEFAULT_STYLE,
    fromName: '',
    fromEmail: '',
    body: '',
    doc: null,
  },
}

// A style of a Template's own, unlike the Brand kit's.
const SPRING: MessageStyle = {
  ...DEFAULT_STYLE,
  backgroundColor: hex('fdf6e3'),
  accentColor: hex('cc3300'),
  headingFont: 'Georgia, serif',
}

// A Template written in Email blocks with a style and a preview text of its own (ADR 0218).
const WELCOME = emailTemplate({
  id: testId(3),
  name: 'Welcome',
  subject: 'Welcome to CodeBasics',
  previewText: 'Your first course is one click away',
  style: SPRING,
  doc: paragraphBlocks('Welcome aboard'),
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

// The draft's edit page, with the content given in place of none.
async function openEditor(content: object = DRAFT.content) {
  const draft = { ...DRAFT, content }
  worker.use(
    handleSiteEmailBroadcastsGet(() => HttpResponse.json(draft)),
    handleSiteEmailBroadcastsUpdate(recording(saved, draft)),
  )
  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, mount)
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

// Picks a Template for the message: its menu beside the Style button.
async function pickTemplate(screen: Screen, name: string) {
  await screen.getByRole('button', { name: 'Start from template' }).click()
  await screen.getByRole('menuitem', { name }).click()
}

// The texts of the documents the saves sent, block by block.
function savedTexts(bodies: unknown[]) {
  return bodies
    .flatMap((body) => zSiteUpdateEmailBroadcastInput.parse(body).content.doc ?? [])
    .flatMap((block) => (Array.isArray(block.content) ? block.content : []))
    .map((inline: { text?: string }) => inline.text)
}

function serve(
  bodies: unknown[] = [],
  sendCap: SendCap | null = null,
  templates: SiteEmailTemplateResource[] = [],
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

// A Template picked for the message is copied as it is stored then (ADR 0003): its subject,
// preview text, style and document go into the form, and a Save sends them as they are.
test('picking a template copies its subject, preview text, style and document, and saves them', async () => {
  const bodies: unknown[] = []
  serve(bodies, null, [WELCOME])
  const screen = await openEditor()

  await pickTemplate(screen, 'Welcome')
  await expect.element(screen.getByText('Welcome aboard')).toBeVisible()
  // The preview text is written beside the subject, in its row (ADR 0218).
  await openRow(screen, 'Subject')
  await expect
    .element(screen.getByRole('textbox', { name: 'Preview text' }))
    .toHaveValue('Your first course is one click away')
  await screen.getByRole('button', { name: 'Style' }).click()
  await expect.element(screen.getByLabelText('Accent color')).toHaveValue(SPRING.accentColor)
  await userEvent.keyboard('{Escape}')
  await expectAccessible()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      expect.objectContaining({
        content: expect.objectContaining({
          channel: 'email',
          subject: 'Welcome to CodeBasics',
          previewText: 'Your first course is one click away',
          style: SPRING,
        }),
      }),
    ])
  expect(savedTexts(bodies)).toEqual(['Welcome aboard'])
})

// A message already written is replaced only once the Member confirms; a Template without a
// subject keeps the subject typed.
test('a template replaces a written message once confirmed, and keeps a typed subject it has none of', async () => {
  serve([], null, [{ ...WELCOME, subject: '' }])
  const screen = await openEditor({
    ...DRAFT.content,
    subject: 'My subject',
    doc: paragraphBlocks('Hello there'),
  })

  await expect.element(screen.getByText('Hello there')).toBeVisible()
  await pickTemplate(screen, 'Welcome')
  await screen.getByRole('button', { name: 'Replace' }).click()

  await expect.element(screen.getByText('Welcome aboard')).toBeVisible()
  await openRow(screen, 'Subject')
  await expect
    .element(screen.getByRole('textbox', { name: 'Subject', exact: true }))
    .toHaveValue('My subject')
})

test('the template picker is hidden when the workspace has no templates', async () => {
  serve()
  const screen = await openEditor()

  await expect.element(screen.getByRole('button', { name: 'Style' })).toBeVisible()
  const startFromTemplate = screen.getByText('Start from template').elements()
  expect(startFromTemplate).toEqual([])
})

// No preview handler is installed: a count asked without a Send cap fails the test as an unmocked
// request once it settles.
test('without a Send cap nothing is warned about and the audience is not counted', async () => {
  serve()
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
  serve([], { perDay: 5000, sentLast24h: 0 })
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
  serve(bodies, { perDay: 5000, sentLast24h: 0 })
  worker.use(handleSiteSegmentsPreview({ body: { count: 12_000, unknownEngagement: 0 } }))
  const screen = await openEditor()

  await openRow(screen, 'To')
  await expect.element(screen.getByText(/about 2 days/)).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toMatchObject([{ name: 'Launch', segmentId: EVERYONE.id, content: { channel: 'email' } }])
})
