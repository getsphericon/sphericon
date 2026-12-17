import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import {
  handleSiteConnectionsCatalog,
  handleSiteConnectionsCreate,
  handleSiteConnectionsList,
  handleSiteEmailBroadcastsGet,
  handleSiteEmailBroadcastsUpdate,
  handleSiteIntegrationsList,
  handleSiteSegmentsList,
  handleSiteSendingDomainsList,
  handleSiteSetupChecklistGet,
  handleSiteTemplatesGet,
  handleSiteTemplatesList,
  handleSiteTopicsList,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
import type {
  ConnectionResource,
  MessageStyle,
  SegmentCondition,
  SiteEmailTemplateResource,
  SendingDomainResource,
} from '../../../generated/site/types.gen.ts'
import { zSiteUpdateEmailBroadcastInput } from '../../../generated/site/zod.gen.ts'
import { Route as emailEditRoute } from '../../../routes/workspaces/$workspaceId/broadcasts/email/$broadcastId/edit.tsx'
import { answerOf } from '../../../test/answers.ts'
import { EVERYONE, openRow } from '../../../test/broadcastEditor.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  DEFAULT_STYLE,
  emailIntegration,
  emailTemplate,
  hex,
  page,
  paragraphBlocks,
  SMTP_SETUP_PROVIDER,
  testId,
  TIMESTAMPS,
  workspace as workspacePayload,
} from '../../../test/payloads.ts'
import { problem } from '../../../test/problem.ts'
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
  topicId: null,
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
  templates = [],
  content = DRAFT.content,
}: {
  templates?: SiteEmailTemplateResource[]
  content?: object
} = {}) {
  const bodies: unknown[] = []
  const draft = { ...DRAFT, content }
  worker.use(
    handleSiteEmailBroadcastsGet(() => HttpResponse.json(draft)),
    handleSiteEmailBroadcastsUpdate(recording(bodies, draft)),
    handleSiteWorkspacesList({ body: [workspace] }),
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
    handleSiteTopicsList({ body: page([]) }),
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

// The Topic chosen in the To row is the Broadcast's (ADR 0276): a Save sends it.
test('the topic chosen for the audience is saved with the broadcast', async () => {
  const bodies = serve()
  worker.use(
    handleSiteTopicsList({
      body: page([
        {
          id: testId(31),
          name: 'Promotions',
          archivedAt: null,
          automations: [],
          broadcasts: [],
          revision: 1,
          createdAt: '2026-01-01T00:00:00Z',
          updatedAt: '2026-01-01T00:00:00Z',
        },
      ]),
    }),
  )
  const screen = await openEditor()

  await openRow(screen, 'To')
  await screen.getByRole('combobox', { name: 'Topic' }).click()
  await screen.getByRole('option', { name: 'Promotions' }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => bodies).toEqual([expect.objectContaining({ topicId: testId(31) })])
})

test('recovers a connection after authorization denial and a lost reply, then cancels back to the Broadcast', async () => {
  const bodies = serve()
  const accounts: ConnectionResource[] = []
  const account: ConnectionResource = {
    id: testId(19),
    name: 'Newsletter relay',
    providerId: 'smtp',
    settingsVersion: 1,
    paused: false,
    managed: false,
    canChangeAuthorization: true,
    canSetPause: true,
    canDelete: true,
    orderSubscriptionState: 'inactive',
  }
  const authorizationAnswers = new Map([
    ['denied.example.com', () => problem(403, { detail: 'The server denied access.' })],
    [
      'relay.example.com',
      () => {
        accounts.push(account)
        return HttpResponse.error()
      },
    ],
  ])
  worker.use(
    handleSiteWorkspacesList({ body: [{ ...workspace, permissions: ['integrations:manage'] }] }),
    handleSiteIntegrationsList({ body: [] }),
    handleSiteConnectionsCatalog({ body: [SMTP_SETUP_PROVIDER] }),
    handleSiteConnectionsList(() => HttpResponse.json(accounts)),
    handleSiteConnectionsCreate(async ({ params, request }) => {
      expect(params.workspaceId).toBe('101')
      const { authorization, name } = await request.json()
      expect(name).toBe(account.name)
      return answerOf(authorizationAnswers, authorization.host ?? '')()
    }),
  )
  const screen = await openEditor()
  await openRow(screen, 'Subject')
  await screen.getByRole('textbox', { name: 'Subject', exact: true }).fill('Still drafting')

  await openRow(screen, 'From')
  await screen.getByRole('button', { name: 'Set up sender' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Connect provider' })
  await dialog.getByRole('button', { name: 'SMTP' }).click()
  await dialog.getByRole('textbox', { name: 'Name', exact: true }).fill('Newsletter relay')
  const host = dialog.getByRole('textbox', { name: 'Server host' })
  await host.fill('denied.example.com')
  await dialog.getByRole('button', { name: 'Review', exact: true }).click()
  await dialog.getByRole('button', { name: 'Add connection' }).click()
  await expect.element(screen.getByText('The server denied access.')).toBeVisible()
  expect(bodies).toEqual([])

  await host.fill('relay.example.com')
  await dialog.getByRole('button', { name: 'Review', exact: true }).click()
  await dialog.getByRole('button', { name: 'Add connection' }).click()
  await expect.element(dialog.getByText('Save unconfirmed')).toBeVisible()
  await dialog.getByRole('button', { name: 'Newsletter relay' }).click()
  await dialog.getByRole('textbox', { name: 'From address' }).fill('news@example.com')
  await dialog.getByRole('button', { name: 'Cancel' }).click()
  await expect.element(dialog).not.toBeInTheDocument()

  await openRow(screen, 'Subject')
  await expect
    .element(screen.getByRole('textbox', { name: 'Subject', exact: true }))
    .toHaveValue('Still drafting')
  expect(bodies).toEqual([])
  expect(accounts).toEqual([account])
})

test('resumes business setup for the sender on the same unsaved Broadcast draft', async () => {
  const bodies = serve()
  const sender = emailIntegration(testId(30), 'Newsletter', {
    config: {
      kind: 'connectedSmtp',
      connectionId: testId(19),
      from: 'news@example.com',
      fromName: 'Newsletter',
    },
    inboundAdapters: [],
  })
  const verified: SendingDomainResource = {
    ...TIMESTAMPS,
    id: testId(40),
    domain: 'example.com',
    dkimSelector: 'dk1',
    dkimRecord: { type: 'TXT', host: 'dk1._domainkey.example.com', value: 'v=DKIM1; p=KEY' },
    dmarcRecord: { type: 'TXT', host: '_dmarc.example.com', value: 'v=DMARC1; p=none' },
    defaultReplyTo: null,
    verified: true,
    verifiedAt: TIMESTAMPS.updatedAt,
    verificationLostAt: null,
    lastCheckedAt: null,
    dmarcCheckedAt: null,
    dmarcFoundAt: null,
    discardedAt: null,
    envelopes: [],
  }
  worker.use(
    handleSiteWorkspacesList({ body: [{ ...workspace, permissions: ['integrations:manage'] }] }),
    handleSiteEmailBroadcastsGet(() => HttpResponse.json({ ...DRAFT, integrationId: sender.id })),
    handleSiteIntegrationsList({ body: [sender] }),
    handleSiteConnectionsCatalog({ body: [SMTP_SETUP_PROVIDER] }),
    handleSiteConnectionsList({ body: [] }),
    handleSiteSendingDomainsList({ body: page([verified]) }),
    handleSiteSetupChecklistGet({
      body: {
        completedAt: null,
        dismissed: false,
        senders: [
          {
            id: sender.id,
            name: sender.name,
            channel: 'email',
            status: 'missingBusinessDetails',
            transactionalReady: false,
            routeReady: true,
            routeHold: null,
            needsPostalAddress: true,
            needsConsent: false,
          },
        ],
      },
    }),
  )
  const screen = await openEditor()
  await openRow(screen, 'Subject')
  await screen.getByRole('textbox', { name: 'Subject', exact: true }).fill('Still drafting')
  await openRow(screen, 'From')
  const resume = screen.getByRole('button', { name: 'Continue setup' })
  await resume.click()
  const dialog = screen.getByRole('dialog', { name: 'Continue setup' })
  await expect.element(dialog.getByRole('heading', { name: 'Postal address' })).toBeVisible()
  await dialog.getByRole('button', { name: 'Finish later' }).click()
  await expect.element(resume).toBeVisible()
  await openRow(screen, 'Subject')
  await expect
    .element(screen.getByRole('textbox', { name: 'Subject', exact: true }))
    .toHaveValue('Still drafting')
  expect(bodies).toEqual([])
})
