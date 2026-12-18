import { CatchBoundary } from '@tanstack/react-router'
import { createRoot } from 'react-dom/client'
import { expect, test, vi } from 'vitest'

import { startReporting } from './sentry.ts'

const sentry = vi.hoisted<{ captured: unknown[] }>(() => ({ captured: [] }))

vi.mock('@sentry/react', () => ({
  init: () => undefined,
  reactErrorHandler: () => (error: unknown) => {
    sentry.captured.push(error)
  },
}))

function Broken(): never {
  throw new Error('render failed')
}

// A render error a boundary catches never reaches window.onerror: only the root's
// onCaughtError sees it, and TanStack Router wraps every route in such a boundary.
test('a render error caught by a route boundary is reported through the root options', async () => {
  const container = document.createElement('div')
  document.body.append(container)
  const root = createRoot(container, startReporting('https://key@o1.ingest.sentry.io/2'))

  root.render(
    <CatchBoundary getResetKey={() => 'key'} errorComponent={() => 'fallback'}>
      <Broken />
    </CatchBoundary>,
  )

  await expect.poll(() => container.textContent).toBe('fallback')
  expect(sentry.captured).toEqual([new Error('render failed')])

  root.unmount()
  container.remove()
})
