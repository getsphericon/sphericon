import { Group, Text, ThemeIcon } from '@mantine/core'
import { IconAlertTriangle, IconCheck, IconExclamationMark } from '@tabler/icons-react'
import { useSelector } from '@tanstack/react-form'
import type { AnyFormApi, AnyFormState } from '@tanstack/react-form'
import type { ReactNode } from 'react'

import { shownError } from '../../forms/fieldState.ts'

// A row of the checklist: what it is, what it holds now, and the fields it opens to. `fields` are
// names in `form`, the Broadcast's or Schedule's: an error on one marks the row, and a closed row
// shows it in place of its summary.
export interface ChecklistRow {
  value: string
  label: string
  summary: ReactNode
  done: boolean
  warn?: boolean
  form: AnyFormApi
  fields: string[]
  panel: ReactNode
}

// The first error a row's fields show, by the rule of a bound field (fieldState.ts): once the
// field is touched or a submit was tried.
function rowError(state: AnyFormState, fields: string[]): string | undefined {
  const submitted = state.submissionAttempts > 0
  for (const name of fields) {
    const meta = state.fieldMeta[name]
    const error = meta && shownError(meta, submitted)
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
    icon = <IconExclamationMark size={12} />
  } else if (row.done) {
    color = row.warn ? 'orange' : 'teal'
    icon = row.warn ? <IconAlertTriangle size={12} /> : <IconCheck size={12} />
  }
  return (
    <Group wrap="nowrap" gap="sm">
      <ThemeIcon
        size="sm"
        radius="xl"
        color={color}
        variant={error === undefined ? 'light' : 'filled'}
      >
        {icon}
      </ThemeIcon>
      <Text fw={600} w={70}>
        {row.label}
      </Text>
      <Text size="sm" truncate {...(tone ? { c: tone } : {})}>
        {error ?? row.summary}
      </Text>
    </Group>
  )
}
