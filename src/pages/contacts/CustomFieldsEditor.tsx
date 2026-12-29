import { Divider, NumberInput, Select, SimpleGrid, Stack, Text, TextInput } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { isEqual, omit } from 'es-toolkit'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { numberOrNull } from '../../forms/fieldState.ts'
import { useBoundField } from '../../forms/useBoundField.ts'
import { useRefusals } from '../../forms/useRefusals.ts'
import { CustomFieldType } from '../../generated/site-orval/models.ts'
import type { SiteCustomFieldResource } from '../../generated/site-orval/models.ts'
import { getSiteCustomFieldsListSuspenseQueryOptions } from '../../generated/site-orval/site-custom-fields/site-custom-fields.ts'
import { displayValue } from '../../utils/displayValue.ts'

type Values = Record<string, unknown>

// The Custom fields of a Contact on its edit page, every one the Workspace has, each in the input of
// its type. The form's `customFields` holds only what the person changed, by key, and Save sends it
// as it is (ADR 0415): a value a machine wrote since the page was opened is not put back. `stored` is
// what the read Contact holds; a value typed back to it is no change.
export function CustomFieldsEditor({
  workspaceId,
  stored,
}: {
  workspaceId: string
  stored: Values
}) {
  const { t } = useTranslation()
  const { field } = useBoundField<Values | null | undefined>()
  const refusals = useRefusals()
  const { data: catalogue } = useSuspenseQuery(
    getSiteCustomFieldsListSuspenseQueryOptions(workspaceId),
  )
  const changes = field.state.value ?? {}
  if (catalogue.items.length === 0) {
    return null
  }
  return (
    <Stack>
      <Divider label={t(($) => $.nav.customFields)} labelPosition="left" />
      <Text size="sm" c="dimmed">
        {t(($) => $.contacts.customFieldsMayBeOverwritten)}
      </Text>
      <SimpleGrid cols={{ base: 1, md: 2 }}>
        {catalogue.items.map((definition) => {
          const { key } = definition
          const held = stored[key] ?? null
          return (
            <CustomFieldInput
              key={key}
              definition={definition}
              value={Object.hasOwn(changes, key) ? changes[key] : held}
              onChange={(value) =>
                field.handleChange(
                  isEqual(value, held) ? omit(changes, [key]) : { ...changes, [key]: value },
                )
              }
              error={refusals.find(({ path }) => path === key)?.message}
            />
          )
        })}
      </SimpleGrid>
    </Stack>
  )
}

interface InputProps {
  definition: SiteCustomFieldResource
  value: unknown
  // null is no value: a blank input clears the field.
  onChange: (value: string | number | boolean | null) => void
  error: string | undefined
}

// What `typeof` says of a value a field of the type reads.
const JS_TYPES: Record<CustomFieldType, 'string' | 'number' | 'boolean'> = {
  string: 'string',
  datetime: 'string',
  number: 'number',
  bool: 'boolean',
}

// A value of another type than the field's (left by a retype) is told under the blank input and
// stays until the person gives one.
function CustomFieldInput({ definition: { key, name, type }, value, onChange, error }: InputProps) {
  const { t } = useTranslation()
  const unread = typeof value === JS_TYPES[type] ? undefined : displayValue(value)
  const common = {
    label: name,
    name: `customFields.${key}`,
    error,
    description:
      unread === undefined ? undefined : t(($) => $.contacts.customFieldUnread, { value: unread }),
  }
  if (type === CustomFieldType.number) {
    return (
      <NumberValueInput
        {...common}
        value={typeof value === 'number' ? value : null}
        onChange={onChange}
      />
    )
  }
  if (type === CustomFieldType.bool) {
    return (
      <Select
        {...common}
        data={[
          { value: 'true', label: t(($) => $.rules.setField.literalTrue) },
          { value: 'false', label: t(($) => $.rules.setField.literalFalse) },
        ]}
        value={typeof value === 'boolean' ? String(value) : null}
        onChange={(picked) => onChange(picked === null ? null : picked === 'true')}
        clearable
      />
    )
  }
  return (
    <TextInput
      {...common}
      {...(type === CustomFieldType.datetime &&
        unread === undefined && { description: t(($) => $.rules.setField.literalDatetimeHint) })}
      value={typeof value === 'string' ? value : ''}
      onChange={(event) => {
        const text = event.currentTarget.value
        onChange(text === '' ? null : text)
      }}
    />
  )
}

// The input keeps what is half typed (`-`, `1.`), as NumberField does; the form holds null then.
function NumberValueInput({
  value,
  onChange,
  ...props
}: {
  label: string
  name: string
  description: string | undefined
  error: string | undefined
  value: number | null
  onChange: (value: number | null) => void
}) {
  const [typed, setTyped] = useState<number | string>(value ?? '')
  return (
    <NumberInput
      {...props}
      value={numberOrNull(typed) === value ? typed : (value ?? '')}
      onChange={(entered) => {
        setTyped(entered)
        onChange(numberOrNull(entered))
      }}
    />
  )
}
