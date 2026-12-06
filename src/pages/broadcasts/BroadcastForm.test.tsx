import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { page as browser, userEvent } from 'vitest/browser'

import {
  handleSiteBroadcastsGet,
  handleSiteBroadcastsUpdate,
  handleSiteImagesList,
  handleSiteImagesUpload,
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
import { problem } from '../../test/problem.ts'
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

function draft(channel: BroadcastChannel, content: object = BLANK[channel]) {
  return {
    id: testId(7),
    name: 'Launch',
    channel,
    status: 'draft',
    revision: 1,
    segmentId: EVERYONE.id,
    integrationId: null,
    editorVersion: null,
    content,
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

// The draft's edit page, on its Channel's editor, with the content given or none.
async function openEditor(channel: BroadcastChannel = 'email', content?: object) {
  worker.use(
    handleSiteBroadcastsGet(() => HttpResponse.json(draft(channel, content))),
    handleSiteBroadcastsUpdate(recording(saved, draft(channel, content))),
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

// A picture between two paragraphs, as an agent may write a message through the API (ADR 0078).
const WITH_IMAGE = {
  type: 'doc',
  content: [
    { type: 'paragraph', content: [{ type: 'text', text: 'Before the picture' }] },
    { type: 'image', attrs: { src: 'https://cdn.example.com/hero.png', alt: 'Our new product' } },
    { type: 'paragraph', content: [{ type: 'text', text: 'After the picture' }] },
  ],
}

// The editor opens a document it can read in full, an image included, instead of dropping it,
// and an edit saves the editor's document with its picture. The "/" menu offers no image block.
test('a message with an image opens with its picture and text, and an edit keeps the picture', async () => {
  const bodies: unknown[] = []
  serve([], bodies)
  const screen = await openEditor('email', { ...BLANK.email, subject: 'Launch', doc: WITH_IMAGE })

  await expect
    .element(screen.getByRole('img', { name: 'Our new product' }))
    .toHaveAttribute('src', 'https://cdn.example.com/hero.png')
  await expect.element(screen.getByText('Before the picture')).toBeInTheDocument()
  await expect.element(screen.getByText('After the picture')).toBeInTheDocument()
  // The editor's "/" menu lists its blocks, and an image is not among them: it would upload one.
  await screen.getByText('After the picture').click()
  await userEvent.keyboard('{End}{Enter}/')
  await expect.element(screen.getByRole('button', { name: 'Divider' })).toBeVisible()
  expect(screen.getByRole('button', { name: /^image/i }).elements()).toEqual([])
  await userEvent.keyboard('{Escape}{Backspace}')
  await screen.getByRole('button', { name: 'Insert a merge tag' }).click()
  await screen.getByRole('menuitem', { name: 'first_name' }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => JSON.stringify(bodies)).toContain('{{ first_name }}')
  const doc = JSON.stringify(bodies)
  expect(doc).toContain('"src":"https://cdn.example.com/hero.png"')
  expect(doc).toContain('"alt":"Our new product"')
  expect(doc).toContain('Before the picture')
  expect(doc).toContain('After the picture')
})

// A picture copied to the clipboard (a screenshot), pasted into the message.
function pastePicture(screen: Screen) {
  const files = new DataTransfer()
  files.items.add(
    new File([new Uint8Array([137, 80, 78, 71])], 'q3-draft.png', { type: 'image/png' }),
  )
  screen
    .getByRole('textbox', { name: 'Message' })
    .element()
    .dispatchEvent(
      new ClipboardEvent('paste', { clipboardData: files, bubbles: true, cancelable: true }),
    )
}

// The address of the message's one picture, as the editor shows it.
function pictureSrc() {
  return document.querySelector('.ProseMirror img')?.getAttribute('src') ?? null
}

const UPLOADED = {
  id: testId(30),
  url: 'https://app.test/media/0123456789abcdef0123456789abcdef.png',
  type: 'png',
  size: 4,
  createdAt: TIMESTAMPS.createdAt,
}

// A pasted picture goes to the image library and lands in the message at its public address. While
// it uploads the message points at a picture only this browser has, so Save refuses and says why.
test('a pasted picture uploads, and Save refuses until it has its address', async () => {
  const bodies: unknown[] = []
  serve([], bodies)
  // The upload answers when the test says so.
  const upload = Promise.withResolvers<Response>()
  worker.use(handleSiteImagesUpload(async () => upload.promise))
  const screen = await openEditor('email', { ...BLANK.email, subject: 'Launch', doc: DOC })

  await screen.getByText('Hello there').click()
  pastePicture(screen)
  await expect.poll(pictureSrc).toMatch(/^blob:/)
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .element(screen.getByText('A picture is still uploading.', { exact: false }))
    .toBeVisible()
  expect(bodies).toEqual([])
  upload.resolve(HttpResponse.json(UPLOADED))
  await expect.poll(pictureSrc).toBe(UPLOADED.url)
  await expectAccessible()
  await screen.getByRole('button', { name: 'Save' }).click()
  await expect.poll(() => JSON.stringify(bodies)).toContain(`"src":"${UPLOADED.url}"`)
})

// The editor takes out a picture whose upload failed; the Member is told the server's reason.
test('a failed upload shows its reason and leaves no picture', async () => {
  serve([])
  worker.use(
    handleSiteImagesUpload(() =>
      problem(422, { detail: 'the file is not a PNG, JPEG or GIF picture' }),
    ),
  )
  const screen = await openEditor('email', { ...BLANK.email, subject: 'Launch', doc: DOC })

  await screen.getByText('Hello there').click()
  pastePicture(screen)

  await expect.element(screen.getByText('the file is not a PNG, JPEG or GIF picture')).toBeVisible()
  await expect.poll(pictureSrc).toBeNull()
})

// Two paragraphs, for a picture to go between.
const TWO_PARAGRAPHS = {
  type: 'doc',
  content: [
    { type: 'paragraph', content: [{ type: 'text', text: 'Opening line' }] },
    { type: 'paragraph', content: [{ type: 'text', text: 'Closing line' }] },
  ],
}

// An upload of the library before UPLOADED.
const EARLIER = {
  id: testId(31),
  url: 'https://app.test/media/fedcba9876543210fedcba9876543210.gif',
  type: 'gif',
  size: 2048,
  createdAt: '2025-11-03T09:30:00Z',
}

// The draft opened with the caret at the end of its first paragraph, and "Insert image" opened.
// On a desktop's width: in tests Mantine renders the dialog where its button stands, not at the end
// of the page, and its layer starts at the button, which a narrow window would push the dialog past.
async function openInsertImage() {
  await browser.viewport(1280, 900)
  const screen = await openEditor('email', {
    ...BLANK.email,
    subject: 'Launch',
    doc: TWO_PARAGRAPHS,
  })
  await screen.getByText('Opening line').click()
  await userEvent.keyboard('{End}')
  await screen.getByRole('button', { name: 'Insert image' }).click()
  return screen
}

// Whether the saved message holds src between its two paragraphs.
function between(bodies: unknown[], src: string) {
  const doc = JSON.stringify(bodies)
  return [doc.indexOf('Opening line'), doc.indexOf(`"src":"${src}"`), doc.indexOf('Closing line')]
}

// The dialog lists the library newest first; the picture picked goes where the caret was.
test('"Insert image" inserts an earlier upload at the caret', async () => {
  const bodies: unknown[] = []
  serve([], bodies)
  worker.use(handleSiteImagesList(() => HttpResponse.json(page([UPLOADED, EARLIER]))))
  const screen = await openInsertImage()

  const dialog = screen.getByRole('dialog', { name: 'Insert image' })
  await expect.element(dialog.getByRole('button', { name: / uploaded / }).first()).toBeVisible()
  await expectAccessible()
  await dialog.getByRole('button', { name: 'GIF uploaded 11/03/2025' }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => between(bodies, EARLIER.url)).toSatisfy(([a, b, c]) => a < b && b < c)
})

// A library with nothing in it says so, and a picture hosted elsewhere goes in by its address,
// with Enter as with the button; an address of another scheme is refused under the field.
test('"Insert image" inserts a picture by its URL', async () => {
  const bodies: unknown[] = []
  serve([], bodies)
  worker.use(handleSiteImagesList(() => HttpResponse.json(page([]))))
  const screen = await openInsertImage()

  await expect.element(screen.getByText('No uploads yet')).toBeVisible()
  const url = screen.getByRole('textbox', { name: 'Picture URL' })
  await url.fill('ftp://cdn.example.com/banner.png')
  await screen.getByRole('button', { name: 'Insert', exact: true }).click()
  await expect.element(screen.getByText('Enter an http or https address')).toBeVisible()
  await url.fill('https://cdn.example.com/banner.png')
  await userEvent.keyboard('{Enter}')
  await expect.poll(pictureSrc).toBe('https://cdn.example.com/banner.png')
  expect(bodies).toEqual([])
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => between(bodies, 'https://cdn.example.com/banner.png'))
    .toSatisfy(([a, b, c]) => a < b && b < c)
})

// The file a test picks with "Upload new": Mantine's FileButton opens the picker of a hidden file
// input, which takes the file.
async function pickFile(screen: Screen) {
  await userEvent.upload(
    screen.container.querySelector('input[type="file"]') ?? document.body,
    new File([new Uint8Array([137, 80, 78, 71])], 'q3-draft.png', { type: 'image/png' }),
  )
}

// "Upload new" opens the file picker; the file chosen shows at the caret at once from a local
// address, as a dropped one does, and the dialog closes. Save refuses until the upload answers,
// then the picture is at its public address.
test('"Upload new" shows the picture chosen at once and swaps in its address', async () => {
  const bodies: unknown[] = []
  serve([], bodies)
  // The upload answers when the test says so.
  const upload = Promise.withResolvers<Response>()
  worker.use(
    handleSiteImagesList(() => HttpResponse.json(page([]))),
    handleSiteImagesUpload(async () => upload.promise),
  )
  const screen = await openInsertImage()

  const dialog = screen.getByRole('dialog', { name: 'Insert image' })
  await expect.element(dialog.getByRole('button', { name: 'Upload new' })).toBeVisible()
  await pickFile(screen)
  await expect.poll(pictureSrc).toMatch(/^blob:/)
  await expect.element(dialog).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Save' }).click()
  await expect
    .element(screen.getByText('A picture is still uploading.', { exact: false }))
    .toBeVisible()
  expect(bodies).toEqual([])
  upload.resolve(HttpResponse.json(UPLOADED))
  await expect.poll(pictureSrc).toBe(UPLOADED.url)
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => between(bodies, UPLOADED.url)).toSatisfy(([a, b, c]) => a < b && b < c)
})

// A picture chosen with "Upload new" whose upload fails is taken out, and the Member is told why.
test('"Upload new" takes out a picture whose upload failed and says why', async () => {
  serve([])
  worker.use(
    handleSiteImagesList(() => HttpResponse.json(page([]))),
    handleSiteImagesUpload(() =>
      problem(422, { detail: 'the file is not a PNG, JPEG or GIF picture' }),
    ),
  )
  const screen = await openInsertImage()

  await pickFile(screen)

  await expect.element(screen.getByText('the file is not a PNG, JPEG or GIF picture')).toBeVisible()
  await expect.poll(pictureSrc).toBeNull()
})

// An instance with no storage for uploads offers none: the dialog says so and keeps the earlier
// uploads and insert by URL, and a pasted picture is not sent anywhere and says why it is gone.
test('without storage the editor offers no upload, says so, and keeps insert by URL', async () => {
  const bodies: unknown[] = []
  serve([], bodies)
  const uploads: unknown[] = []
  worker.use(
    handleSiteWorkspacesList({ body: [{ ...workspace, imageUploadAvailable: false }] }),
    handleSiteImagesList(() => HttpResponse.json(page([EARLIER]))),
    handleSiteImagesUpload(recording(uploads, UPLOADED)),
  )
  const screen = await openInsertImage()

  const dialog = screen.getByRole('dialog', { name: 'Insert image' })
  await expect
    .element(
      dialog.getByText('This instance has no storage for uploaded pictures', { exact: false }),
    )
    .toBeVisible()
  await expect
    .element(dialog.getByRole('button', { name: 'GIF uploaded 11/03/2025' }))
    .toBeVisible()
  expect(dialog.getByRole('button', { name: 'Upload new' }).elements()).toEqual([])
  await expectAccessible()
  await dialog
    .getByRole('textbox', { name: 'Picture URL' })
    .fill('https://cdn.example.com/banner.png')
  await dialog.getByRole('button', { name: 'Insert', exact: true }).click()
  await expect.poll(pictureSrc).toBe('https://cdn.example.com/banner.png')

  await screen.getByText('Closing line').click()
  pastePicture(screen)
  await expect
    .element(
      screen.getByText('This instance has no storage for uploaded pictures', { exact: false }),
    )
    .toBeVisible()
  await expect
    .poll(() =>
      [...document.querySelectorAll('.ProseMirror img')].map((img) => img.getAttribute('src')),
    )
    .toEqual(['https://cdn.example.com/banner.png'])
  expect(uploads).toEqual([])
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

const SMS_INTEGRATION = {
  ...EMAIL_INTEGRATION,
  id: testId(3),
  name: 'Acme Twilio',
  channel: 'sms' as const,
  provider: 'twilio' as const,
  isDefault: false,
  config: {
    kind: 'twilio' as const,
    credential: 'authToken' as const,
    accountSid: 'AC00000000000000000000000000000001',
    apiKeySid: '',
    secret: '',
    from: '+15017250604',
    fromKind: 'number' as const,
    callbacksSet: true,
  },
}

test('an SMS broadcast is written as a plain text and saved under its Channel', async () => {
  const bodies: unknown[] = []
  serve([], bodies)
  worker.use(handleSiteIntegrationsList({ body: [EMAIL_INTEGRATION, SMS_INTEGRATION] }))
  const screen = await openEditor('sms')

  await openRow(screen, 'From')
  await screen.getByRole('combobox', { name: 'Send through' }).click()
  await screen.getByRole('option', { name: 'Acme Twilio' }).click()
  await screen.getByRole('textbox', { name: /^Message/ }).fill('Hi {{ first_name }}, 20% off')
  // A brace is a GSM-7 extension character, counted twice.
  await expect.element(screen.getByText('32 characters · GSM-7 · 1 segment')).toBeVisible()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toMatchObject([
      {
        segmentId: EVERYONE.id,
        integrationId: testId(3),
        content: { channel: 'sms', text: 'Hi {{ first_name }}, 20% off', linkTracking: true },
      },
    ])
})

test('an SMS broadcast counts its links as short links and may keep them as written', async () => {
  const bodies: unknown[] = []
  serve([], bodies)
  worker.use(handleSiteIntegrationsList({ body: [EMAIL_INTEGRATION, SMS_INTEGRATION] }))
  const screen = await openEditor('sms')
  const text = `Sale https://shop.example/${'p'.repeat(100)}`

  await openRow(screen, 'From')
  await screen.getByRole('combobox', { name: 'Send through' }).click()
  await screen.getByRole('option', { name: 'Acme Twilio' }).click()
  await screen.getByRole('textbox', { name: /^Message/ }).fill(text)
  await expect
    .element(screen.getByText(`${5 + workspace.shortLinkLength} characters · GSM-7 · 1 segment`))
    .toBeVisible()
  await screen.getByRole('switch', { name: /^Track links/ }).click()
  await expect.element(screen.getByText('126 characters · GSM-7 · 1 segment')).toBeVisible()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toMatchObject([
      {
        segmentId: EVERYONE.id,
        integrationId: testId(3),
        content: { channel: 'sms', text, linkTracking: false },
      },
    ])
})
