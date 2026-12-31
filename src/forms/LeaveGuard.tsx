import { useSelector } from '@tanstack/react-form'

import { LeaveDialog } from '../components/LeaveDialog.tsx'
import { useFormContext } from './formContext.ts'

// LeaveGuard is the form's LeaveDialog (`<form.AppForm><form.LeaveGuard …/></form.AppForm>`): it
// asks before the person leaves with changes not saved yet. It reads the form from the context
// of `form.AppForm`, so a page names no `changed` of its own.
//
// `pending` is the Save in flight: it carries the changes, so leaving then loses nothing. `active`
// is false while the form is not on screen (a modal's form while the modal is closed) or has
// nothing left to lose. `onAsk` is called when it asks.
export function LeaveGuard({
  message,
  pending,
  active = true,
  onAsk,
}: {
  message: string
  pending: boolean
  active?: boolean
  onAsk?: () => void
}) {
  const form = useFormContext()
  // isDirty stays once a field changed, even when it is typed back; this follows the values.
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)
  return <LeaveDialog dirty={active && changed && !pending} message={message} onAsk={onAsk} />
}
