import ky, { HTTPError } from 'ky'

import { getSphericonCollectAPI } from './generated/collect/client.ts'
import type { CollectEventInput } from './generated/collect/models.ts'
import type { TrackerConfig } from './index.ts'

const RETRY_BASE_MS = 1000
const RETRY_MAX_MS = 60_000
// Fetch fails a keepalive request that takes the page's keepalive bodies in flight over 64 KiB, and
// it looks like a network failure, which is retried. The batch leaves room for the other requests.
const KEEPALIVE_BATCH_BYTES = 48 * 1024

// A batch the instance cannot take now is resent by ky: after the wait a Retry-After names,
// or a doubling backoff. A final HTTP refusal still settles the batch.
export function collectClient({ baseUrl, collectKey }: TrackerConfig) {
  const deliver = ky.create({
    baseUrl: baseUrl || window.location.origin,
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
  const { collectEventsCreate, collectOnsiteFormObservationsCreate } =
    getSphericonCollectAPI(retrying)
  const { collectIdentifyCreate, collectLinkIdentitiesCreate, collectTelegramStartLinksCreate } =
    getSphericonCollectAPI(once)
  return {
    collectEventsCreate,
    collectOnsiteFormObservationsCreate,
    collectIdentifyCreate,
    collectLinkIdentitiesCreate,
    collectTelegramStartLinksCreate,
  }
}

export type CollectClient = ReturnType<typeof collectClient>

// nextBatch takes the oldest Events that fit one keepalive request. An Event too large for one goes
// alone and without keepalive: it cannot outlive the page, but it no longer holds up the rest.
function nextBatch(events: CollectEventInput[]): {
  batch: CollectEventInput[]
  keepalive: boolean
} {
  const encoder = new TextEncoder()
  let bytes = 0
  const over = events.findIndex((event) => {
    bytes += encoder.encode(JSON.stringify(event)).length + 1
    return bytes > KEEPALIVE_BATCH_BYTES
  })
  if (over === 0) {
    return { batch: events.slice(0, 1), keepalive: false }
  }
  return { batch: over === -1 ? events : events.slice(0, over), keepalive: true }
}

/**
 * Sends the oldest of the queued Events and returns the ones the collector settled: accepted, or
 * refused for good. Without an HTTP answer it settled none.
 */
export async function submitEvents(
  client: CollectClient,
  queued: CollectEventInput[],
  signal: AbortSignal,
): Promise<CollectEventInput[]> {
  let batch: CollectEventInput[] = []
  try {
    const next = nextBatch(queued)
    batch = next.batch
    await client.collectEventsCreate({ events: batch }, { signal, keepalive: next.keepalive })
    return batch
  } catch (error) {
    return error instanceof HTTPError ? batch : []
  }
}
