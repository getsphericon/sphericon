import { Group, Text, ThemeIcon } from '@mantine/core'
import { IconAlertTriangle, IconCheck, IconExclamationMark } from '@tabler/icons-react'
import { useSelector } from '@tanstack/react-form'
import type { AnyFormApi, AnyFormState } from '@tanstack/react-form'
import type { ReactNode } from 'react'

import { Icon } from '../../components/Icon.tsx'
import { shownError } from '../../forms/fieldState.ts'
import type { ChecklistRowId } from './checklistRows.ts'

// A row of the checklist: what it is, what it holds now, and the fields it opens to. `fields` are
// names in `form`, the Broadcast's or Schedule's, of which the row reads only the state: an error on
// one marks the row, and a closed row shows it in place of its summary.
export interface ChecklistRow {
  value: ChecklistRowId
  label: string
  summary: ReactNode
  done: boolean
  warn?: boolean
  form: Pick<AnyFormApi, 'store'>
  fields: string[]
  panel: ReactNode
}

// The first error a row's fields show, by the rule of a bound field (fieldState.ts).
function rowError(state: AnyFormState, fields: string[]): string | undefined {
  for (const name of fields) {
    const meta = state.fieldMeta[name]
    const error = meta && shownError(meta)
    if (error !== undefined) {
      return error
    }
  }
  return undefined
}

// A row's state at its left (docs/standards/ui.md, "Checklists"): light, so the list does not
// shout; only an error is filled. With an error, the row says it in place of what it holds: a field
// in a closed row is out of sight.
export function CheckRow({ row }: { row: ChecklistRow }) {
  const error = useSelector(row.form.store, (state: AnyFormState) => rowError(state, row.fields))
  let color = 'gray'
  let icon: ReactNode = null
  // What the row holds is dimmed until it is filled in.
  let tone: string | undefined = row.done ? undefined : 'dimmed'
  if (error !== undefined) {
    color = 'red'
    tone = 'red'
    icon = <Icon icon={IconExclamationMark} size={12} />
  } else if (row.done) {
    color = row.warn ? 'orange' : 'teal'
    icon = row.warn ? (
      <Icon icon={IconAlertTriangle} size={12} />
    ) : (
      <Icon icon={IconCheck} size={12} />
    )
  }
  return (
    <Group wrap="nowrap" gap="xs">
      <ThemeIcon
        size="sm"
        radius="xl"
        color={color}
        variant={error === undefined ? 'light' : 'filled'}
      >
        {icon}
      </ThemeIcon>
      <Text size="sm" variant="strong" w={70}>
        {row.label}
      </Text>
      <Text size="sm" truncate {...(tone ? { c: tone } : {})}>
        {error ?? row.summary}
      </Text>
    </Group>
  )
}
