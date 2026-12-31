import { expect, test } from 'vitest'

import { renderWithProviders } from '../test/renderWithProviders.tsx'
import { ApiErrorAlert } from './ApiErrorAlert.tsx'

test('renders the resolved error message and title', async () => {
  const screen = await renderWithProviders(
    <ApiErrorAlert
      error={{ fields: {}, form: 'Something broke' }}
      title="Oops"
      fallback="fallback"
    />,
  )

  await expect.element(screen.getByText('Oops')).toBeInTheDocument()
  await expect.element(screen.getByText('Something broke')).toBeInTheDocument()
})
