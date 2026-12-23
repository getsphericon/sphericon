import { Button, Tooltip } from '@mantine/core'
import type { ButtonProps } from '@mantine/core'
import type { ReactNode, Ref } from 'react'

// The Add of a form's list of rows. At the list's limit it stays in view, looks disabled and gives
// `limitReason` in a tooltip (docs/standards/ui.md, "Disabled actions"): `data-disabled` rather than
// `disabled`, so the tooltip shows on hover and focus. The Tooltip is there under the limit too,
// switched off: put around the button only at the limit, it would mount the button anew, and the
// press that adds the last row would lose the focus.
export function AddRowButton({
  limitReason,
  onAdd,
  children,
  ...button
}: Pick<ButtonProps, 'size' | 'leftSection'> & {
  // The list's Add of useRowRemoval, which takes the focus once no row is left.
  ref: Ref<HTMLButtonElement>
  // Why no row can be added, once the list holds the most its contract takes.
  limitReason?: string | undefined
  onAdd: () => void
  children: ReactNode
}) {
  const full = limitReason !== undefined
  return (
    <Tooltip
      label={limitReason}
      disabled={!full}
      events={{ hover: true, focus: true, touch: true }}
    >
      <Button {...button} variant="default" data-disabled={full} onClick={full ? undefined : onAdd}>
        {children}
      </Button>
    </Tooltip>
  )
}
