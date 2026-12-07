import { Button, Modal, Stack } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useTranslation } from 'react-i18next'

import { MessageEditor } from '../../components/MessageEditor.tsx'
import type { EditorDocument } from '../../generated/site/types.gen.ts'
import { useUploadGuard } from '../../hooks/useUploadGuard.ts'
import type { BoundTags } from '../../utils/mergeTags.ts'

// The side panel is narrow, so an email step's message is edited in a dialog opened from it. An
// edit writes the step's document, from which the server renders its body.
export function MessageControl({
  doc,
  bound,
  onChange,
}: {
  doc: EditorDocument | null
  // What the message binds beyond the Contact's: the Events its Enrollment began on and awaited.
  bound: BoundTags
  onChange: (doc: EditorDocument) => void
}) {
  const { t } = useTranslation()
  const [opened, { open, close }] = useDisclosure(false)
  // Closing the dialog takes the editor away, and with it the swap of a picture still uploading for
  // its address, which would leave the step pointing at a picture only this browser has: the dialog
  // stays open until the upload answers. (A Save while one uploads is refused for every write.)
  const uploadRunning = useUploadGuard()
  const done = () => {
    if (!uploadRunning(doc)) {
      close()
    }
  }

  return (
    <Stack gap="xs">
      <Button variant="default" onClick={open}>
        {t(($) => $.automations.editMessage)}
      </Button>
      <Modal
        opened={opened}
        onClose={done}
        title={t(($) => $.automations.emailBodyLabel)}
        size="xl"
      >
        <Stack>
          {/* An Automation's message also binds the Event its Enrollment began on (#752) and those
              earlier Wait for events arrived on (ADR 0136). */}
          <MessageEditor doc={doc} bound={bound} onChange={onChange} />
          <Button onClick={done}>{t(($) => $.automations.messageDone)}</Button>
        </Stack>
      </Modal>
    </Stack>
  )
}
