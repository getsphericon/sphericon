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
import { EVERYONE, openRow } from '../../../test/broadcastEditor.ts'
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
import type { Screen } from '../../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { EmailBroadcastEditPage } from './edit.tsx'

const mount = routeMount(emailEditRoute, { workspaceId: '101', broadcastId: testId(7) })

// A draft as the create modal leaves it, its audience (the Segment of all contacts) chosen since:
// no content, as email's endpoint reads it (ADR 0210).
const DRAFT = {
  id: testId(7),
  name: 'Launch',
  sendState: 'draft',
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

// The draft's edit page.
async function openEditor() {
  const { screen } = await renderWithRouter(<EmailBroadcastEditPage />, mount)
  return screen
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

// Serves the draft, with `content` in place of none, and what the editor reads beside it; the
// bodies of its Saves are recorded and returned.
function serve({
  sendCap = null,
  templates = [],
  content = DRAFT.content,
}: {
  sendCap?: SendCap | null
  templates?: SiteEmailTemplateResource[]
  content?: object
} = {}) {
  const bodies: unknown[] = []
  const draft = { ...DRAFT, content }
  worker.use(
    handleSiteEmailBroadcastsGet(() => HttpResponse.json(draft)),
    handleSiteEmailBroadcastsUpdate(recording(bodies, draft)),
    handleSiteWorkspacesList({ body: [{ ...workspace, sendCap }] }),
    handleSiteSegmentsList(() =>
      HttpResponse.json(page([EVERYONE, { id: testId(9), name: 'VIPs', condition: VIPS }])),
    ),
    // The server lists the purposes the request names, every purpose when it names none.
    handleSiteTemplatesList(({ request }) => {
      const purposes = new URL(request.url).searchParams.getAll('purpose')
      const listed = templates.filter(
        (tpl) => purposes.length === 0 || purposes.includes(tpl.purpose),
      )
      return HttpResponse.json(page(listed))
    }),
    // A Template is copied as it is stored when it is picked (ADR 0003).
    handleSiteTemplatesGet(({ params }) =>
      HttpResponse.json(templates.find((tpl) => tpl.id === params.id)),
    ),
    handleSiteSendingDomainsList(() => HttpResponse.json(page([]))),
    handleSiteIntegrationsList({ body: [EMAIL_INTEGRATION] }),
  )
  return bodies
}

// A Template picked for the message is copied as it is stored then (ADR 0003): its subject,
// preview text, style and document go into the form, and a Save sends them as they are.
test('picking a template copies its subject, preview text, style and document, and saves them', async () => {
  const bodies = serve({ templates: [WELCOME] })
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
  serve({
    templates: [{ ...WELCOME, subject: '' }],
    content: { ...DRAFT.content, subject: 'My subject', doc: paragraphBlocks('Hello there') },
  })
  const screen = await openEditor()

  await expect.element(screen.getByText('Hello there')).toBeVisible()
  await pickTemplate(screen, 'Welcome')
  await screen.getByRole('button', { name: 'Replace' }).click()

  await expect.element(screen.getByText('Welcome aboard')).toBeVisible()
  await openRow(screen, 'Subject')
  await expect
    .element(screen.getByRole('textbox', { name: 'Subject', exact: true }))
    .toHaveValue('My subject')
})

// A Broadcast copies only marketing Templates (ADR 0255): a transactional one is not offered.
test('the template picker offers the marketing templates and not the transactional ones', async () => {
  const receipt = emailTemplate({ id: testId(4), name: 'Receipt', purpose: 'transactional' })
  serve({ templates: [WELCOME, receipt] })
  const screen = await openEditor()

  await screen.getByRole('button', { name: 'Start from template' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Welcome' })).toBeVisible()
  expect(screen.getByRole('menuitem', { name: 'Receipt' }).query()).toBeNull()
})

test('the template picker is hidden when the workspace has no templates', async () => {
  serve()
  const screen = await openEditor()

  await expect.element(screen.getByRole('button', { name: 'Style' })).toBeVisible()
  expect(screen.getByText('Start from template').query()).toBeNull()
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
  expect(screen.getByText(/Send cap/).query()).toBeNull()
})

// Each Segment is counted by its condition, all contacts' as any other.
test('the chosen Segment is counted by its condition', async () => {
  const previews: unknown[] = []
  // The count of each condition by its number of entries: all contacts' has none.
  const counts = new Map([
    [EVERYONE.condition.entries.length, 3000],
    [VIPS.entries.length, 20_000],
  ])
  serve({ sendCap: { perDay: 5000, sentLast24h: 0 } })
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
  await screen.getByRole('combobox', { name: /^Audience/ }).click()
  await screen.getByRole('option', { name: 'VIPs' }).click()

  await expect.element(screen.getByText(/20,000 contacts.*about 3 days/)).toBeInTheDocument()
  expect(previews).toEqual([{ condition: EVERYONE.condition }, { condition: VIPS }])
})

test('the Send cap warning does not stop the Broadcast from being saved', async () => {
  const bodies = serve({ sendCap: { perDay: 5000, sentLast24h: 0 } })
  worker.use(handleSiteSegmentsPreview({ body: { count: 12_000, unknownEngagement: 0 } }))
  const screen = await openEditor()

  await openRow(screen, 'To')
  await expect.element(screen.getByText(/about 2 days/)).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toMatchObject([{ name: 'Launch', segmentId: EVERYONE.id, content: { channel: 'email' } }])
})
