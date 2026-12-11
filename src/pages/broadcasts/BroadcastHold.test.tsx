import { expect, test } from 'vitest'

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
