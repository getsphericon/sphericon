import { HttpResponse } from 'msw'

import {
  handleSiteBroadcastsGet,
  handleSiteBroadcastsSchedule,
  handleSiteBroadcastsSend,
  handleSiteBroadcastsUpdate,
} from '../../generated/site/msw.gen.ts'
import { siteBroadcastsGet, siteBroadcastsUpdate } from '../../generated/site/sdk.gen.ts'
import type { SiteBroadcastResource } from '../../generated/site/types.gen.ts'
import { zUpdateBroadcastInput } from '../../generated/site/zod.gen.ts'
import { resourceEditorAdapter, withRevision } from '../../resources/resourceEditor.ts'
import { editorSessionRaces, resourceSessionRig } from '../../test/editorSessionRaces.ts'
import { TIMESTAMPS, testId } from '../../test/payloads.ts'
import { problem } from '../../test/problem.ts'
import { requestGate } from '../../test/requestGate.ts'
import { worker } from '../../test/worker.ts'
import { broadcastOperations, broadcastSchema } from './broadcastEditor.ts'

type OperationEvent =
  | { type: 'SEND'; current: string }
  | { type: 'SCHEDULE'; current: string; input: { scheduledAt: string } }

// The Broadcast's editor session, as its edit page assembles it (defineResource).
const adapter = resourceEditorAdapter({
  id: 'broadcastId',
  schema: broadcastSchema,
  update: withRevision(siteBroadcastsUpdate),
  operations: broadcastOperations,
})
const PATH = { workspaceId: 'TestWs01', id: testId(7) }
// A draft email Broadcast, its delivery not started.
const RESOURCE: SiteBroadcastResource = {
  id: testId(7),
  name: 'Launch',
  channel: 'email',
  content: {
    channel: 'email',
    subject: 'Hello',
    fromName: 'Ada',
    fromEmail: 'ada@example.com',
    body: '<p>Hi</p>',
  },
  status: 'draft',
  stats: {
    recipientsTotal: 0,
    sentCount: 0,
    skippedCount: 0,
    skippedByReason: [],
    waitingByCause: [],
    singleZoneCount: null,
    failedCount: 0,
    pendingCount: 0,
    cancelledCount: 0,
    openedCount: 0,
    clickedCount: 0,
    untrackedCount: 0,
    unsubscribedCount: 0,
    deliveredCount: 0,
    undeliveredCount: null,
    bouncedCount: 0,
    complainedCount: 0,
    capturedCount: null,
    deliveryRate: 0,
    openRate: 0,
    clickRate: 0,
    clickToOpenRate: 0,
    unsubscribeRate: 0,
    failureRate: 0,
    revenue: { reportingCurrency: null, orders: 0, amount: 0 },
  },
  revision: 1,
  ...TIMESTAMPS,
}

async function stored() {
  const { data } = await siteBroadcastsGet({ path: PATH, throwOnError: true })
  return data
}

// The server keeps the draft it is sent, trims its name and moves its revision; Send now and
// Schedule start its delivery.
function serve({ refuse }: { refuse: boolean }) {
  const gate = requestGate()
  let server = RESOURCE
  worker.use(
    handleSiteBroadcastsGet(() => HttpResponse.json(server)),
    handleSiteBroadcastsUpdate(async ({ request }) => {
      const { name } = zUpdateBroadcastInput.parse(await request.json())
      await gate.hold()
      if (refuse) {
        return problem(422, 'Refused broadcast')
      }
      server = { ...server, name: (name ?? server.name).trim(), revision: server.revision + 1 }
      return HttpResponse.json(server)
    }),
    handleSiteBroadcastsSend(() => {
      server = { ...server, status: 'sending', revision: server.revision + 1 }
      return HttpResponse.json(server)
    }),
    handleSiteBroadcastsSchedule(() => {
      server = { ...server, status: 'scheduled', revision: server.revision + 1 }
      return HttpResponse.json(server)
    }),
  )
  return gate
}

const { races } = resourceSessionRig(adapter, {
  path: PATH,
  resource: RESOURCE,
  stored,
})

editorSessionRaces(({ refuse }) =>
  races(serve({ refuse }), {
    edit: (content) => ({ ...content, name: `${content.name} (edited)` }),
    operations: (current): OperationEvent[] => [
      { type: 'SEND', current },
      { type: 'SCHEDULE', current, input: { scheduledAt: '2030-05-06T07:08:00Z' } },
    ],
  }),
)
