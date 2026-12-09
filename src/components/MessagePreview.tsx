import { Box, Button, Modal } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconEye } from '@tabler/icons-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { PHONE_WIDTH } from '../utils/messageWidth.ts'

// The Preview of a message an SMS or a Telegram editor holds, unsaved, as the sample Contact would
// read it on a phone: a button of the editor's row of actions, as email's Preview is
// (EmailPreview), that opens it in a modal. The Channel draws the message (`children`); the modal
// mounts it only while it is open.
export function MessagePreview({ children }: { children: ReactNode }) {
  const { t } = useTranslation()
  const [opened, { open, close }] = useDisclosure(false)
  return (
    <>
      <Button
        size="compact-sm"
        variant="default"
        leftSection={<IconEye size={14} />}
        onClick={open}
      >
        {t(($) => $.messageEditor.previewButton)}
      </Button>
      <Modal opened={opened} onClose={close} title={t(($) => $.messageEditor.previewTitle)}>
        <Box maw={PHONE_WIDTH} mx="auto">
          {children}
        </Box>
      </Modal>
    </>
  )
}
