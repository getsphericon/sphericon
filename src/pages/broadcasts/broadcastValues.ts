import type * as z from 'zod'

import type {
  zSiteUpdateEmailBroadcastInput,
  zSiteUpdateSmsBroadcastInput,
  zSiteUpdateTelegramBroadcastInput,
} from '../../generated/site/zod.gen.ts'
import { zSiteScheduleBroadcastInput } from '../../generated/site/zod.gen.ts'

// The edit form of every Channel holds its Broadcast as `/site` reads it (ADR 0203, ADR 0206, ADR
// 0210): its name, its content in the shape of its Channel, its Segment (null while its audience is
// not chosen, ADR 0202) and its Integration (null for the Channel's default). What the Channels'
// updates share are the fields besides the content.
export type BroadcastValues = z.input<
  | typeof zSiteUpdateEmailBroadcastInput
  | typeof zSiteUpdateSmsBroadcastInput
  | typeof zSiteUpdateTelegramBroadcastInput
>

// Schedule's own small form (ADR 0203): the local date and time it sends the draft at, as the
// Workspace's clock reads it (ADR 0206). The revision is the one its review approved, which the page
// adds when it schedules (ADR 0119).
export const scheduleSchema = zSiteScheduleBroadcastInput.omit({ revision: true })
export type ScheduleValues = z.input<typeof scheduleSchema>

// When a draft goes out: right away, or at the time Schedule's form holds.
export type SendMode = 'now' | 'at'
