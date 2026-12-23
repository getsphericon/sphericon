import { Group, Text, ThemeIcon, UnstyledButton } from '@mantine/core'
import type { UnstyledButtonProps } from '@mantine/core'
import {
  IconAlertTriangle,
  IconCircleCheck,
  IconCircleDashed,
  IconCircleMinus,
  IconCircleX,
  IconClock,
  IconInfoCircle,
  IconProgress,
} from '@tabler/icons-react'
import type { ComponentProps, ReactNode } from 'react'

import { DetailsPopover } from './DetailsPopover.tsx'

const TYPES = {
  success: { Icon: IconCircleCheck, color: 'green' },
  info: { Icon: IconInfoCircle, color: 'blue' },
  warning: { Icon: IconAlertTriangle, color: 'orange' },
  error: { Icon: IconCircleX, color: 'red' },
  notStarted: { Icon: IconCircleDashed, color: 'gray' },
  pending: { Icon: IconClock, color: 'gray' },
  inProgress: { Icon: IconProgress, color: 'gray' },
  stopped: { Icon: IconCircleMinus, color: 'gray' },
}

export type StatusType = keyof typeof TYPES

// StatusIndicator is the status of a resource: an icon in the color of its type and a word or two,
// after Cloudscape's component of that name, which keeps badges for labels and categories. The icon
// only repeats what the words say. With `details` the words open them in a popover.
// Which type a state takes is in docs/standards/ui.md, "Status and its details".
export function StatusIndicator({
  type,
  details,
  children,
}: {
  type: StatusType
  details?: readonly ReactNode[]
  children: ReactNode
}) {
  const { Icon, color } = TYPES[type]
  return (
    <Group gap={4} wrap="nowrap">
      <ThemeIcon variant="transparent" size="xs" color={color} aria-hidden>
        <Icon size={16} />
      </ThemeIcon>
      <DetailsPopover details={details}>
        {(trigger) =>
          trigger === null ? (
            <Text span size="sm">
              {children}
            </Text>
          ) : (
            <StatusTrigger {...trigger}>{children}</StatusTrigger>
          )
        }
      </DetailsPopover>
    </Group>
  )
}

// StatusTrigger is the words of a status that open something: underlined with dashes, as Cloudscape
// draws them. StatusIndicator puts it over its `details`; a status that opens something else (a
// modal) takes it as its child.
export function StatusTrigger(props: UnstyledButtonProps & ComponentProps<'button'>) {
  return <UnstyledButton fz="sm" td="underline dashed" {...props} />
}
