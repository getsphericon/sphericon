import { Button, Group, Modal, Stack } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconFilter } from '@tabler/icons-react'
import { useId } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { Icon } from '../Icon.tsx'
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
  const errorId = useId()
  // The filter's error is behind its button until the filter is opened; the button names it, as an
  // input names its own.
  const shown = opened ? undefined : error
  return (
    <Stack gap={0}>
      <Button
        size="compact-sm"
        variant="subtle"
        leftSection={<Icon icon={IconFilter} />}
        aria-describedby={shown === undefined ? undefined : errorId}
        onClick={open}
      >
        {buttonLabel}
      </Button>
      <ErrorLine id={errorId} message={shown} />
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
