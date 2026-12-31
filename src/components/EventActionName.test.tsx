import { expect, test } from 'vitest'

import { renderWithProviders } from '../test/renderWithProviders.tsx'
import { EventActionName } from './EventActionName.tsx'

// message_sent camel-cases to the key of message.sent's words, yet it is not an action the app words.
test("a customer's action named like a worded one is shown as it was tracked", async () => {
  const screen = await renderWithProviders(<EventActionName action="message_sent" />)

  await expect.element(screen.getByText('message_sent')).toBeInTheDocument()
  await expect.element(screen.getByText('Message accepted')).not.toBeInTheDocument()
})
