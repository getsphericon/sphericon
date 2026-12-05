import type { ComponentProps } from 'react'

import { useFieldContext } from '../../forms/formContext.ts'
import type { ConditionDraft } from './condition.ts'
import { ConditionBuilder } from './ConditionBuilder.tsx'

// ConditionField is the Condition builder bound to the field of the `form.AppField` it is rendered
// in (ADR 0205), as the Mantine inputs of src/forms/fields.tsx are: the field holds the Condition,
// which the builder shows, and each edit is the field's change. It is not one of createFormHook's
// field components, so the query builder loads with the pages that edit a Condition, not with
// every form.
export function ConditionField(
  props: Omit<ComponentProps<typeof ConditionBuilder>, 'value' | 'onChange'>,
) {
  const field = useFieldContext<ConditionDraft>()
  return <ConditionBuilder {...props} value={field.state.value} onChange={field.handleChange} />
}
