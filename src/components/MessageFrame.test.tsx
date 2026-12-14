import { expect, test } from 'vitest'

import { renderWithProviders } from '../test/renderWithProviders.tsx'
import { MessageFrame } from './MessageFrame.tsx'

test('the frame of a message is 600 px high, where a browser gives a sandboxed frame no height of its own', async () => {
  const screen = await renderWithProviders(
    <MessageFrame html="<p>Hello there</p>" title="Message" />,
  )

  const frame = screen.getByTitle('Message').element()

  expect(frame.getBoundingClientRect().height).toBe(600)
})
