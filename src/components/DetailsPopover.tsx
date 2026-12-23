import { Popover, Stack, Text } from '@mantine/core'
import { getHotkeyHandler, useDisclosure } from '@mantine/hooks'
import type { KeyboardEvent, ReactElement, ReactNode } from 'react'

export interface DetailsTrigger {
  onClick: () => void
  onKeyDown: (event: KeyboardEvent<HTMLElement>) => void
}

// DetailsPopover opens the details of a short value (a status, a count) from the value itself, by
// click, tap or keyboard. `children` draws the value: as a button with the trigger's handlers, or,
// when there are no details to open, as plain text without a trigger. The rule is "Status and its
// details" in docs/standards/ui.md.
export function DetailsPopover({
  details,
  children,
}: {
  // Each line of the popover, in order; empty or absent lines are dropped.
  details?: readonly ReactNode[] | undefined
  children: (trigger: DetailsTrigger | null) => ReactElement
}) {
  const [opened, { toggle, close }] = useDisclosure(false)
  const lines = (details ?? []).filter((line) => line !== null && line !== undefined && line !== '')
  if (lines.length === 0) {
    return children(null)
  }
  // Mantine closes on Escape only from inside the dropdown; the focus stays on the value, which
  // closes it too.
  return (
    <Popover opened={opened} onDismiss={close} width={320} position="bottom-start">
      <Popover.Target>
        {children({ onClick: toggle, onKeyDown: getHotkeyHandler([['Escape', close]]) })}
      </Popover.Target>
      <Popover.Dropdown>
        <Stack gap={4}>
          {lines.map((line, index) => (
            // oxlint-disable-next-line react/no-array-index-key -- the lines are only read, in their order, and two may be alike
            <Text key={index} size="sm">
              {line}
            </Text>
          ))}
        </Stack>
      </Popover.Dropdown>
    </Popover>
  )
}
