import type { ComponentProps } from 'react'

import { useBoundField } from '../../forms/useBoundField.ts'
import { useRefusals } from '../../forms/useRefusals.ts'
import type { ConditionDraft } from './condition.ts'
import { ConditionBuilder } from './ConditionBuilder.tsx'

// ConditionField is the Condition builder bound to the field of the `form.AppField` it is rendered
// in (ADR 0205), as the Mantine inputs of src/forms/fields.tsx are: the field holds the Condition,
// which the builder shows, each edit is the field's change, and the form's errors of the field and of
// the parts of its value show in the builder, each at the rule it names or else under the builder.
// It tells the field of no blur: focus leaves the builder for the window of a filter, and TanStack
// Form takes a refusal off a field at its blur, so opening the filter to correct it would lose it.
// It is not one of createFormHook's field components, so the query builder loads with the pages
// that edit a Condition, not with every form.
export function ConditionField(
  props: Omit<ComponentProps<typeof ConditionBuilder>, 'value' | 'onChange' | 'errors'>,
) {
  const { field } = useBoundField<ConditionDraft>()
  const errors = useRefusals()
  return (
    <ConditionBuilder
      {...props}
      value={field.state.value}
      onChange={field.handleChange}
      errors={errors}
    />
  )
}
