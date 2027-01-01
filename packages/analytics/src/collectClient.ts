import ky, { HTTPError } from 'ky'

import { getSphericonCollectAPI } from './generated/collect/client.ts'
import type { CollectEventInput } from './generated/collect/models.ts'
import type { TrackerConfig } from './index.ts'

/** What sent the request, for the Instance. Raise the version with any change to what the tracker sends. */
export const LIBRARY = { name: '@sphericon/analytics', version: '2' }

const RETRY_BASE_MS = 1000
const RETRY_MAX_MS = 60_000
// The refusals one Event can bring on its whole batch: a body the contract does not take, or one too large.
const SPLIT_STATUSES = new Set([400, 413])
// Fetch fails a keepalive request that takes the page's keepalive bodies in flight over 64 KiB, and
// it looks like a network failure, which is retried. The batch leaves room for the other requests.
const KEEPALIVE_BATCH_BYTES = 48 * 1024

// A batch the instance cannot take now is resent by ky: after the wait a Retry-After names,
// or a doubling backoff. A final HTTP refusal still settles the batch.
export function collectClient({ baseUrl, collectKey, maskPath }: TrackerConfig) {
  const deliver = ky.create({
    baseUrl: baseUrl || window.location.origin,
    keepalive: true,
    headers: { 'X-Collect-Key': collectKey },
    // The browser would name the page's real address in Referer, where the site's policy lets it.
    ...(maskPath && { referrerPolicy: 'no-referrer' }),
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
  // What the server dates by its age says anew when each attempt leaves.
  const { collectEventsCreate, collectOnsiteFormObservationsCreate } = getSphericonCollectAPI(
    retrying.extend({
      hooks: { beforeRetry: [({ request, options }) => sentNow(request, options.body)] },
    }),
  )
  const { collectIdentifyCreate } = getSphericonCollectAPI(retrying)
  const {
    collectIdentifyCreate: collectIdentifyOnce,
    collectLinkIdentitiesCreate,
    collectTelegramStartLinksCreate,
  } = getSphericonCollectAPI(once)
  return {
    collectEventsCreate,
    collectOnsiteFormObservationsCreate,
    collectIdentifyCreate,
    collectIdentifyOnce,
    collectLinkIdentitiesCreate,
    collectTelegramStartLinksCreate,
  }
}

// The server reads the age of what a request reports against sentAt, so an attempt that waited says when it left.
// The generated client sends its body as JSON text.
function sentNow(request: Request, body: unknown): Request {
  const sent: { sentAt: string } = JSON.parse(String(body))
  return new Request(request, {
    method: 'POST',
    body: JSON.stringify({ ...sent, sentAt: new Date().toISOString() }),
  })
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
  const { batch, keepalive } = nextBatch(queued)
  return submitBatch(client, batch, { signal, keepalive })
}

// A batch refused as a whole is halved until the Event at fault is alone, so it costs no other. A half
// that got no answer ends the pass: the Events of the other wait in the queue with it.
async function submitBatch(
  client: CollectClient,
  batch: CollectEventInput[],
  init: { signal: AbortSignal; keepalive: boolean },
): Promise<CollectEventInput[]> {
  try {
    await client.collectEventsCreate(
      { sentAt: new Date().toISOString(), context: { library: LIBRARY }, events: batch },
      init,
    )
    return batch
  } catch (error) {
    if (!(error instanceof HTTPError)) {
      return []
    }
    if (batch.length > 1 && SPLIT_STATUSES.has(error.response.status)) {
      const middle = Math.ceil(batch.length / 2)
      const first = await submitBatch(client, batch.slice(0, middle), init)
      if (first.length < middle) {
        return first
      }
      return [...first, ...(await submitBatch(client, batch.slice(middle), init))]
    }
    return batch
  }
}
