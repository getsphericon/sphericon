import { Checkbox, Input, ScrollArea, Stack, Text, TextInput } from '@mantine/core'
import { IconSearch } from '@tabler/icons-react'
import { useState } from 'react'
import type { FocusEventHandler, ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { blurOf } from '../../forms/fieldState.ts'
import { useBoundField } from '../../forms/useBoundField.ts'

// ScopePicker offers api token scopes ("resource:action") grouped by resource: a checkbox per
// resource that selects or clears all its actions, with the actions nested under it. A filter above
// the list keeps the scopes whose "resource:action" holds the text typed, and a resource's checkbox
// then selects or clears the actions shown; the scopes picked stay picked while hidden. The list
// scrolls on its own, so the form's button stays in view, and keeps its height while the filter
// narrows it, so the form under it does not move as one types; an error shows under it.
export function ScopePicker<Scope extends string>({
  label,
  options,
  value,
  onChange,
  error,
  onBlur,
}: {
  label: string
  options: readonly Scope[]
  value: Scope[]
  onChange: (scopes: Scope[]) => void
  onBlur?: FocusEventHandler
  error?: ReactNode
}) {
  const { t } = useTranslation()
  const [query, setQuery] = useState('')
  const needle = query.trim().toLowerCase()
  const shown = options.filter((scope) => scope.includes(needle))
  const groups = Object.entries(Object.groupBy(shown, (scope) => scope.split(':')[0] ?? scope))
  const selected = new Set(value)

  const toggle = (scopes: Scope[], on: boolean) => {
    const next = on ? selected.union(new Set(scopes)) : selected.difference(new Set(scopes))
    // Keep the vocabulary's order, not the order of clicking.
    onChange(options.filter((scope) => next.has(scope)))
  }

  return (
    <Input.Wrapper label={label} error={error} onBlur={onBlur}>
      <TextInput
        mt="xs"
        aria-label={t(($) => $.settings.scopePicker.filter)}
        placeholder={t(($) => $.settings.scopePicker.filter)}
        leftSection={<IconSearch size={16} />}
        value={query}
        onChange={(event) => setQuery(event.currentTarget.value)}
        rightSection={query ? <Input.ClearButton onClick={() => setQuery('')} /> : undefined}
        rightSectionPointerEvents="auto"
      />
      <ScrollArea h={320} mt="xs" type="auto" scrollFade="y">
        <Stack gap="xs">
          {groups.length === 0 ? (
            <Text size="sm" c="dimmed">
              {t(($) => $.settings.scopePicker.noMatch)}
            </Text>
          ) : null}
          {groups.map(([resource, scopes = []]) => {
            const count = scopes.filter((scope) => selected.has(scope)).length
            return (
              <Stack key={resource} gap={4}>
                <Checkbox
                  label={resource}
                  size="sm"
                  fw={500}
                  checked={count === scopes.length}
                  indeterminate={count > 0 && count < scopes.length}
                  onChange={(event) => toggle(scopes, event.currentTarget.checked)}
                />
                <Stack gap={4} ml="xl">
                  {scopes.map((scope) => (
                    <Checkbox
                      key={scope}
                      label={scope.slice(resource.length + 1)}
                      size="sm"
                      checked={selected.has(scope)}
                      onChange={(event) => toggle([scope], event.currentTarget.checked)}
                    />
                  ))}
                </Stack>
              </Stack>
            )
          })}
        </Stack>
      </ScrollArea>
    </Input.Wrapper>
  )
}

// ScopePickerField is the ScopePicker bound to the scopes field of the `form.AppField` it is
// rendered in, as the inputs of src/forms/fields.tsx are: it shows the field's error, a scope the
// server refused among them.
export function ScopePickerField(props: { label: string; options: readonly string[] }) {
  const { field, error } = useBoundField<string[]>()
  return (
    <ScopePicker
      {...props}
      onBlur={blurOf(field)}
      value={field.state.value}
      onChange={field.handleChange}
      error={error}
    />
  )
}
