import { Checkbox, Input, ScrollArea, Stack } from '@mantine/core'
import type { ReactNode } from 'react'

import { useBoundField } from '../../forms/useBoundField.ts'

// ScopePicker offers api token scopes ("resource:action") grouped by resource: a checkbox per
// resource that selects or clears all its actions, with the actions nested under it. The list
// scrolls on its own, so the form's button stays in view; an error shows under it.
export function ScopePicker<Scope extends string>({
  label,
  options,
  value,
  onChange,
  error,
}: {
  label: string
  options: readonly Scope[]
  value: Scope[]
  onChange: (scopes: Scope[]) => void
  error?: ReactNode
}) {
  const groups = Object.entries(Object.groupBy(options, (scope) => scope.split(':')[0] ?? scope))
  const selected = new Set(value)

  const toggle = (scopes: Scope[], on: boolean) => {
    const next = on ? selected.union(new Set(scopes)) : selected.difference(new Set(scopes))
    // Keep the vocabulary's order, not the order of clicking.
    onChange(options.filter((scope) => next.has(scope)))
  }

  return (
    <Input.Wrapper label={label} error={error}>
      <ScrollArea.Autosize mah={320} mt="xs" type="auto" scrollFade="y">
        <Stack gap="xs">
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
      </ScrollArea.Autosize>
    </Input.Wrapper>
  )
}

// ScopePickerField is the ScopePicker bound to the scopes field of the `form.AppField` it is
// rendered in, as the inputs of src/forms/fields.tsx are: it shows the field's error, a scope the
// server refused among them.
export function ScopePickerField(props: { label: string; options: readonly string[] }) {
  const { field, error } = useBoundField<string[]>()
  return (
    <ScopePicker {...props} value={field.state.value} onChange={field.handleChange} error={error} />
  )
}
