import type { ModalProps } from '@mantine/core'
import type { ReactNode } from 'react'

import { useCloseDialog } from '../hooks/useCloseDialog.ts'
import type { FileRouteTypes } from '../routeTree.gen.ts'
import { FormModal } from './FormModal.tsx'
import { MissingPermission } from './MissingPermission.tsx'

// The dialog with an address of its own over its list (ADR 0348). `list` is the path it closes to.
// Without `allowed` it says so in place of its body. `pending` refuses closing while a write whose
// answer only the dialog shows is in flight. `sent` says its form is sent, so closing replaces the
// history entry and Back does not return to it. The body gets `close` for its Cancel and for the
// success of its write.
export function RoutedDialog({
  list,
  title,
  size = 'md',
  allowed = true,
  missingMessage,
  pending = false,
  sent = false,
  children,
}: {
  list: FileRouteTypes['to']
  title: ReactNode
  size?: ModalProps['size']
  allowed?: boolean
  missingMessage?: string | undefined
  pending?: boolean
  sent?: boolean
  children: (close: ReturnType<typeof useCloseDialog>) => ReactNode
}) {
  const close = useCloseDialog(list)
  return (
    <FormModal
      opened
      size={size}
      title={title}
      // Not `onClose={close}`: the close button would pass its event as the options.
      onClose={() => close({ replace: sent })}
      closeOnEscape={!pending}
      closeOnClickOutside={!pending}
      withCloseButton={!pending}
    >
      {allowed ? children(close) : <MissingPermission message={missingMessage} />}
    </FormModal>
  )
}
