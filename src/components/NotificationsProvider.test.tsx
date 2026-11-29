import { useEffect } from 'react'
import { expect, test, vi } from 'vitest'

import { useNotify } from '../hooks/useNotify.ts'
import { renderWithProviders } from '../test/renderWithProviders.tsx'

function ShowsAToast() {
  const notify = useNotify()
  useEffect(() => {
    notify({ message: 'Saved', autoClose: false })
  }, [notify])
  return null
}

test('a toast shown in one render is gone in the next one', async () => {
  const first = await renderWithProviders(<ShowsAToast />)
  await expect.element(first.getByText('Saved')).toBeInTheDocument()
  await first.unmount()

  // The test id, not a label: the i18n lint flags hardcoded text in JSX.
  const second = await renderWithProviders(<div data-testid="next" />)

  await expect.element(second.getByTestId('next')).toBeInTheDocument()
  await expect.element(second.getByText('Saved')).not.toBeInTheDocument()
})

function ShowsActionResults() {
  const notify = useNotify()
  useEffect(() => {
    // Both timers can run: a notification behind another in a collapsed stack is paused.
    notify({ outcome: 'error', position: 'bottom-right', message: 'Save failed' })
    notify({ outcome: 'success', message: 'Saved' })
  }, [notify])
  return null
}

test('an error remains available after a success toast closes', async () => {
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
  try {
    const screen = await renderWithProviders(<ShowsActionResults />)
    await expect.element(screen.getByText('Saved')).toBeVisible()
    await vi.advanceTimersByTimeAsync(5000)
    await expect.element(screen.getByText('Saved')).not.toBeInTheDocument()
    await expect.element(screen.getByText('Save failed')).toBeVisible()
  } finally {
    vi.useRealTimers()
  }
})
