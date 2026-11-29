import type { QueryClient } from '@tanstack/react-query'
import { sumBy } from 'es-toolkit'
import { vi } from 'vitest'

// The QueryClients rendered by the current test, so the end of a test can wait for what the page
// started on its own: a change finishes after the test's last assertion, and the page then reads
// the data again, which must still be answered by the handlers of that test.
const rendered = new Set<QueryClient>()

export function trackQueryClient(client: QueryClient) {
  rendered.add(client)
}

// readAgain has every rendered page read its shown data again, as it does when the person comes
// back to it: what another window changed meanwhile reaches the page.
export async function readAgain() {
  await Promise.all([...rendered].map(async (client) => client.refetchQueries({ type: 'active' })))
}

function fetching() {
  return [...rendered].flatMap((client) =>
    client
      .getQueryCache()
      .getAll()
      .filter((query) => query.state.fetchStatus === 'fetching'),
  )
}

function mutating() {
  return sumBy([...rendered], (client) => client.isMutating())
}

// idle resolves once the rendered pages run no change and no read: a test awaits it before it checks
// that a late answer changed nothing. A page still busy past the bound fails the test, so that
// check never passes before the answer was handled.
export async function idle() {
  await vi.waitFor(
    () => {
      if (mutating() > 0 || fetching().length > 0) {
        throw new Error('the page is still busy')
      }
    },
    { timeout: 3000, interval: 10 },
  )
}

// settled is the end of a test's wait (src/test/setup.tsx), and stops tracking the test's pages.
// It resolves once every change has finished and every read it set off has too. A read
// already running when the test ended (one a loading-state test leaves pending on purpose) is not
// waited for, and a change that never ends is given up on after a bound.
export async function settled() {
  const left = new Set(fetching())
  try {
    await vi.waitFor(
      () => {
        if (mutating() > 0 || fetching().some((query) => !left.has(query))) {
          throw new Error('the page is still busy')
        }
      },
      { timeout: 3000, interval: 10 },
    )
  } catch {
    // Something is pending on purpose; the unmocked-request check below still applies.
  }
  rendered.clear()
}
