import { Button, Group, Modal, Text } from '@mantine/core'
import { useBlocker } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { useCoversModal } from '../hooks/formModalContext.ts'

// LeaveDialog asks before the person leaves a page that holds changes not saved yet: a link, Back
// or a closed tab. `message` names what would be lost.
export function LeaveDialog({ dirty, message }: { dirty: boolean; message: string }) {
  const blocker = useBlocker({
    shouldBlockFn: () => dirty,
    enableBeforeUnload: dirty,
    withResolver: true,
  })

  return (
    <UnsavedChangesDialog
      opened={blocker.status === 'blocked'}
      message={message}
      onStay={() => blocker.reset?.()}
      onDiscard={() => blocker.proceed?.()}
    />
  )
}

export function UnsavedChangesDialog({
  opened,
  message,
  onStay,
  onDiscard,
}: {
  opened: boolean
  message: string
  onStay: () => void
  onDiscard: () => void
}) {
  const { t } = useTranslation()
  useCoversModal(opened)
  return (
    <Modal opened={opened} onClose={onStay} title={t(($) => $.leave.title)}>
      <Text mb="md">{message}</Text>
      <Group justify="flex-end">
        <Button variant="default" onClick={onStay} data-autofocus>
          {t(($) => $.leave.stay)}
        </Button>
        <Button onClick={onDiscard}>{t(($) => $.leave.discard)}</Button>
      </Group>
    </Modal>
  )
}
