import { expect, test, vi } from 'vitest'

import { renderWithProviders } from '../../test/renderWithProviders.tsx'
import { BroadcastHoldAlert } from './BroadcastHold.tsx'

test('the alert explains the hold by its reason', async () => {
  const screen = await renderWithProviders(<BroadcastHoldAlert reason="unverified_domain" />)

  await expect.element(screen.getByText('Sending is on hold')).toBeInTheDocument()
  await expect.element(screen.getByText(/sending domain is not verified/)).toBeInTheDocument()
  await expect
    .element(screen.getByText(/the remaining recipients are sent automatically/))
    .toBeInTheDocument()
})

test('a template hold that waits for Meta offers no other template', async () => {
  const screen = await renderWithProviders(
    <BroadcastHoldAlert
      reason="template_unavailable"
      templateHold="waiting"
      onReplaceTemplate={vi.fn<() => void>()}
    />,
  )

  await expect.element(screen.getByText(/Waiting for Meta/)).toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Pick another template' }))
    .not.toBeInTheDocument()
})

test('a withdrawn template offers to pick another', async () => {
  const picked: string[] = []
  const screen = await renderWithProviders(
    <BroadcastHoldAlert
      reason="template_unavailable"
      templateHold="replace_template"
      onReplaceTemplate={() => {
        picked.push('picked')
      }}
    />,
  )

  await expect.element(screen.getByText(/Meta has withdrawn the template/)).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Pick another template' }).click()

  expect(picked).toEqual(['picked'])
})
