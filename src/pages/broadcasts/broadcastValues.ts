import * as z from 'zod'

import { SiteBroadcastScheduleInput as zSiteBroadcastScheduleInput } from '../../generated/site-orval/forms.ts'
import type {
  SiteUpdateEmailBroadcastInput as zSiteUpdateEmailBroadcastInput,
  SiteUpdateSmsBroadcastInput as zSiteUpdateSmsBroadcastInput,
  SiteUpdateTelegramBroadcastInput as zSiteUpdateTelegramBroadcastInput,
} from '../../generated/site-orval/forms.ts'
import type {
  SiteBroadcastScheduleInput,
  SiteBroadcastsReviewParams,
} from '../../generated/site-orval/models.ts'

// The edit form of every Channel holds its Broadcast as `/ui` reads it (ADR 0203, ADR 0206, ADR
// 0210): its name, its content in the shape of its Channel, its Segment (null while its audience is
// not chosen, ADR 0149) and its Integration (null for the Channel's default). What the Channels'
// updates share are the fields besides the content.
export type BroadcastValues = z.input<
  | typeof zSiteUpdateEmailBroadcastInput
  | typeof zSiteUpdateSmsBroadcastInput
  | typeof zSiteUpdateTelegramBroadcastInput
>

// Schedule's own small form (ADR 0203): the form it sends the draft by, then the local date and time
// as the Workspace's clock reads it (ADR 0206), or the date and the time of day a local time is on
// in each Recipient's zone (ADR 0157). The form holds the fields of both forms flat, so each one is
// a field of its own as the person switches; what it sends is the contract's `schedule` of the form
// chosen, and the contract's own schema checks it. The revision is the one its review approved,
// which the page adds when it schedules (ADR 0119).
export interface ScheduleValues {
  kind: SiteBroadcastScheduleInput['kind']
  at: string
  date: string | null
  time: string
}

// scheduleOf is the contract's schedule of the form chosen: the fields of the other form are left out.
export function scheduleOf(values: ScheduleValues): SiteBroadcastScheduleInput {
  return values.kind === 'moment'
    ? { kind: 'moment', at: values.at }
    : { kind: 'localTime', date: values.date ?? '', time: values.time }
}

// The start the review of a delivery is asked about (ADR 0272), none for Send now: the chosen
// local date and time, and whether it is read in each Recipient's zone (ADR 0157).
export function plannedStartOf(
  schedule: SiteBroadcastScheduleInput | null,
): SiteBroadcastsReviewParams | undefined {
  if (schedule === null) {
    return undefined
  }
  return schedule.kind === 'moment'
    ? { at: schedule.at }
    : { at: `${schedule.date}T${schedule.time}`, kind: 'localTime' }
}

// The contract's schema reads the schedule of the form chosen, so a refusal names its field: `at`,
// `date` or `time`.
export const scheduleSchema = z
  .custom<ScheduleValues>()
  .transform(scheduleOf)
  .pipe(zSiteBroadcastScheduleInput)

// When a draft goes out: right away, or at the time Schedule's form holds.
export type SendMode = 'now' | 'at'
