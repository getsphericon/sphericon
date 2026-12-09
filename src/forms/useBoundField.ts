import { useSelector } from '@tanstack/react-form'

import { shownError } from './fieldState.ts'
import { useFieldContext } from './formContext.ts'

// The field of the enclosing `form.AppField` and the error it shows (fieldState.ts), for a bound
// field (fields.tsx and the bound fields of a page). The field is read as the library's examples
// read it (`field.state`), which re-renders on each of its changes.
export function useBoundField<TValue>() {
  const field = useFieldContext<TValue>()
  const attempts = useSelector(field.form.store, (state) => state.submissionAttempts)
  return { field, error: shownError(field.state.meta, attempts) }
}
