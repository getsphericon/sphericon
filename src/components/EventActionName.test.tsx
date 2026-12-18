import { expect, test } from 'vitest'

import { renderWithProviders } from '../test/renderWithProviders.tsx'
import { EventActionName, EventActionOption } from './EventActionName.tsx'

// message_sent camel-cases to the key of message.sent's words, yet it is not an action the app words.
test("a customer's action named like a worded one is shown as it was tracked", async () => {
  const screen = await renderWithProviders(<EventActionName action="message_sent" />)

  await expect.element(screen.getByText('message_sent')).toBeInTheDocument()
  await expect.element(screen.getByText('Message accepted')).not.toBeInTheDocument()
})

test('a System event keeps its action on hover', async () => {
  const screen = await renderWithProviders(<EventActionName action="email.opened" />)

  await screen.getByText('Opened an email').hover()

  await expect.element(screen.getByText('email.opened')).toBeInTheDocument()
})

test('an option of a System event names it and shows the action it puts in the field', async () => {
  const screen = await renderWithProviders(<EventActionOption action="message.clicked" />)

  await expect.element(screen.getByText('Clicked a link in a message')).toBeInTheDocument()
  await expect.element(screen.getByText('message.clicked')).toBeInTheDocument()
})
