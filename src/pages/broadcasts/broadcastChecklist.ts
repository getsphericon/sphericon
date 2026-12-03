import { createContext, useContext } from 'react'
import type * as z from 'zod'

import type { SchemaForm } from '../../resources/schemaForm.ts'
import type { scheduleSchema } from './broadcastEditor.ts'

// When a draft goes out: right away, or at the time Schedule's form holds.
export type SendMode = 'now' | 'at'

// Schedule's own form (ADR 0203): the time it sends the draft at.
export type ScheduleForm = SchemaForm<
  z.input<typeof scheduleSchema>,
  z.output<typeof scheduleSchema>
>

// What the edit page's checklist and its row of actions share. The checklist is the form's; the
// actions are under it, outside the form, so the Send row's mode and time and which row is open
// live here.
export interface BroadcastChecklist {
  open: string | null
  setOpen: (row: string | null) => void
  mode: SendMode
  setMode: (mode: SendMode) => void
  schedule: ScheduleForm
  // Counts the submits refused, by Save's, Schedule's or the review's errors: each opens the row of
  // the first error and focuses its field (docs/standards/ui.md, "Forms and validation").
  refused: number
  refuse: () => void
}

// The edit form's id, which Save in the row of actions under it submits.
export const BROADCAST_FORM_ID = 'broadcast-form'

export const BroadcastChecklistContext = createContext<BroadcastChecklist | null>(null)

export function useBroadcastChecklist(): BroadcastChecklist {
  const checklist = useContext(BroadcastChecklistContext)
  if (!checklist) {
    throw new Error('The Broadcast editor is rendered inside BroadcastEditPage')
  }
  return checklist
}
