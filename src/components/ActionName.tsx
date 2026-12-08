import { Group, Stack, Text, Tooltip } from '@mantine/core'
import type { ReactNode } from 'react'

// ActionName shows an action by its label, the words a person reads; an action that has words keeps
// its code on hover, the name the API, the filters and the exports know it by. An action without
// words (its label is the code itself) is shown as the code.
export function ActionName({ action, label }: { action: string; label: string }) {
  if (label === action) {
    return (
      <Text span inherit>
        {action}
      </Text>
    )
  }
  return (
    <Tooltip label={action}>
      <Text span inherit>
        {label}
      </Text>
    </Tooltip>
  )
}

// ActionTitle is an action's first line in a table's cell: its words, or its code as tracked when it
// has none, in the cell's own font either way, so the column reads at one size.
export function ActionTitle({ label }: { label: string }) {
  return (
    <Text span inherit>
      {label}
    </Text>
  )
}

// ActionCell is an action in a table's cell, where actions are read one under another: an action
// with words shows them with its code in a dimmed monospace line under them, an action without words
// its code with `caption` (what kind of action it is) in that line, so every row of the column reads
// the same way and the table shows every action's code without a hover. `children` replaces the
// first line: its ActionTitle wrapped in a link, when the action opens something.
export function ActionCell({
  action,
  label,
  caption,
  children,
}: {
  action: string
  label: string
  caption: string
  children?: ReactNode
}): ReactNode {
  const worded = label !== action
  return (
    <Stack gap={0} align="flex-start">
      {children ?? <ActionTitle label={label} />}
      {worded ? (
        <Text size="xs" c="dimmed" ff="monospace">
          {action}
        </Text>
      ) : (
        <Text size="xs" c="dimmed">
          {caption}
        </Text>
      )}
    </Stack>
  )
}

// ActionOption is a dropdown option of a field whose value is the action's code: the words, then the
// code it puts in the field.
export function ActionOption({ action, label }: { action: string; label: string }) {
  if (label === action) {
    return <Text size="sm">{action}</Text>
  }
  return (
    <Group gap="xs" wrap="nowrap">
      <Text size="sm">{label}</Text>
      <Text size="xs" c="dimmed">
        {action}
      </Text>
    </Group>
  )
}
