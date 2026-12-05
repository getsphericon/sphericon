import { useSelector } from '@tanstack/react-form'

import { shownError } from './fieldState.ts'
import { useFieldContext } from './formContext.ts'

// The field of the enclosing `form.AppField` and the error it shows (fieldState.ts), for a bound
// field (fields.tsx and the bound fields of a page). The field is read as the library's examples
// read it (`field.state`), which re-renders on each of its changes; whether a submit was tried is
// the form's, read from its store by a selector, since a component that reads `form.state` alone is
// not re-rendered by it.
export function useBoundField<TValue>() {
  const field = useFieldContext<TValue>()
  const submitted = useSelector(field.form.store, (state) => state.submissionAttempts > 0)
  return { field, error: shownError(field.state.meta, submitted) }
}
