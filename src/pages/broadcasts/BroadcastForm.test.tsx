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

const TELEGRAM_INTEGRATION = {
  ...EMAIL_INTEGRATION,
  id: testId(2),
  name: 'News bot',
  channel: 'telegram' as const,
  provider: 'telegram' as const,
  isDefault: false,
  config: { kind: 'telegram' as const, token: '', botId: 7, username: 'news_bot' },
}

// The Telegram editor shows the text editor with its counter, and the Broadcast is saved with a
// Telegram content.
test('a Telegram broadcast is written as a text and saved under its Channel', async () => {
  const bodies: unknown[] = []
  serve([], bodies)
  worker.use(handleSiteIntegrationsList({ body: [EMAIL_INTEGRATION, TELEGRAM_INTEGRATION] }))
  const screen = await openEditor('telegram')

  await openRow(screen, 'From')
  await screen.getByRole('combobox', { name: 'Send through' }).click()
  await screen.getByRole('option', { name: 'News bot' }).click()
  await screen.getByLabelText('Message').fill('Hello <b>{{ first_name }}</b>')
  await expect.element(screen.getByText('29 / 4,096')).toBeInTheDocument()
  await expectAccessible()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toMatchObject([
      {
        segmentId: EVERYONE.id,
        integrationId: testId(2),
        content: {
          channel: 'telegram',
          text: 'Hello <b>{{ first_name }}</b>',
          buttons: [],
          linkPreview: true,
        },
      },
    ])
})

test('a text past the Telegram limit is flagged while it is written', async () => {
  serve([])
  worker.use(handleSiteIntegrationsList({ body: [TELEGRAM_INTEGRATION] }))
  const screen = await openEditor('telegram')

  await screen.getByLabelText('Message').fill('a'.repeat(4097))

  await expect.element(screen.getByText('4,097 / 4,096')).toBeInTheDocument()
  await expect.element(screen.getByText(/cannot go out until it is shorter/)).toBeInTheDocument()
})

// The Telegram Broadcast has the same Message content as a step: an image (its caption has the
// smaller limit), link buttons, the link preview and an unsubscribe button.
test('a Telegram broadcast carries an image, buttons, no preview and an unsubscribe button', async () => {
  const bodies: unknown[] = []
  serve([], bodies)
  worker.use(handleSiteIntegrationsList({ body: [TELEGRAM_INTEGRATION] }))
  const screen = await openEditor('telegram')

  await screen.getByLabelText('Message').fill('Hello')
  await screen.getByLabelText('Image URL').fill('https://example.com/a.png')
  await expect.element(screen.getByText('5 / 1,024')).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Add a button' }).click()
  await screen.getByRole('textbox', { name: 'Button 1 label' }).fill('Open')
  await screen.getByRole('textbox', { name: 'Button 1 URL' }).fill('https://example.com/b')
  await screen.getByRole('switch', { name: 'Show a preview of links in the text' }).click()
  await screen.getByRole('switch', { name: /^Unsubscribe button/ }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toMatchObject([
      {
        segmentId: EVERYONE.id,
        content: {
          channel: 'telegram',
          text: 'Hello',
          imageUrl: 'https://example.com/a.png',
          buttons: [{ label: 'Open', url: 'https://example.com/b' }],
          linkPreview: false,
          unsubscribeButton: 'Unsubscribe',
        },
      },
    ])
})

// Only the Contacts with a Binding on the bot are reached, so the Send cap is compared with the
// recipients the preview counts for the Channel and Integration, not with every matching Contact.
test('a Telegram broadcast is warned about by its recipients, not by every contact', async () => {
  const previews: unknown[] = []
  // The recipients counted for each Integration: none chosen yet, then the News bot.
  const recipients = new Map([
    ['', 100],
    [TELEGRAM_INTEGRATION.id, 12_000],
  ])
  serve([], [], { perDay: 5000, sentLast24h: 0 })
  worker.use(
    handleSiteIntegrationsList({ body: [TELEGRAM_INTEGRATION] }),
    handleSiteSegmentsPreview(async ({ request }) => {
      const body = await request.json()
      previews.push(body)
      return HttpResponse.json({
        count: 50_000,
        recipients: recipients.get(body.integrationId ?? ''),
      })
    }),
  )
  const screen = await openEditor('telegram')

  await openRow(screen, 'To')
  await expect
    .poll(() => previews)
    .toEqual([{ condition: EVERYONE.condition, channel: 'telegram' }])
  await expect.element(screen.getByText(/Send cap/)).not.toBeInTheDocument()
  await openRow(screen, 'From')
  await screen.getByRole('combobox', { name: 'Send through' }).click()
  await screen.getByRole('option', { name: 'News bot' }).click()
  await openRow(screen, 'To')

  await expect
    .element(screen.getByText(/12,000 contacts.*Send cap.*about 2 days/))
    .toBeInTheDocument()
  expect(previews).toEqual([
    { condition: EVERYONE.condition, channel: 'telegram' },
    { condition: EVERYONE.condition, channel: 'telegram', integrationId: testId(2) },
  ])
})
