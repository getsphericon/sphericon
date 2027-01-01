import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type { SiteUpdateTelegramBroadcastInput } from '../../../generated/site-orval/models.ts'
import {
  getSiteTelegramBroadcastsGetUrl,
  getSiteTelegramBroadcastsUpdateUrl,
} from '../../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { getSiteIntegrationsListMockHandler } from '../../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as telegramEditRoute } from '../../../routes/workspaces/$workspaceId/telegram-broadcasts/$broadcastId/edit.tsx'
import { broadcastReads } from '../../../test/broadcastEditor.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  emailIntegration,
  telegramBroadcast,
  testId,
  workspace as workspacePayload,
} from '../../../test/payloads.ts'
import { holdPictureUploads, pickPicture, UPLOADED_PICTURE } from '../../../test/pictureUpload.ts'
import { recording } from '../../../test/recording.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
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
const BLANK = telegramBroadcast({
  variants: telegramBroadcast().variants.map((variant) => ({ ...variant, text: '' })),
})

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
  await expect.poll(() => saved).toMatchObject([{ variants: [{ imageUrl: UPLOADED_PICTURE }] }])
})

test('editing a Telegram draft loads its message content and clears what is emptied', async () => {
  const read = telegramBroadcast({
    variants: [
      {
        id: testId(9),
        channel: 'telegram',
        text: 'Hi',
        imageUrl: 'https://example.com/a.png',
        buttons: [{ label: 'Open', url: 'https://example.com/b' }],
        linkPreview: false,
        unsubscribeButton: 'Stop',
      },
    ],
  })
  const saved = serve(read)
  const { screen } = await renderWithRouter(<TelegramBroadcastEditPage />, EDIT_ROUTE)

  await expect
    .element(screen.getByRole('img', { name: "The message's image" }))
    .toHaveAttribute('src', 'https://example.com/a.png')
  await expect.element(screen.getByRole('textbox', { name: 'Button 1 label' })).toHaveValue('Open')
  await expect.element(screen.getByLabelText('Unsubscribe button label')).toHaveValue('Stop')
  await expectAccessible()

  await screen.getByRole('button', { name: 'Remove image' }).click()
  await expect
    .element(screen.getByRole('checkbox', { name: 'Show a preview of links in the text' }))
    .not.toBeChecked()
  await screen.getByRole('button', { name: 'Remove button 1' }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => saved)
    .toEqual([{ ...read, variants: [{ ...read.variants[0], imageUrl: '', buttons: [] }] }])
})
