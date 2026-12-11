import { useState } from 'react'
import type { ReactElement } from 'react'
import { expect, test, vi } from 'vitest'
import { userEvent } from 'vitest/browser'

import {
  handleSiteTelegramPreviewRender,
  handleSiteWorkspacesList,
} from '../../generated/site/msw.gen.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { workspace as workspacePayload } from '../../test/payloads.ts'
import { servePictureUploads, UPLOADED_PICTURE } from '../../test/pictureUpload.ts'
import { problem } from '../../test/problem.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import type { TelegramContentValue } from '../../utils/telegramContent.ts'
import { TelegramContentEditor } from './TelegramContentEditor.tsx'

const BASE: TelegramContentValue = {
  text: '',
  imageUrl: '',
  buttons: [],
  linkPreview: true,
  unsubscribeButton: '',
}

function Harness({
  initial,
  onChange,
}: {
  initial: TelegramContentValue
  onChange?: (next: TelegramContentValue) => void
}) {
  const [value, setValue] = useState(initial)
  return (
    <TelegramContentEditor
      value={value}
      onChange={(next) => {
        setValue(next)
        onChange?.(next)
      }}
    />
  )
}

// The editor reads the Workspace (whether pictures may be uploaded), so it is mounted in its route.
async function renderWithProviders(ui: ReactElement) {
  const { screen } = await renderWithRouter(ui, routeMount(workspaceRoute, { workspaceId: '1' }))
  return screen
}

test('a text over the limit is refused as a message, and under a smaller caption limit with an image', async () => {
  const long = 'x'.repeat(1100)

  const asText = await renderWithProviders(<Harness initial={{ ...BASE, text: long }} />)
  await expect.element(asText.getByText('1,100 / 4,096')).toBeVisible()
  await expect.element(asText.getByText(/in a message/)).not.toBeInTheDocument()
  await asText.unmount()

  const asCaption = await renderWithProviders(
    <Harness initial={{ ...BASE, text: long, imageUrl: 'https://cdn.example.com/a.png' }} />,
  )
  await expect.element(asCaption.getByText('1,100 / 1,024')).toBeVisible()
  await expect.element(asCaption.getByText(/in a caption/)).toBeVisible()
})

test('link buttons are added, edited and removed', async () => {
  const screen = await renderWithProviders(<Harness initial={BASE} />)

  await screen.getByRole('button', { name: 'Add a button' }).click()
  await screen.getByLabelText('Button 1 label').fill('Open')
  await screen.getByLabelText('Button 1 URL').fill('https://example.com/a')
  await expect.element(screen.getByLabelText('Button 1 label')).toHaveValue('Open')

  await screen.getByRole('button', { name: 'Remove button 1' }).click()

  await expect.element(screen.getByLabelText('Button 1 label')).not.toBeInTheDocument()
})

test('a merge tag is inserted into the text', async () => {
  const screen = await renderWithProviders(<Harness initial={BASE} />)

  await screen.getByText('Insert a merge tag').click()
  await screen.getByRole('menuitem', { name: 'first_name' }).click()

  await expect
    .element(screen.getByRole('textbox', { name: 'Message' }))
    .toHaveTextContent('{{ first_name }}')
})

// The text is written as Telegram shows it, and stored as Telegram's HTML: the toolbar's marks are
// its tags, a line its own line.
// The editor is made once; its handlers still write over the latest message, so a text typed after
// another field changed keeps that field.
test('typing keeps what was set elsewhere in the message', async () => {
  const onChange = vi.fn<(next: TelegramContentValue) => void>()
  const screen = await renderWithProviders(<Harness initial={BASE} onChange={onChange} />)

  await screen.getByRole('button', { name: 'Add a button' }).click()
  await screen.getByLabelText('Button 1 label').fill('Open')
  await screen.getByRole('textbox', { name: 'Message' }).fill('Hello')

  await expect
    .poll(() => onChange.mock.lastCall?.[0])
    .toMatchObject({
      text: 'Hello',
      buttons: [{ label: 'Open', url: '' }],
    })
})

test('the toolbar formats the text, which is stored as Telegram HTML', async () => {
  const onChange = vi.fn<(next: TelegramContentValue) => void>()
  const screen = await renderWithProviders(<Harness initial={BASE} onChange={onChange} />)

  await screen.getByRole('textbox', { name: 'Message' }).fill('Hello ')
  await screen.getByRole('button', { name: 'Bold' }).click()
  await userEvent.keyboard('there')
  await screen.getByRole('button', { name: 'Bold' }).click()
  await userEvent.keyboard('{Enter}')
  await screen.getByRole('button', { name: 'Spoiler' }).click()
  await userEvent.keyboard('hidden')

  await expect
    .poll(() => onChange.mock.lastCall?.[0].text)
    .toBe('Hello <b>there</b>\n<tg-spoiler>hidden</tg-spoiler>')
})

test('the Preview shows the text as the server renders the unsaved one, with its buttons', async () => {
  const previews: unknown[] = []
  worker.use(
    handleSiteTelegramPreviewRender(recording(previews, { text: '<b>Hi ALEX</b> in Berlin' })),
  )
  const text = '<b>Hi {{ first_name | upcase }}</b>{% if country %} in Berlin{% endif %}'
  const screen = await renderWithProviders(
    <Harness
      initial={{ ...BASE, text, buttons: [{ label: 'Open', url: 'https://example.com/a' }] }}
    />,
  )

  await screen.getByRole('button', { name: 'Preview' }).click()

  const preview = screen.getByRole('figure', { name: 'Preview for a sample contact' })
  await expect.element(preview).toHaveTextContent('Hi ALEX in BerlinOpen')
  expect(previews).toEqual([{ text }])
})

test('a text the server cannot render is refused with its reason in the Preview', async () => {
  worker.use(
    handleSiteTelegramPreviewRender(() =>
      problem(400, {
        detail: 'The text is not valid',
        errors: { text: ['The tag "if" has no condition.'] },
      }),
    ),
  )
  const screen = await renderWithProviders(<Harness initial={{ ...BASE, text: 'Hi {% if %}' }} />)

  await screen.getByRole('button', { name: 'Preview' }).click()

  await expect
    .element(screen.getByRole('alert').getByText(/The tag "if" has no condition/))
    .toBeVisible()
})

test('the unsubscribe button is part of the content and shows last in the preview', async () => {
  worker.use(handleSiteTelegramPreviewRender({ body: { text: '' } }))
  const screen = await renderWithProviders(
    <Harness initial={{ ...BASE, buttons: [{ label: 'Open', url: 'https://example.com/a' }] }} />,
  )

  await screen.getByRole('switch', { name: /^Unsubscribe button/ }).click()
  await screen.getByLabelText('Unsubscribe button label').fill('Stop')
  await screen.getByRole('button', { name: 'Preview' }).click()

  const preview = screen.getByRole('figure', { name: 'Preview for a sample contact' })
  await expect.element(preview).toHaveTextContent('OpenStop')
  await userEvent.keyboard('{Escape}')
  await expect.element(preview).not.toBeInTheDocument()
})

// A picture dropped on the text is uploaded and becomes the message's image, shown over the text;
// the message holds the address the image library gave it.
test('a picture dropped on the text becomes the image', async () => {
  worker.use(handleSiteWorkspacesList({ body: [workspacePayload({ id: '1' })] }))
  servePictureUploads()
  const onChange = vi.fn<(next: TelegramContentValue) => void>()
  const screen = await renderWithProviders(<Harness initial={BASE} onChange={onChange} />)
  const text = screen.getByRole('textbox', { name: 'Message' })
  await expect.element(text).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Add an image' })).toBeVisible()

  const target = text.element()
  // ProseMirror takes a drop at a position of the text: the first line's.
  const { x, y } = target.getBoundingClientRect()
  const dataTransfer = new DataTransfer()
  dataTransfer.items.add(
    new File([new Uint8Array([137, 80, 78, 71])], 'a.png', { type: 'image/png' }),
  )
  target.dispatchEvent(
    new DragEvent('drop', {
      dataTransfer,
      bubbles: true,
      cancelable: true,
      clientX: x + 24,
      clientY: y + 24,
    }),
  )

  await expect
    .element(screen.getByRole('img', { name: "The message's image" }))
    .toHaveAttribute('src', UPLOADED_PICTURE)
  expect(onChange.mock.lastCall?.[0].imageUrl).toBe(UPLOADED_PICTURE)
  await expectAccessible()
  await screen.getByRole('button', { name: 'Remove image' }).click()
  await expect
    .element(screen.getByRole('img', { name: "The message's image" }))
    .not.toBeInTheDocument()
  expect(onChange.mock.lastCall?.[0].imageUrl).toBe('')
})
