import { NumberInput, Radio, Stack, TextInput } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { useBoundField } from '../forms/useBoundField.ts'
import { CustomFieldType } from '../generated/site-orval/models.ts'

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
  if (type === CustomFieldType.number) {
    return (
      <NumberInput
        label={label}
        name={field.name}
        value={typeof value === 'number' ? value : ''}
        onChange={(entered) =>
          field.handleChange(typeof entered === 'number' ? entered : undefined)
        }
        error={error}
      />
    )
  }
  if (type === CustomFieldType.bool) {
    return (
      <Radio.Group
        label={label}
        withBlockChildren
        name={field.name}
        value={typeof value === 'boolean' ? String(value) : null}
        onChange={(picked) => field.handleChange(picked === 'true')}
        error={error}
      >
        <Stack gap="xs">
          <Radio value="true" label={t(($) => $.rules.setField.literalTrue)} />
          <Radio value="false" label={t(($) => $.rules.setField.literalFalse)} />
        </Stack>
      </Radio.Group>
    )
  }
  return (
    <TextInput
      label={label}
      description={
        type === CustomFieldType.datetime
          ? t(($) => $.rules.setField.literalDatetimeHint)
          : undefined
      }
      name={field.name}
      value={typeof value === 'string' ? value : ''}
      onChange={(event) => field.handleChange(event.currentTarget.value)}
      error={error}
    />
  )
}
