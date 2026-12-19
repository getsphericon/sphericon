// The rows of a Broadcast's checklist, every Channel's together: each Channel's form adds its own to
// the name, the audience and the sender.
export const checklistRowIds = ['name', 'to', 'from', 'subject', 'send'] as const
export type ChecklistRowId = (typeof checklistRowIds)[number]
