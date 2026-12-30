import { Button, Tooltip } from '@mantine/core'
import type { ComponentProps } from 'react'

import { Icon } from './Icon.tsx'

// An action of a selection's bar that the ticked rows do not allow: it looks disabled and says when it is available,
// on hover and focus (docs/standards/ui.md, "Disabled actions").
export function UnavailableAction({
  icon,
  label,
  reason,
}: {
  icon: ComponentProps<typeof Icon>['icon']
  label: string
  reason: string
}) {
  return (
    <Tooltip label={reason} events={{ hover: true, focus: true, touch: true }}>
      <Button
        variant="default"
        size="compact-sm"
        leftSection={<Icon icon={icon} />}
        data-disabled
        aria-disabled
        onClick={(event) => event.preventDefault()}
      >
        {label}
      </Button>
    </Tooltip>
  )
}
