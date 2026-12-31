import { Button, Group, Modal, Text } from '@mantine/core'
import { useBlocker } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

// LeaveDialog asks before the person leaves a page that holds changes not saved yet: a link, Back
// or a closed tab. `message` names what would be lost, and `onAsk` is called when it asks.
export function LeaveDialog({
  dirty,
  message,
  onAsk,
}: {
  dirty: boolean
  message: string
  onAsk?: (() => void) | undefined
}) {
  const blocker = useBlocker({
    shouldBlockFn: () => {
      if (dirty) {
        onAsk?.()
      }
      return dirty
    },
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
