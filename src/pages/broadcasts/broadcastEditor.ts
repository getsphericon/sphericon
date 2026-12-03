import * as z from 'zod'

import { based } from '../../editing/editorSession.ts'
import { siteBroadcastsSchedule, siteBroadcastsSend } from '../../generated/site/sdk.gen.ts'
import type { SiteBroadcastResource } from '../../generated/site/types.gen.ts'
import {
  zSiteBroadcastsScheduleBody,
  zSiteUpdateBroadcastInput,
} from '../../generated/site/zod.gen.ts'
import type { ResourceEditOperation } from '../../resources/defineResource.tsx'
import { resourceAsItIs } from '../../resources/resourceFormSchema.ts'
import { localDateTime } from '../../resources/schemaForm.ts'

// The edit form holds the Broadcast as `/site` reads it (ADR 0203): its name, its content in the
// shape of its Channel, its Segment (null while its audience is not chosen, ADR 0202) and its
// Integration (null for the Channel's default). A Save sends them as they are.
const broadcastUpdate = zSiteUpdateBroadcastInput.omit({ revision: true })

export type BroadcastValues = z.input<typeof broadcastUpdate>
export type BroadcastBody = z.output<typeof broadcastUpdate>

export const broadcastSchema = resourceAsItIs(broadcastUpdate)

// Schedule's own input, a small form of its own (ADR 0203): the time it sends the draft at, picked
// in the browser's time zone.
const scheduleBody = zSiteBroadcastsScheduleBody.omit({ revision: true })
export const scheduleSchema = scheduleBody.extend({
  scheduledAt: localDateTime(scheduleBody.shape.scheduledAt),
})

// Send now and Schedule deliver the saved content of a draft: the form holds no unsaved edits.
function deliverable({ resource, dirty }: { resource: SiteBroadcastResource; dirty: boolean }) {
  return resource.status === 'draft' && !dirty
}

// Delivery of the saved draft, serialized with Save by the editor session. Each names the
// revision the editor shows (ADR 0119), so a draft changed since is refused and not sent.
export const broadcastOperations = {
  SEND: {
    request: async ({ subject: { path }, revision }) => {
      const { data } = await siteBroadcastsSend({
        path,
        body: { revision: based(revision) },
        throwOnError: true,
      })
      return data
    },
    available: deliverable,
    texts: (t) => ({
      accepted: t(($) => $.notifications.broadcastSent),
      failedTitle: t(($) => $.alerts.broadcastSendErrorTitle),
    }),
  },
  SCHEDULE: {
    // Its input is the request's body: the time DeliveryBlock schedules at.
    request: async ({ subject: { path }, input, revision }) => {
      const { scheduledAt } = scheduleBody.parse(input)
      const { data } = await siteBroadcastsSchedule({
        path,
        body: { scheduledAt, revision: based(revision) },
        throwOnError: true,
      })
      return data
    },
    available: deliverable,
    texts: (t) => ({
      accepted: t(($) => $.notifications.broadcastScheduled),
      failedTitle: t(($) => $.alerts.broadcastSendErrorTitle),
    }),
  },
} satisfies Record<string, ResourceEditOperation<SiteBroadcastResource, BroadcastValues>>
