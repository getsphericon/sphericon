import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { page as browserPage, userEvent } from 'vitest/browser'

import type {
  SiteUpdateTelegramBroadcastInput,
  SiteScheduleBroadcastInput,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteTelegramBroadcastsGetUrl,
  getSiteTelegramBroadcastsUpdateUrl,
  getSiteBroadcastsScheduleUrl,
} from '../../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { getSiteIntegrationsListMockHandler } from '../../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteSegmentsPreviewMockHandler } from '../../../generated/site-orval/site-segments/site-segments.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as telegramEditRoute } from '../../../routes/workspaces/$workspaceId/telegram-broadcasts/$broadcastId/edit.tsx'
import {
  broadcastReads,
  EVERYONE,
  openRow,
  REVIEWED,
  scheduleAt,
} from '../../../test/broadcastEditor.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  broadcastSummary,
  emailIntegration,
  telegramBroadcast,
  testId,
  workspace as workspacePayload,
} from '../../../test/payloads.ts'
import {
  holdPictureUploads,
  pickPicture,
  servePictureUploads,
  UPLOADED_PICTURE,
} from '../../../test/pictureUpload.ts'
import { recording } from '../../../test/recording.ts'
import { appShell, renderApp, renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { siteRefusal } from '../../../test/siteRefusal.ts'
import { worker } from '../../../test/worker.ts'
import { TelegramBroadcastEditPage } from './edit.tsx'

const EDIT_ROUTE = routeMount(telegramEditRoute, { workspaceId: '101', broadcastId: testId(7) })

const TELEGRAM_INTEGRATION = {
  ...emailIntegration(testId(2), 'News bot'),
  channel: 'telegram' as const,
  provider: 'telegram' as const,
  config: {
    kind: 'generic' as const,
    providerId: 'telegram',
    channel: 'telegram' as const,
    values: { username: 'news_bot' },
    address: 'news_bot',
  },
}

const WORKSPACE = workspacePayload({ postalAddress: null })

// A draft as the create modal leaves it, its audience chosen since: no message yet.
const BLANK = telegramBroadcast({ content: { ...telegramBroadcast().content, text: '' } })

// Serves the Telegram draft through Telegram's endpoints, its Saves recorded, and what the editor
// reads beside it: nobody counted and nothing held unless a test says so.
function serve(stored: object = BLANK) {
  const saved: unknown[] = []
  worker.use(
    getSiteWorkspacesListMockHandler([WORKSPACE]),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteTelegramBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json(stored),
    ),
    http.put<{ workspaceId: string; broadcastId: string }, SiteUpdateTelegramBroadcastInput>(
      getSiteTelegramBroadcastsUpdateUrl(':workspaceId', ':broadcastId'),
      recording(saved, stored),
    ),
    getSiteIntegrationsListMockHandler([
      emailIntegration(testId(1), 'Primary SMTP'),
      TELEGRAM_INTEGRATION,
    ]),
    ...broadcastReads(),
  )
  return saved
}

// The Telegram editor shows the text editor with its counter, and the Broadcast is saved through
// Telegram's own endpoint.
test('a Telegram broadcast is written as a text and saved through its own endpoint', async () => {
  const saved = serve()
  const { screen } = await renderWithRouter(<TelegramBroadcastEditPage />, EDIT_ROUTE)

  await openRow(screen, 'From')
  await screen.getByRole('combobox', { name: 'Sender' }).click()
  await screen.getByRole('option', { name: 'news_bot · News bot' }).click()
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

test('a text past the Telegram limit is counted against it while it is written', async () => {
  serve()
  const { screen } = await renderWithRouter(<TelegramBroadcastEditPage />, EDIT_ROUTE)

  await screen.getByRole('textbox', { name: 'Message' }).fill('a'.repeat(4097))

  await expect.element(screen.getByText('4,097 / 4,096')).toBeInTheDocument()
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
  const release = holdPictureUploads()
  const { screen } = await renderWithRouter(<TelegramBroadcastEditPage />, EDIT_ROUTE)

  await screen.getByRole('textbox', { name: 'Message' }).fill('Hello')
  await pickPicture(screen, 'Add an image')

  await expect.element(screen.getByRole('button', { name: 'Save' })).toBeDisabled()
  release()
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

// Telegram has no Test send (ADR 0080): the action is not offered, and scheduling is.
test('a Telegram broadcast offers no test send and can be scheduled', async () => {
  const schedules: unknown[] = []
  serve(telegramBroadcast())
  worker.use(
    getSiteSegmentsPreviewMockHandler({ count: 3, recipients: 2, unknownEngagement: 0 }),
    http.post<{ workspaceId: string; broadcastId: string }, SiteScheduleBroadcastInput>(
      getSiteBroadcastsScheduleUrl(':workspaceId', ':broadcastId'),
      recording(schedules, broadcastSummary({ channel: 'telegram', sendState: 'scheduled' })),
    ),
  )
  const { screen } = await renderWithRouter(<TelegramBroadcastEditPage />, EDIT_ROUTE)

  await scheduleAt(screen, '2030-05-06T07:08')
  await screen.getByRole('button', { name: 'Schedule broadcast' }).click()

  await expect.element(screen.getByText('Broadcast scheduled')).toBeInTheDocument()
  expect(schedules).toEqual([
    { schedule: { kind: 'moment', at: '2030-05-06T07:08' }, revision: REVIEWED },
  ])
  expect(screen.getByRole('button', { name: /Send test/ }).query()).toBeNull()
})

// Telegram's endpoint finds no Broadcast of another Channel (ADR 0210): an email Broadcast's id at
// the Telegram edit path is the not-found page, as an address no route matches.
test('an email broadcast at the Telegram edit path shows the not-found page', async () => {
  worker.use(
    ...appShell(),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteTelegramBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => siteRefusal(404, { fields: {}, form: 'Not found' }),
    ),
  )

  await renderApp(EDIT_ROUTE.initialPath)

  await expect.element(browserPage.getByRole('heading', { name: 'Page not found' })).toBeVisible()
})
