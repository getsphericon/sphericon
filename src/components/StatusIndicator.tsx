import { Group, Text, UnstyledButton } from '@mantine/core'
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

// StatusIndicator is the status of a resource: an icon and a word or two in the color of its type,
// after Cloudscape's component of that name, which keeps badges for labels and categories. The icon
// and the color only repeat what the words say. With `details` the words open them in a popover.
// The words take the size of the text they stand in, a table's for one, up to `sm`. In the light
// scheme they are in the darker shade of the color, since the icon's falls under 4.5:1 as text.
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
  const shade = `var(--mantine-color-${color}-text)`
  return (
    <Group
      gap={6}
      wrap="nowrap"
      fz="min(1em, var(--mantine-font-size-sm))"
      c={`light-dark(var(--mantine-color-${color}-light-color), ${shade})`}
    >
      <Icon size={16} color={shade} aria-hidden />
      <DetailsPopover details={details}>
        {(trigger) =>
          trigger === null ? (
            <Text span inherit>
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
  return <UnstyledButton c="inherit" fz="inherit" td="underline dashed" {...props} />
}
