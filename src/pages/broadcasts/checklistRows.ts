// The rows of the checklist of a Broadcast and of a Broadcast series, every Channel's together: each
// Channel's form adds its own to the name, the audience and the sender, and a series' its feed and its
// schedule.
export const checklistRowIds = [
  'name',
  'to',
  'from',
  'feed',
  'schedule',
  'subject',
  'send',
] as const
export type ChecklistRowId = (typeof checklistRowIds)[number]
