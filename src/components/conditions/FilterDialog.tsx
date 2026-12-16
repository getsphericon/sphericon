import { Button, Group, Modal, Stack } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconFilter } from '@tabler/icons-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { ErrorLine } from './ErrorLine.tsx'

interface FilterDialogProps {
  buttonLabel: string
  title: string
  error: string | undefined
  children: ReactNode
}

export function FilterDialog({ buttonLabel, title, error, children }: FilterDialogProps) {
  const { t } = useTranslation()
  const [opened, { open, close }] = useDisclosure(false)
  return (
    <Stack gap={0}>
      <Button variant="subtle" leftSection={<IconFilter size={16} />} onClick={open}>
        {buttonLabel}
      </Button>
      {opened ? null : <ErrorLine message={error} />}
      <Modal opened={opened} onClose={close} size="xl" title={title}>
        <Stack>
          {children}
          <Group justify="flex-end">
            <Button onClick={close}>{t(($) => $.segments.lineFilterDone)}</Button>
          </Group>
        </Stack>
      </Modal>
    </Stack>
  )
}
