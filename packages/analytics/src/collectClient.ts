import ky, { HTTPError } from 'ky'

import { getSphericonCollectAPI } from './generated/collect/client.ts'
import type { TrackerConfig } from './index.ts'

const RETRY_BASE_MS = 1000
const RETRY_MAX_MS = 60_000

// A batch the instance cannot take now is resent by ky: after the wait a Retry-After names,
// or a doubling backoff. A final HTTP refusal still settles the batch.
export function collectClient({ baseUrl, collectKey }: TrackerConfig) {
  const origin = baseUrl || window.location.origin
  const deliver = ky.create({
    keepalive: true,
    headers: { 'X-Collect-Key': collectKey },
  })
  const retrying = deliver.extend({
    retry: {
      limit: Number.MAX_SAFE_INTEGER,
      methods: ['post'],
      statusCodes: [429, ...Array.from({ length: 100 }, (_, index) => 500 + index)],
      retryOnTimeout: true,
      delay: (attempt) => RETRY_BASE_MS * 2 ** (attempt - 1),
      backoffLimit: RETRY_MAX_MS,
    },
  })
  const once = deliver.extend({ retry: 0 })
  const withOrigin = (send: typeof deliver) =>
    getSphericonCollectAPI(async (input, init) =>
      send(typeof input === 'string' ? new URL(input, origin) : input, init),
    )
  const { collectEventsCreate, collectOnsiteFormObservationsCreate } = withOrigin(retrying)
  const { collectIdentifyCreate, collectLinkIdentitiesCreate, collectTelegramStartLinksCreate } =
    withOrigin(once)
  return {
    collectEventsCreate,
    collectOnsiteFormObservationsCreate,
    collectIdentifyCreate,
    collectLinkIdentitiesCreate,
    collectTelegramStartLinksCreate,
  }
}

export type CollectClient = ReturnType<typeof collectClient>

export async function submitEvents(
  client: CollectClient,
  events: Parameters<CollectClient['collectEventsCreate']>[0],
  signal: AbortSignal,
): Promise<boolean> {
  try {
    await client.collectEventsCreate(events, { signal })
    return true
  } catch (error) {
    return error instanceof HTTPError
  }
}
