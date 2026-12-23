import { Badge } from '@mantine/core'
import type { BadgeProps } from '@mantine/core'
import { IconInfoCircle } from '@tabler/icons-react'
import type { ReactNode } from 'react'

import { DetailsPopover } from './DetailsPopover.tsx'
import { Icon } from './Icon.tsx'

// DetailsBadge is a label or a count in a table cell whose explanation opens in a popover when the
// badge is chosen: which scopes a key has. The cell keeps one word; the details stay one click or
// keypress away, on touch screens too. Without details it is a plain badge. A status is a
// StatusIndicator. The rule is "Status and its details" in docs/standards/ui.md.
export function DetailsBadge({
  details,
  children,
  ...badge
}: Pick<BadgeProps, 'color' | 'variant' | 'size'> & {
  details?: readonly ReactNode[]
  children: ReactNode
}) {
  return (
    <DetailsPopover details={details}>
      {(trigger) =>
        trigger === null ? (
          <Badge {...badge}>{children}</Badge>
        ) : (
          <Badge
            {...badge}
            {...trigger}
            component="button"
            type="button"
            rightSection={<Icon icon={IconInfoCircle} size={12} />}
          >
            {children}
          </Badge>
        )
      }
    </DetailsPopover>
  )
}
