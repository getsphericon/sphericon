import type { QueryClient } from '@tanstack/react-query'
import type { AnyRouter, RouterHistory } from '@tanstack/react-router'
import { expect } from 'vitest'

import type { requestGate } from './requestGate.ts'

// The person leaves for /elsewhere while the gated write is pending, and the write then succeeds.
// The test asserts they are still there.
export async function leaveBeforeAnswer({
  gate,
  router,
  queryClient,
}: {
  gate: ReturnType<typeof requestGate>
  router: AnyRouter
  queryClient: QueryClient
}) {
  await gate.received
  const history: RouterHistory = router.history
  history.push('/elsewhere')
  await expect.poll(() => router.state.location.pathname).toBe('/elsewhere')
  gate.release()
  await expect.poll(() => queryClient.isMutating()).toBe(0)
}
