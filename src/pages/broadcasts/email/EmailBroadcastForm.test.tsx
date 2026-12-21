import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import { SiteUpdateEmailBroadcastInput as zSiteUpdateEmailBroadcastInput } from '../../../generated/site-orval/forms.ts'
import type {
  MessageStyle,
  SegmentCondition,
  SiteEmailTemplateResource,
  SendingDomainResource,
  SiteUpdateEmailBroadcastInput,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteEmailBroadcastsGetUrl,
  getSiteEmailBroadcastsUpdateUrl,
} from '../../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import {
  getSiteConnectionsListMockHandler,
  getSiteConnectionsCatalogMockHandler,
} from '../../../generated/site-orval/site-connections/site-connections.msw.ts'
import { getSiteIntegrationsListMockHandler } from '../../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteSegmentsGetMockHandler } from '../../../generated/site-orval/site-segments/site-segments.msw.ts'
import { getSiteSegmentsListUrl } from '../../../generated/site-orval/site-segments/site-segments.ts'
import { getSiteSendingDomainsListMockHandler } from '../../../generated/site-orval/site-sending-domains/site-sending-domains.msw.ts'
import { getSiteSendingDomainsListUrl } from '../../../generated/site-orval/site-sending-domains/site-sending-domains.ts'
import { getSiteSetupChecklistGetMockHandler } from '../../../generated/site-orval/site-setup-checklist/site-setup-checklist.msw.ts'
import {
  getSiteTemplatesListUrl,
  getSiteTemplatesGetUrl,
} from '../../../generated/site-orval/site-templates/site-templates.ts'
import {
  getSiteTopicChoicesListMockHandler,
  getSiteTopicsGetMockHandler,
} from '../../../generated/site-orval/site-topics/site-topics.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as emailEditRoute } from '../../../routes/workspaces/$workspaceId/email-broadcasts/$broadcastId/edit.tsx'
import { EVERYONE, openRow } from '../../../test/broadcastEditor.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  DEFAULT_STYLE,
  emailIntegration,
  genericEmailConfig,
  emailTemplate,
  hex,
  page,
  paragraphBlocks,
  SMTP_SETUP_PROVIDER,
  testId,
  TIMESTAMPS,
  workspace as workspacePayload,
} from '../../../test/payloads.ts'
import { recording } from '../../../test/recording.ts'
import type { Screen } from '../../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { linkTarget, routeMount } from '../../../test/routeMount.ts'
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
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json(draft),
    ),
    http.put<{ workspaceId: string; broadcastId: string }, SiteUpdateEmailBroadcastInput>(
      getSiteEmailBroadcastsUpdateUrl(':workspaceId', ':broadcastId'),
      recording(bodies, draft),
    ),
    getSiteWorkspacesListMockHandler([workspace]),
    getSiteSegmentsGetMockHandler(EVERYONE),
    http.get<{ workspaceId: string }>(getSiteSegmentsListUrl(':workspaceId'), () =>
      HttpResponse.json(page([EVERYONE, { id: testId(9), name: 'VIPs', condition: VIPS }])),
    ),
    // The server lists the purposes the request names, every purpose when it names none.
    http.get<{ workspaceId: string }>(getSiteTemplatesListUrl(':workspaceId'), ({ request }) => {
      const purposes = new URL(request.url).searchParams.getAll('purpose')
      const listed = templates.filter(
        (tpl) => purposes.length === 0 || purposes.includes(tpl.purpose),
      )
      return HttpResponse.json(page(listed))
    }),
    // A Template is copied as it is stored when it is picked (ADR 0003).
    http.get<{ workspaceId: string; templateId: string }>(
      getSiteTemplatesGetUrl(':workspaceId', ':templateId'),
      ({ params }) => HttpResponse.json(templates.find((tpl) => tpl.id === params.templateId)),
    ),
    http.get<{ workspaceId: string }>(getSiteSendingDomainsListUrl(':workspaceId'), () =>
      HttpResponse.json(page([])),
    ),
    getSiteTopicChoicesListMockHandler(page([])),
    getSiteIntegrationsListMockHandler([EMAIL_INTEGRATION]),
    getSiteConnectionsListMockHandler([]),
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

test('search finds a topic beyond the first 100 and saves it with the broadcast', async () => {
  const bodies = serve()
  const topic = { id: testId(131), name: 'Promotions', archived: false }
  const catalogue = [
    ...Array.from({ length: 100 }, (_, index) => ({
      id: testId(index + 1),
      name: `Newsletter ${index + 1}`,
      archived: false,
    })),
    topic,
  ]
  worker.use(
    getSiteTopicChoicesListMockHandler(({ request }) => {
      const query = new URL(request.url).searchParams
      const kept = catalogue.filter((entry) =>
        entry.name.toLowerCase().includes(query.get('search')?.toLowerCase() ?? ''),
      )
      const limit = Number(query.get('pageSize') ?? 25)
      const current = Number(query.get('page') ?? 1)
      return {
        ...page(kept.slice((current - 1) * limit, current * limit), kept.length),
        page: current,
        pageSize: limit,
        totalPages: Math.ceil(kept.length / limit),
      }
    }),
    getSiteTopicsGetMockHandler(topic),
  )
  const screen = await openEditor()

  await openRow(screen, 'To')
  const input = screen.getByRole('combobox', { name: 'Topic' })
  await input.click()
  await expect
    .element(screen.getByRole('option', { name: 'Newsletter 1', exact: true }))
    .toBeVisible()
  await screen.getByRole('option', { name: 'Next topics' }).click()
  await expect
    .element(screen.getByRole('option', { name: 'Newsletter 26', exact: true }))
    .toBeVisible()
  await input.fill('PROMOTIONS')
  await screen.getByRole('option', { name: 'Promotions' }).click()
  await expect.element(input).toHaveValue('Promotions')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => bodies).toEqual([expect.objectContaining({ topicId: topic.id })])
})

test('editing the subject keeps a saved archived topic and explains its availability', async () => {
  const bodies = serve()
  const topic = { id: testId(131), name: 'Retired promotions', archived: true }
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ ...DRAFT, topicId: topic.id }),
    ),
    getSiteTopicsGetMockHandler(topic),
  )
  const screen = await openEditor()

  await openRow(screen, 'To')
  const input = screen.getByRole('combobox', { name: 'Topic' })
  await expect.element(input).toHaveValue('Retired promotions (archived)')
  await expect.element(input).toHaveAccessibleDescription(/This topic is archived/)
  await openRow(screen, 'Subject')
  await screen.getByRole('textbox', { name: 'Subject', exact: true }).fill('Revised subject')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      expect.objectContaining({
        topicId: topic.id,
        content: expect.objectContaining({ subject: 'Revised subject' }),
      }),
    ])
})

test('sets up and resumes the sender in new tabs, leaving the unsaved Broadcast draft as it is', async () => {
  const bodies = serve()
  const sender = emailIntegration(testId(30), 'Newsletter', {
    config: genericEmailConfig(testId(19), 'news@example.com', 'Newsletter'),
    warnings: [],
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
    getSiteWorkspacesListMockHandler([{ ...workspace, permissions: ['integrations:manage'] }]),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteEmailBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ ...DRAFT, integrationId: sender.id }),
    ),
    getSiteIntegrationsListMockHandler([sender]),
    getSiteConnectionsCatalogMockHandler([SMTP_SETUP_PROVIDER]),
    getSiteConnectionsListMockHandler([]),
    getSiteSendingDomainsListMockHandler(page([verified])),
    getSiteSetupChecklistGetMockHandler({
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
    }),
  )
  const screen = await openEditor()
  await openRow(screen, 'Subject')
  await screen.getByRole('textbox', { name: 'Subject', exact: true }).fill('Still drafting')
  await openRow(screen, 'From')
  const resume = screen.getByRole('link', { name: /^Continue setup/ })
  await expect
    .poll(() => linkTarget(resume.element()))
    .toMatchObject({
      path: `/workspaces/101/settings/sending-providers/smtp/accounts/${testId(19)}`,
    })
  await expect.element(resume).toHaveAttribute('target', '_blank')
  await expect.element(resume).toHaveAccessibleName('Continue setup (opens in a new tab)')
  const setUp = screen.getByRole('link', { name: /^Set up sender/ })
  await expect
    .poll(() => linkTarget(setUp.element()))
    .toMatchObject({
      path: '/workspaces/101/settings/sending-providers',
      search: { setup: 'email' },
    })
  await expect.element(setUp).toHaveAttribute('target', '_blank')
  await expect.element(setUp).toHaveAccessibleName('Set up sender (opens in a new tab)')
  await expectAccessible()
  await openRow(screen, 'Subject')
  await expect
    .element(screen.getByRole('textbox', { name: 'Subject', exact: true }))
    .toHaveValue('Still drafting')
  expect(bodies).toEqual([])
})
