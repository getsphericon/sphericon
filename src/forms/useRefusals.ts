import { useSelector } from '@tanstack/react-form'
import { isEqual } from 'es-toolkit'

import { NO_REFUSALS, refusalsAt } from './refusals.ts'
import { useBoundField } from './useBoundField.ts'

// useRefusals is every error of the field of the enclosing `form.AppField` and of the parts of its
// value, each at its path below the field, for a field whose one editor shows the parts of its value
// its own way (the Condition builder, a list of Event matchers). The list keeps its identity until
// an error changes, though the form makes its schema's errors anew on every change. `beside` names
// another field the same editor writes.
export function useRefusals(beside?: string) {
  const { field } = useBoundField<unknown>()
  return useSelector(
    field.form.store,
    ({ fieldMeta }) => [
      ...refusalsAt(fieldMeta, field.name),
      ...(beside === undefined ? NO_REFUSALS : refusalsAt(fieldMeta, beside)),
    ],
    { compare: isEqual },
  )
}
