import { expect, test } from 'vitest'

import { renderWithProviders } from '../test/renderWithProviders.tsx'
import { EventActionName, EventActionOption } from './EventActionName.tsx'

test("a customer's action is shown as it was tracked", async () => {
  const screen = await renderWithProviders(<EventActionName action="Order Completed" />)

  await expect.element(screen.getByText('Order Completed')).toBeInTheDocument()
})

test('a System event keeps its action on hover', async () => {
  const screen = await renderWithProviders(<EventActionName action="email.opened" />)

  await screen.getByText('Opened an email').hover()

  await expect.element(screen.getByText('email.opened')).toBeInTheDocument()
})

test('an option of a System event names it and shows the action it puts in the field', async () => {
  const screen = await renderWithProviders(<EventActionOption action="email.clicked" />)

  await expect.element(screen.getByText('Clicked a link in an email')).toBeInTheDocument()
  await expect.element(screen.getByText('email.clicked')).toBeInTheDocument()
})

test("an option of a customer's action is the action alone", async () => {
  const screen = await renderWithProviders(<EventActionOption action="purchase" />)

  await expect.element(screen.getByText('purchase')).toBeInTheDocument()
})
