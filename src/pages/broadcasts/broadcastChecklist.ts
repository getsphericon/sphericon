import { createContext, useContext } from 'react'

// When a draft goes out: right away, or at a time the author picks (a `datetime-local` value).
// It is no field of the Broadcast but the input of Send now or Schedule.
export interface SendTime {
  mode: 'now' | 'at'
  at: string
}

// What the edit page's checklist and its row of actions share. The checklist is the form's; the
// actions are under it, outside the form, so the Send row's time and which row is open live here:
// Schedule with no time opens the Send row and shows its error, and a Send whose Save the form
// refuses opens the row of its first error.
export interface BroadcastChecklist {
  open: string | null
  setOpen: (row: string | null) => void
  time: SendTime
  setTime: (time: SendTime) => void
  timeMissing: boolean
  setTimeMissing: (missing: boolean) => void
  // Counts the submits the form refused, by Save or by Send: each opens the row of the first error.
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
