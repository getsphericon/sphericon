import type * as z from 'zod'

import {
  zSiteScheduleBroadcastInput,
  zSiteUpdateBroadcastInput,
} from '../../generated/site/zod.gen.ts'

// The edit form holds the Broadcast as `/site` reads it (ADR 0203, ADR 0206): its name, its content
// in the shape of its Channel, its Segment (null while its audience is not chosen, ADR 0202) and its
// Integration (null for the Channel's default). The update's schema checks them: it takes the read's
// members the form does not edit, and the server ignores them. A Save sends the values as they are.
export const broadcastSchema = zSiteUpdateBroadcastInput
export type BroadcastValues = z.input<typeof broadcastSchema>

// The shape the parts of the form are typed by (withForm): a blank email draft. The edit page's
// form starts from the read Broadcast.
export const blankBroadcast: BroadcastValues = {
  name: '',
  content: { channel: 'email', subject: '', fromName: '', fromEmail: '', body: '', doc: null },
  segmentId: null,
  integrationId: null,
}

// Schedule's own small form (ADR 0203): the local date and time it sends the draft at, as the
// Workspace's clock reads it (ADR 0206). The revision is the one its review approved, which the page
// adds when it schedules (ADR 0119).
export const scheduleSchema = zSiteScheduleBroadcastInput.omit({ revision: true })
export type ScheduleValues = z.input<typeof scheduleSchema>

// When a draft goes out: right away, or at the time Schedule's form holds.
export type SendMode = 'now' | 'at'
