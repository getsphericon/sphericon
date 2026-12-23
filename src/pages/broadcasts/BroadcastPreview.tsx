import { Button, Modal, Stack, Text } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconEye } from '@tabler/icons-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { Icon } from '../../components/Icon.tsx'

// A Broadcast past its draft is not edited, so its page shows what it sends where a draft's has
// Edit (docs/standards/ui.md, "Page header"): the Channel's message (`children`), and under it, on a
// Channel whose message keeps its merge tags as written, a line that says so.
export function BroadcastPreviewButton({
  mergeTags,
  children,
}: {
  mergeTags: boolean
  children: ReactNode
}) {
  const { t } = useTranslation()
  const [opened, { open, close }] = useDisclosure(false)
  return (
    <>
      <Button variant="default" leftSection={<Icon icon={IconEye} />} onClick={open}>
        {t(($) => $.broadcastPreview.action)}
      </Button>
      <Modal opened={opened} onClose={close} size="xl" title={t(($) => $.broadcastPreview.title)}>
        <Stack gap="xs">
          {children}
          {mergeTags ? (
            <Text size="sm" c="dimmed">
              {t(($) => $.broadcastPreview.mergeTags)}
            </Text>
          ) : null}
        </Stack>
      </Modal>
    </>
  )
}
