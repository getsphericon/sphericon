import { ActionIcon, Box, Button, Fieldset, Group, Modal, Text } from '@mantine/core'
import type { ModalProps } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconPencil } from '@tabler/icons-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'

// A value as the page shows it: text in `sm` text, a value not set a dash, and a node (lines of
// text) as the caller drew it.
function shownValue(value: ReactNode): ReactNode {
  if (value === null || value === undefined || value === '') {
    return <Text size="sm">{'—'}</Text>
  }
  if (typeof value === 'string' || typeof value === 'number') {
    return <Text size="sm">{value}</Text>
  }
  return value
}

// Setting is one setting of a settings page (docs/standards/ui.md, "Settings"): its label over its
// value, and, for who may change it (`editLabel` given, the pencil's name: "Edit time zone"), a
// pencil beside the value that opens its form in a modal titled for it (`title` when the label does
// not name it all). The form mounts with the modal, so every opening starts from the read, and gets
// the modal's close for its Cancel and its saved write; Mantine gives the focus back to the pencil
// when the modal closes. The label is the legend of a fieldset, which names the setting's group.
export function Setting({
  label,
  value,
  editLabel,
  title,
  size,
  errorTitle,
  renderForm,
}: {
  label: string
  value: ReactNode
  editLabel?: string | undefined
  title?: string
  size?: ModalProps['size']
  errorTitle: string
  renderForm: (close: () => void) => ReactNode
}) {
  const [opened, { open, close }] = useDisclosure(false)

  return (
    <Fieldset
      variant="unstyled"
      legend={
        <Text component="span" size="xs" c="dimmed">
          {label}
        </Text>
      }
    >
      <Group gap="xs" align="flex-start" wrap="nowrap">
        <Box miw={0}>{shownValue(value)}</Box>
        {editLabel === undefined ? null : (
          <ActionIcon variant="subtle" color="gray" aria-label={editLabel} onClick={open}>
            <IconPencil size={16} aria-hidden />
          </ActionIcon>
        )}
      </Group>
      {editLabel === undefined ? null : (
        <Modal opened={opened} onClose={close} title={title ?? label} size={size ?? 'md'}>
          {opened && (
            <QueryBoundary fallback={<BlockSkeleton />} errorTitle={errorTitle}>
              {renderForm(close)}
            </QueryBoundary>
          )}
        </Modal>
      )}
    </Fieldset>
  )
}

// SettingActions ends a setting's form: Cancel, which closes the modal and drops the edit, and the
// filled Save that submits it.
export function SettingActions({ onCancel, pending }: { onCancel: () => void; pending: boolean }) {
  const { t } = useTranslation()
  return (
    <Group justify="flex-end">
      <Button variant="default" onClick={onCancel}>
        {t(($) => $.actions.cancel)}
      </Button>
      <Button type="submit" loading={pending}>
        {t(($) => $.actions.save)}
      </Button>
    </Group>
  )
}
