import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { page as browserPage, userEvent } from 'vitest/browser'

import {
  handleSiteBroadcastsOutsideWindow,
  handleSiteBroadcastsReview,
  handleSiteBroadcastsSchedule,
  handleSiteImagesUpload,
  handleSiteIntegrationsList,
  handleSiteSegmentsGet,
  handleSiteSegmentsList,
  handleSiteSegmentsPreview,
  handleSiteTelegramBroadcastsGet,
  handleSiteTelegramBroadcastsUpdate,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
import type { SendCap, SiteSegmentResource } from '../../../generated/site/types.gen.ts'
import { Route as telegramEditRoute } from '../../../routes/workspaces/$workspaceId/broadcasts/telegram/$broadcastId/edit.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  broadcastSummary,
  emailIntegration,
  page,
  telegramBroadcast,
  testId,
  TIMESTAMPS,
  workspace as workspacePayload,
} from '../../../test/payloads.ts'
import { pickBroadcastTime } from '../../../test/pickBroadcastTime.ts'
import { pickPicture, servePictureUploads, UPLOADED_PICTURE } from '../../../test/pictureUpload.ts'
import { problem } from '../../../test/problem.ts'
import { recording } from '../../../test/recording.ts'
import type { Screen } from '../../../test/renderWithProviders.tsx'
import { appShell, renderApp, renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { TelegramBroadcastEditPage } from './edit.tsx'

const EDIT_ROUTE = routeMount(telegramEditRoute, { workspaceId: '101', broadcastId: testId(7) })

// The Segment of all contacts: one with no conditions, the draft's audience.
const EVERYONE: SiteSegmentResource = {
  archivedAt: null,
  id: testId(8),
  name: 'All contacts',
  condition: { kind: 'group', combinator: 'and', entries: [] },
  authors: [],
  revision: 1,
  ...TIMESTAMPS,
}

const TELEGRAM_INTEGRATION = {
  ...emailIntegration(testId(2), 'News bot'),
  channel: 'telegram' as const,
  provider: 'telegram' as const,
  config: { kind: 'telegram' as const, token: '', botId: 7, username: 'news_bot' },
}

const WORKSPACE = workspacePayload({ postalAddress: null })

// The revision the review is read on: another than the read Broadcast's, so a test sees which one
// Schedule names.
const REVIEWED = 4

// A draft as the create modal leaves it, its audience chosen since: no message yet.
const BLANK = telegramBroadcast({ content: { ...telegramBroadcast().content, text: '' } })

// Serves the Telegram draft through Telegram's endpoints, its Saves recorded, and what the editor
// reads beside it: nobody counted and nothing held unless a test says so.
function serve(stored: object = BLANK, sendCap: SendCap | null = null) {
  const saved: unknown[] = []
  worker.use(
    handleSiteWorkspacesList({ body: [{ ...WORKSPACE, sendCap }] }),
    handleSiteTelegramBroadcastsGet(() => HttpResponse.json(stored)),
    handleSiteTelegramBroadcastsUpdate(recording(saved, stored)),
    handleSiteSegmentsList({ body: page([EVERYONE]) }),
    handleSiteSegmentsGet({ body: EVERYONE }),
    handleSiteIntegrationsList({
      body: [emailIntegration(testId(1), 'Primary SMTP'), TELEGRAM_INTEGRATION],
    }),
    handleSiteSegmentsPreview({ body: { count: 0, recipients: 0, unknownEngagement: 0 } }),
    handleSiteBroadcastsOutsideWindow({ body: { held: 0 } }),
    handleSiteBroadcastsReview({ body: { revision: REVIEWED, authors: [], hosts: [] } }),
  )
  return saved
}

// A row of the editor's checklist opens by its control, whose name starts with the row's label.
async function openRow(screen: Screen, label: string) {
  await screen.getByRole('button', { name: new RegExp(`^${label} `), expanded: false }).click()
}

// Schedule: the Send row's time, then the button it turns into, which asks first (ADR 0132).
async function scheduleAt(screen: Screen, at: string) {
  await openRow(screen, 'Send')
  await pickBroadcastTime(screen, at)
  await screen.getByRole('button', { name: 'Schedule…' }).click()
}

// The Telegram editor shows the text editor with its counter, and the Broadcast is saved through
// Telegram's own endpoint.
test('a Telegram broadcast is written as a text and saved through its own endpoint', async () => {
  const saved = serve()
  const { screen } = await renderWithRouter(<TelegramBroadcastEditPage />, EDIT_ROUTE)

  await openRow(screen, 'From')
  await screen.getByRole('combobox', { name: 'Send through' }).click()
  await screen.getByRole('option', { name: 'News bot' }).click()
  // Written as Telegram shows it, the bold made by the toolbar, and stored as Telegram's HTML.
  await screen.getByRole('textbox', { name: 'Message' }).fill('Hello ')
  await screen.getByRole('button', { name: 'Bold' }).click()
  await userEvent.keyboard('there')
  await expect.element(screen.getByText('18 / 4,096')).toBeInTheDocument()
  await expectAccessible()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => saved)
    .toMatchObject([
      {
        segmentId: EVERYONE.id,
        integrationId: testId(2),
        content: {
          channel: 'telegram',
          text: 'Hello <b>there</b>',
          buttons: [],
          linkPreview: true,
        },
      },
    ])
  await expect.element(screen.getByText('Broadcast updated')).toBeInTheDocument()
})

test('a text past the Telegram limit is flagged while it is written', async () => {
  serve()
  const { screen } = await renderWithRouter(<TelegramBroadcastEditPage />, EDIT_ROUTE)

  await screen.getByRole('textbox', { name: 'Message' }).fill('a'.repeat(4097))

  await expect.element(screen.getByText('4,097 / 4,096')).toBeInTheDocument()
  await expect.element(screen.getByText(/cannot go out until it is shorter/)).toBeInTheDocument()
})

// The Telegram Broadcast has the same Message content as a step: an image (its caption has the
// smaller limit), link buttons, the link preview and an unsubscribe button.
test('a Telegram broadcast carries an image, buttons, no preview and an unsubscribe button', async () => {
  const saved = serve()
  servePictureUploads()
  const { screen } = await renderWithRouter(<TelegramBroadcastEditPage />, EDIT_ROUTE)

  await screen.getByRole('textbox', { name: 'Message' }).fill('Hello')
  // A photo's caption has no link preview: its switch is there only while there is no image.
  await screen.getByRole('switch', { name: 'Show a preview of links in the text' }).click()
  // The image is uploaded to the image library, and the message holds its address.
  await pickPicture(screen, 'Add an image')
  await expect
    .element(screen.getByRole('img', { name: "The message's image" }))
    .toHaveAttribute('src', UPLOADED_PICTURE)
  await expect.element(screen.getByText('5 / 1,024')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('switch', { name: 'Show a preview of links in the text' }))
    .not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Add a button' }).click()
  await screen.getByRole('textbox', { name: 'Button 1 label' }).fill('Open')
  await screen.getByRole('textbox', { name: 'Button 1 URL' }).fill('https://example.com/b')
  await screen.getByRole('switch', { name: /^Unsubscribe button/ }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => saved)
    .toMatchObject([
      {
        segmentId: EVERYONE.id,
        content: {
          channel: 'telegram',
          text: 'Hello',
          imageUrl: UPLOADED_PICTURE,
          buttons: [{ label: 'Open', url: 'https://example.com/b' }],
          linkPreview: false,
          unsubscribeButton: 'Unsubscribe',
        },
      },
    ])
})

// While the picture uploads, the message holds no address for it: Save stays disabled until the
// upload answers.
test('Save is disabled while the message picture uploads', async () => {
  const saved = serve()
  const upload = Promise.withResolvers<Response>()
  worker.use(handleSiteImagesUpload(async () => upload.promise))
  const { screen } = await renderWithRouter(<TelegramBroadcastEditPage />, EDIT_ROUTE)

  await screen.getByRole('textbox', { name: 'Message' }).fill('Hello')
  await pickPicture(screen, 'Add an image')

  await expect.element(screen.getByRole('button', { name: 'Save' })).toBeDisabled()
  upload.resolve(
    HttpResponse.json({
      id: testId(30),
      url: UPLOADED_PICTURE,
      type: 'png',
      size: 4,
      createdAt: TIMESTAMPS.createdAt,
    }),
  )
  await expect.element(screen.getByRole('button', { name: 'Save' })).toBeEnabled()
  await screen.getByRole('button', { name: 'Save' }).click()
  await expect.poll(() => saved).toMatchObject([{ content: { imageUrl: UPLOADED_PICTURE } }])
})

test('editing a Telegram draft loads its message content and clears what is emptied', async () => {
  const read = telegramBroadcast({
    content: {
      channel: 'telegram',
      text: 'Hi',
      imageUrl: 'https://example.com/a.png',
      buttons: [{ label: 'Open', url: 'https://example.com/b' }],
      linkPreview: false,
      unsubscribeButton: 'Stop',
    },
  })
  const saved = serve(read)
  const { screen } = await renderWithRouter(<TelegramBroadcastEditPage />, EDIT_ROUTE)

  await expect
    .element(screen.getByRole('img', { name: "The message's image" }))
    .toHaveAttribute('src', 'https://example.com/a.png')
  await expect.element(screen.getByRole('textbox', { name: 'Button 1 label' })).toHaveValue('Open')
  await expect.element(screen.getByLabelText('Unsubscribe button label')).toHaveValue('Stop')

  await screen.getByRole('button', { name: 'Remove image' }).click()
  await expect
    .element(screen.getByRole('switch', { name: 'Show a preview of links in the text' }))
    .not.toBeChecked()
  await screen.getByRole('button', { name: 'Remove button 1' }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => saved)
    .toEqual([{ ...read, content: { ...read.content, imageUrl: '', buttons: [] } }])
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
  serve(BLANK, { perDay: 5000, sentLast24h: 0 })
  worker.use(
    handleSiteSegmentsPreview(async ({ request }) => {
      const body = await request.json()
      previews.push(body)
      return HttpResponse.json({
        count: 50_000,
        recipients: recipients.get(body.integrationId ?? ''),
      })
    }),
  )
  const { screen } = await renderWithRouter(<TelegramBroadcastEditPage />, EDIT_ROUTE)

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

// Telegram has no Test send (ADR 0080): the action is not offered, and scheduling is.
test('a Telegram broadcast offers no test send and can be scheduled', async () => {
  const schedules: unknown[] = []
  serve(telegramBroadcast())
  worker.use(
    handleSiteSegmentsPreview({ body: { count: 3, recipients: 2, unknownEngagement: 0 } }),
    handleSiteBroadcastsSchedule(
      recording(schedules, broadcastSummary({ channel: 'telegram', status: 'scheduled' })),
    ),
  )
  const { screen } = await renderWithRouter(<TelegramBroadcastEditPage />, EDIT_ROUTE)

  await scheduleAt(screen, '2030-05-06T07:08')
  await screen.getByRole('button', { name: 'Schedule broadcast' }).click()

  await expect.element(screen.getByText('Broadcast scheduled')).toBeInTheDocument()
  expect(schedules).toEqual([{ scheduledAt: '2030-05-06T07:08', revision: REVIEWED }])
  const sendTestButton = screen.getByRole('button', { name: /Send test/ }).elements()
  expect(sendTestButton).toEqual([])
})

// Telegram's endpoint finds no Broadcast of another Channel (ADR 0210): an email Broadcast's id at
// the Telegram edit path is the not-found page, as an address no route matches.
test('an email broadcast at the Telegram edit path shows the not-found page', async () => {
  worker.use(
    ...appShell(),
    handleSiteTelegramBroadcastsGet(() => problem(404, { title: 'Not found' })),
  )

  await renderApp(EDIT_ROUTE.initialPath)

  await expect.element(browserPage.getByRole('heading', { name: 'Page not found' })).toBeVisible()
  await expectAccessible()
})
