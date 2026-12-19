import { CatchBoundary } from '@tanstack/react-router'
import { createRoot } from 'react-dom/client'
import { expect, test, vi } from 'vitest'

import { startReporting } from './sentry.ts'

const sentry = vi.hoisted<{ captured: unknown[]; options: unknown[] }>(() => ({
  captured: [],
  options: [],
}))

vi.mock('@sentry/react', () => ({
  init: (options: unknown) => {
    sentry.options.push(options)
  },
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
  const root = createRoot(
    container,
    startReporting({ dsn: 'https://key@o1.ingest.sentry.io/2', spotlight: '' }),
  )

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

// The dev stack's Sentry local server takes the errors of a checkout with no DSN: the SDK sends to
// it alone, and an empty DSN is no target.
test('without a DSN the errors go to the local server alone', () => {
  sentry.options.length = 0

  startReporting({ dsn: '', spotlight: 'http://127.0.0.1:18969/stream' })

  expect(sentry.options).toEqual([{ dsn: undefined, spotlight: 'http://127.0.0.1:18969/stream' }])
})
