import { Modal } from '@mantine/core'
import type { ModalProps } from '@mantine/core'
import { useCallback, useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { FormModalContext, useCoversModal } from '../hooks/formModalContext.ts'
import { UnsavedChangesDialog } from './LeaveDialog.tsx'

function useHolds() {
  const [count, setCount] = useState(0)
  const hold = useCallback(() => {
    setCount((held) => held + 1)
    return () => setCount((held) => held - 1)
  }, [])
  return [count > 0, hold] as const
}

// The Modal of a form, or of a part that opens a form's modal over itself (ADR 0372). `onClose` is
// the person's close (the close button, Escape, a click outside and the form's Cancel), and it asks
// first while a SaveForm inside is not at its defaults. A form closes its modal after its write by
// calling its own close, which asks nothing.
export function FormModal({
  opened,
  onClose,
  closeOnEscape = true,
  trapFocus = true,
  children,
  ...props
}: ModalProps) {
  const { t } = useTranslation()
  const [unsaved, holdUnsaved] = useHolds()
  const [covered, holdCovered] = useHolds()
  const [asking, setAsking] = useState(false)
  // A write or a navigation closed the modal under the question.
  if (asking && !opened) {
    setAsking(false)
  }
  useCoversModal(opened)

  const close = useCallback(() => {
    if (unsaved) {
      setAsking(true)
    } else {
      onClose()
    }
  }, [unsaved, onClose])
  const context = useMemo(
    () => ({ close, holdUnsaved, holdCovered }),
    [close, holdUnsaved, holdCovered],
  )

  return (
    <FormModalContext value={context}>
      <Modal
        {...props}
        opened={opened}
        onClose={close}
        closeOnEscape={closeOnEscape && !asking && !covered}
        trapFocus={trapFocus && !asking}
      >
        {children}
      </Modal>
      <UnsavedChangesDialog
        opened={asking}
        message={t(($) => $.leave.message)}
        onStay={() => setAsking(false)}
        onDiscard={() => {
          setAsking(false)
          onClose()
        }}
      />
    </FormModalContext>
  )
}
