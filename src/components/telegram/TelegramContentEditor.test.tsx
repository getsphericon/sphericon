import { useState } from 'react'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import { renderWithProviders } from '../../test/renderWithProviders.tsx'
import type { TelegramContentValue } from '../../utils/telegramContent.ts'
import { TelegramContentEditor } from './TelegramContentEditor.tsx'

const BASE: TelegramContentValue = {
  text: '',
  imageUrl: '',
  buttons: [],
  linkPreview: true,
  unsubscribeButton: '',
}

function Harness({ initial }: { initial: TelegramContentValue }) {
  const [value, setValue] = useState(initial)
  return <TelegramContentEditor value={value} onChange={setValue} />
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

  await expect.element(screen.getByLabelText('Message')).toHaveValue('{{ first_name }}')
})

test('the unsubscribe button is part of the content and shows last in the preview', async () => {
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
