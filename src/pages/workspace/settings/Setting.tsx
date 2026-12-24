import { ActionIcon, Box, DataList, Group } from '@mantine/core'
import type { ModalProps } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconPencil } from '@tabler/icons-react'
import type { ReactNode } from 'react'

import { FormModal } from '../../../components/FormModal.tsx'
import { Icon } from '../../../components/Icon.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'

// SettingItem is one row of a settings page's DataList (docs/standards/ui.md, "Settings"): the
// setting's label as the term and its value as the definition.
export function SettingItem({ label, children }: { label: string; children: ReactNode }) {
  return (
    <DataList.Item>
      <DataList.ItemLabel>{label}</DataList.ItemLabel>
      <DataList.ItemValue>{children}</DataList.ItemValue>
    </DataList.Item>
  )
}

// Setting is a setting edited in a modal (docs/standards/ui.md, "Settings"): its value, a dash when
// not set, and, for who may change it (`editLabel` given, the pencil's name: "Edit time zone"), a
// pencil beside the value that opens its form in a modal titled for it (`title` when the label does
// not name it all). The form mounts with the modal, so every opening starts from the read, and gets
// the modal's close for its Cancel and its saved write; Mantine gives the focus back to the pencil
// when the modal closes.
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
    <SettingItem label={label}>
      <Group gap="xs" align="flex-start" wrap="nowrap">
        <Box miw={0}>{value === null || value === undefined || value === '' ? '-' : value}</Box>
        {editLabel === undefined ? null : (
          // 20px is the line height of sm text (14px × 1.45): the pencil's center is the center of
          // the value's first line. A named size is off it (sm is 22px) and shows the pencil low.
          <ActionIcon variant="subtle" color="gray" size={20} aria-label={editLabel} onClick={open}>
            <Icon icon={IconPencil} />
          </ActionIcon>
        )}
      </Group>
      {editLabel === undefined ? null : (
        <FormModal opened={opened} onClose={close} title={title ?? label} size={size ?? 'md'}>
          {opened && (
            <QueryBoundary fallback={<BlockSkeleton />} errorTitle={errorTitle}>
              {renderForm(close)}
            </QueryBoundary>
          )}
        </FormModal>
      )}
    </SettingItem>
  )
}
