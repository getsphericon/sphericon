import { Fieldset, Group, Stack, TextInput } from '@mantine/core'
import { useRef } from 'react'

import { useBoundField } from '../../forms/useBoundField.ts'
import { channelTags, insertTag } from '../../utils/mergeTags.ts'
import type { BoundTags } from '../../utils/mergeTags.ts'
import { MergeTagMenu } from '../MergeTagMenu.tsx'

// A field of one Liquid expression of a WhatsApp message, with the merge-tag picker over it, which
// inserts at the field's cursor. It is rendered inside the field's `AppField`.
export function TaggedInput({
  label,
  description,
  problem,
  bound,
}: {
  label: string
  // What the author should know about this value, under the field's label.
  description?: string | undefined
  // Why the value as written cannot be sent, shown while the field has no error of its own.
  problem?: string | undefined
  bound: BoundTags
}) {
  const { field, error } = useBoundField<string>()
  const input = useRef<HTMLInputElement>(null)
  return (
    <Fieldset variant="unstyled" aria-label={label}>
      <Stack gap={4}>
        <TextInput
          ref={input}
          label={label}
          description={description}
          name={field.name}
          value={field.state.value}
          onChange={(event) => field.handleChange(event.currentTarget.value)}
          error={error ?? problem}
        />
        <Group justify="flex-end">
          <MergeTagMenu
            tags={channelTags('whatsapp', bound)}
            sources={bound.sources}
            size="compact-sm"
            onInsert={(tag) => field.handleChange(insertTag(field.state.value, input.current, tag))}
          />
        </Group>
      </Stack>
    </Fieldset>
  )
}
