import { Button } from '@mantine/core'
import { http } from 'msw'
import type { ReactElement } from 'react'
import { expect, test, vi } from 'vitest'
import { userEvent } from 'vitest/browser'

import { refusedBy } from '../../forms/refusals.ts'
import { submitForm } from '../../forms/submitForm.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import type { SitePreviewTelegramInput } from '../../generated/site-orval/models.ts'
import { getSiteTelegramPreviewCreateMockHandler } from '../../generated/site-orval/site-telegram-preview/site-telegram-preview.msw.ts'
import { getSiteTelegramPreviewCreateUrl } from '../../generated/site-orval/site-telegram-preview/site-telegram-preview.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { workspace as workspacePayload } from '../../test/payloads.ts'
import { pictureFile, servePictureUploads, UPLOADED_PICTURE } from '../../test/pictureUpload.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal, refusedWith } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { NOTHING_BOUND } from '../../utils/mergeTags.ts'
import type { TelegramContentValue } from '../../utils/telegramContent.ts'
import { TelegramContentEditor } from './TelegramContentEditor.tsx'

const BASE: TelegramContentValue = {
  text: '',
  imageUrl: '',
  buttons: [],
  linkPreview: true,
  unsubscribeButton: '',
}

// The Save button's label: a test's own word, not the app's catalog.
const SAVE = 'Save'

// What the server refuses unless a test says otherwise: no field.
const NO_REFUSAL: Record<string, string[]> = {}

// The editor in a form of its own, as a Broadcast's or an Automation step's holds it: each change
// reaches onChange as the form's values (the step's draft), and Save submits it, refused by the
// server at the fields refusal names (none unless a test names some).
function Harness({
  initial,
  onChange,
  refusal = NO_REFUSAL,
}: {
  initial: TelegramContentValue
  onChange?: (next: TelegramContentValue) => void
  refusal?: Record<string, string[]>
}) {
  const form = useAppForm({
    defaultValues: initial,
    validators: {
      onSubmitAsync: async ({ formApi }) => refusedBy(formApi, refusedWith(refusal)),
    },
    listeners: { onChange: ({ formApi }) => onChange?.(formApi.state.values) },
  })
  return (
    <form
      onSubmit={(event) => {
        event.preventDefault()
        void submitForm(form)
      }}
    >
      <TelegramContentEditor
        form={form}
        fields={{
          text: 'text',
          imageUrl: 'imageUrl',
          buttons: 'buttons',
          linkPreview: 'linkPreview',
          unsubscribeButton: 'unsubscribeButton',
        }}
        bound={NOTHING_BOUND}
      />
      <Button type="submit">{SAVE}</Button>
    </form>
  )
}

// The editor reads the Workspace (whether pictures may be uploaded), so it is mounted in its route.
async function renderEditor(ui: ReactElement) {
  const { screen } = await renderWithRouter(ui, routeMount(workspaceRoute, { workspaceId: '1' }))
  return screen
}

// The counter counts against the limit that applies: a message's, or a caption's with an image. It
// is a measure, and an error is the form's alone (ADR 0203).
test("the counter counts against a message's limit, and a caption's with an image", async () => {
  const long = 'x'.repeat(1100)

  const asText = await renderEditor(<Harness initial={{ ...BASE, text: long }} />)
  await expect.element(asText.getByText('1,100 / 4,096')).toBeVisible()
  await asText.unmount()

  const asCaption = await renderEditor(
    <Harness initial={{ ...BASE, text: long, imageUrl: 'https://cdn.example.com/a.png' }} />,
  )
  await expect.element(asCaption.getByText('1,100 / 1,024')).toBeVisible()
})

test("the form's error at a field shows on its input: the text, the image URL and a button's URL", async () => {
  const screen = await renderEditor(
    <Harness
      initial={{ ...BASE, text: 'Hi', buttons: [{ label: 'Open', url: 'http://example.com' }] }}
      refusal={{
        text: ['The text is blank'],
        imageUrl: ['The image must be an https URL'],
        'buttons[0].url': ['The URL must be https'],
      }}
    />,
  )
  await expect.element(screen.getByRole('textbox', { name: 'Message' })).toBeVisible()

  await screen.getByRole('button', { name: SAVE }).click()

  await expect.element(screen.getByText('The text is blank')).toBeVisible()
  await expect
    .element(screen.getByRole('textbox', { name: 'Image URL' }))
    .toHaveAttribute('aria-invalid', 'true')
  await expect.element(screen.getByText('The image must be an https URL')).toBeVisible()
  await expect
    .element(screen.getByLabelText('Button 1 URL'))
    .toHaveAttribute('aria-invalid', 'true')
  await expect.element(screen.getByText('The URL must be https')).toBeVisible()
  await expect.element(screen.getByLabelText('Button 1 label')).not.toHaveAttribute('aria-invalid')
})

test('link buttons are added, edited and removed', async () => {
  const screen = await renderEditor(<Harness initial={BASE} />)

  await screen.getByRole('button', { name: 'Add a button' }).click()
  await screen.getByLabelText('Button 1 label').fill('Open')
  await screen.getByLabelText('Button 1 URL').fill('https://example.com/a')
  await expect.element(screen.getByLabelText('Button 1 label')).toHaveValue('Open')

  await screen.getByRole('button', { name: 'Remove button 1' }).click()

  await expect.element(screen.getByLabelText('Button 1 label')).not.toBeInTheDocument()
})

test('removing the last link button by keyboard keeps the focus in the list', async () => {
  const buttons = ['a', 'b'].map((label) => ({ label, url: `https://example.com/${label}` }))
  const screen = await renderEditor(<Harness initial={{ ...BASE, buttons }} />)
  const first = screen.getByRole('button', { name: 'Remove button 1' })
  const second = screen.getByRole('button', { name: 'Remove button 2' })
  await expect.element(second).toBeVisible()

  second.element().focus()
  await userEvent.keyboard('{Enter}')
  await expect.element(second).not.toBeInTheDocument()
  await expect.element(first).toHaveFocus()

  await userEvent.keyboard('{Enter}')
  await expect.element(first).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Add a button' })).toHaveFocus()
})

test('at the limit of eight link buttons Add adds nothing and says why, on hover and by keyboard', async () => {
  const buttons = ['a', 'b', 'c', 'd', 'e', 'f', 'g', 'h'].map((label) => ({
    label,
    url: `https://example.com/${label}`,
  }))
  const screen = await renderEditor(<Harness initial={{ ...BASE, buttons }} />)
  const add = screen.getByRole('button', { name: 'Add a button' })
  const reason = screen.getByRole('tooltip', { name: 'You have reached the limit of 8 buttons' })

  await add.hover()
  await expect.element(reason).toBeVisible()
  await add.unhover()
  await expect.element(reason).not.toBeInTheDocument()

  // Add stands over the rows: the first row's label is the stop after it.
  screen.getByLabelText('Button 1 label').element().focus()
  await userEvent.keyboard('{Shift>}{Tab}{/Shift}')
  await expect.element(add).toHaveFocus()
  await expect.element(reason).toBeVisible()

  await userEvent.keyboard('{Enter}')
  await expect.element(screen.getByLabelText('Button 9 label')).not.toBeInTheDocument()
})

test('a merge tag is inserted into the text', async () => {
  const screen = await renderEditor(<Harness initial={BASE} />)

  await screen.getByText('Insert a merge tag').click()
  await screen.getByRole('menuitem', { name: 'first_name' }).click()

  await expect
    .element(screen.getByRole('textbox', { name: 'Message' }))
    .toHaveTextContent('{{ first_name }}')
})

// The editor is made once; its handlers still write over the latest message, so a text typed after
// another field changed keeps that field.
test('typing keeps what was set elsewhere in the message', async () => {
  const onChange = vi.fn<(next: TelegramContentValue) => void>()
  const screen = await renderEditor(<Harness initial={BASE} onChange={onChange} />)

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

// The text is written as Telegram shows it, and stored as Telegram's HTML: the toolbar's marks are
// its tags, a line its own line.
test('the toolbar formats the text, which is stored as Telegram HTML', async () => {
  const onChange = vi.fn<(next: TelegramContentValue) => void>()
  const screen = await renderEditor(<Harness initial={BASE} onChange={onChange} />)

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
    http.post<{ workspaceId: string }, SitePreviewTelegramInput>(
      getSiteTelegramPreviewCreateUrl(':workspaceId'),
      recording(previews, { text: '<b>Hi ALEX</b> in Berlin' }),
    ),
  )
  const text = '<b>Hi {{ first_name | upcase }}</b>{% if country %} in Berlin{% endif %}'
  const screen = await renderEditor(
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
    http.post<{ workspaceId: string }, SitePreviewTelegramInput>(
      getSiteTelegramPreviewCreateUrl(':workspaceId'),
      () =>
        siteRefusal(400, {
          fields: { text: 'The tag "if" has no condition.' },
          form: 'The text is not valid',
        }),
    ),
  )
  const screen = await renderEditor(<Harness initial={{ ...BASE, text: 'Hi {% if %}' }} />)

  await screen.getByRole('button', { name: 'Preview' }).click()

  await expect
    .element(screen.getByRole('alert').getByText(/The tag "if" has no condition/))
    .toBeVisible()
})

test('the unsubscribe button is part of the content and shows last in the preview', async () => {
  worker.use(getSiteTelegramPreviewCreateMockHandler({ text: '' }))
  const screen = await renderEditor(
    <Harness initial={{ ...BASE, buttons: [{ label: 'Open', url: 'https://example.com/a' }] }} />,
  )

  await screen.getByRole('checkbox', { name: /^Unsubscribe button/ }).click()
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
  worker.use(getSiteWorkspacesListMockHandler([workspacePayload({ id: '1' })]))
  servePictureUploads()
  const onChange = vi.fn<(next: TelegramContentValue) => void>()
  const screen = await renderEditor(<Harness initial={BASE} onChange={onChange} />)
  const text = screen.getByRole('textbox', { name: 'Message' })
  await expect.element(text).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Add an image' })).toBeVisible()

  const target = text.element()
  // ProseMirror takes a drop at a position of the text: the first line's.
  const { x, y } = target.getBoundingClientRect()
  const dataTransfer = new DataTransfer()
  dataTransfer.items.add(pictureFile('a.png'))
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
