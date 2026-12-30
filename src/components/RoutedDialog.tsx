import { Modal } from '@mantine/core'
import type { ModalProps } from '@mantine/core'
import type { ReactNode } from 'react'

import type { FileRouteTypes } from '#edition/routeTree.gen.ts'

import { useCloseDialog } from '../hooks/useCloseDialog.ts'
import { MissingPermission } from './MissingPermission.tsx'

// The dialog with an address of its own over its list (ADR 0348). `list` is the path it closes to.
// Without `allowed` it says so in place of its body. `pending` refuses closing while a write whose
// answer only the dialog shows is in flight. `sent` says its form is sent, so closing replaces the
// history entry and Back does not return to it. `ownSearch` names the dialog's own search params,
// which closing drops. `returnFocus` gives the focus, on close, back to the link of the list that
// leads here, the row of the record. The body gets `close` for its Cancel and for the
// success of its write.
export function RoutedDialog({
  list,
  title,
  size = 'md',
  allowed = true,
  missingMessage,
  pending = false,
  sent = false,
  ownSearch,
  returnFocus = false,
  children,
}: {
  list: FileRouteTypes['to']
  title: ReactNode
  size?: ModalProps['size']
  allowed?: boolean
  missingMessage?: string | undefined
  pending?: boolean
  sent?: boolean
  ownSearch?: string[]
  returnFocus?: boolean
  children: (close: ReturnType<typeof useCloseDialog>) => ReactNode
}) {
  const close = useCloseDialog(list, { ownSearch, returnFocus })
  return (
    <Modal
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
    </Modal>
  )
}
