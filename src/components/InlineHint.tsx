import { Group, Text, ThemeIcon } from '@mantine/core'
import { IconInfoCircle } from '@tabler/icons-react'
import type { ReactNode } from 'react'

import { Icon } from './Icon.tsx'

// InlineHint is a quiet note next to the one control it is about (docs/standards/ui.md, "Disabled
// actions"): why it is off and the next step, or what to know about it, where an Alert would shout.
// A Switch or a Checkbox names it in its `aria-describedby` by `id`, so a screen reader reads it with
// the control; a Mantine text input sets that attribute from its own description and error only.
export function InlineHint({ id, children }: { id?: string; children: ReactNode }) {
  return (
    <Group id={id} gap={6} align="flex-start" wrap="nowrap">
      {/* 20px is the line height of sm text: the icon's center is the center of the first line. */}
      <ThemeIcon variant="transparent" c="dimmed" size={20} aria-hidden>
        <Icon icon={IconInfoCircle} />
      </ThemeIcon>
      <Text size="sm" c="dimmed">
        {children}
      </Text>
    </Group>
  )
}
