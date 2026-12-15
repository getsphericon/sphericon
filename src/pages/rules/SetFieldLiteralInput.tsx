import { NumberInput, Select, TextInput } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { useBoundField } from '../../forms/useBoundField.ts'
import { CustomFieldType } from '../../generated/site/types.gen.ts'

// The literal of a Set field, an input fit for the type of the Custom field it writes: a number, a
// choice of yes and no, or text (a string, or a date in ISO form). The form holds the value as the
// type reads it (a number, a boolean, a string) and none while it is unset, so the server never
// sees `"42"` for a number; a value of another type than the field's is shown blank.
export function SetFieldLiteralInput({
  type,
  label,
}: {
  type: CustomFieldType | undefined
  label: string
}) {
  const { t } = useTranslation()
  const { field, error } = useBoundField<unknown>()
  const value = field.state.value
  if (type === CustomFieldType.NUMBER) {
    return (
      <NumberInput
        label={label}
        name={field.name}
        value={typeof value === 'number' ? value : ''}
        onChange={(entered) =>
          field.handleChange(typeof entered === 'number' ? entered : undefined)
        }
        onBlur={field.handleBlur}
        error={error}
      />
    )
  }
  if (type === CustomFieldType.BOOL) {
    return (
      <Select
        label={label}
        name={field.name}
        allowDeselect={false}
        data={[
          { value: 'true', label: t(($) => $.rules.setField.literalTrue) },
          { value: 'false', label: t(($) => $.rules.setField.literalFalse) },
        ]}
        value={typeof value === 'boolean' ? String(value) : null}
        onChange={(picked) => field.handleChange(picked === null ? undefined : picked === 'true')}
        onBlur={field.handleBlur}
        error={error}
      />
    )
  }
  return (
    <TextInput
      label={label}
      description={
        type === CustomFieldType.DATETIME
          ? t(($) => $.rules.setField.literalDatetimeHint)
          : undefined
      }
      name={field.name}
      value={typeof value === 'string' ? value : ''}
      onChange={(event) => field.handleChange(event.currentTarget.value)}
      onBlur={field.handleBlur}
      error={error}
    />
  )
}
