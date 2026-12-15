import { Button, Modal, Stack } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useTranslation } from 'react-i18next'

import { EmailContentFields } from '../../components/EmailContentFields.tsx'
import { submitRefusals } from '../../forms/refusals.ts'
import { withForm } from '../../forms/useAppForm.ts'
import { useUploadRunning } from '../../hooks/useUploadRunning.ts'
import { NOTHING_BOUND } from '../../utils/mergeTags.ts'
import { BLANK_STYLE } from '../../utils/messageStyle.ts'
import type { StepDrafts } from './definition.ts'

// The shape the form's part is typed by (withForm): a blank email step's draft.
const noValues: StepDrafts['email'] = {
  integrationId: null,
  subject: '',
  previewText: '',
  style: BLANK_STYLE,
  doc: null,
}

// The side panel is narrow, so an email step's message (its preview text, its style and its
// document of Email blocks, ADR 0218) is written in a dialog opened from it; the server renders its
// body from them. The message may start from a Template, whose content is copied into the step.
export const MessageControl = withForm({
  defaultValues: noValues,
  validators: { onSubmitAsync: submitRefusals },
  props: { bound: NOTHING_BOUND },
  render: function Render({ form, bound }) {
    const { t } = useTranslation()
    const [opened, { open, close }] = useDisclosure(false)
    // Closing the dialog takes the editor away, and with it the address an upload puts into the
    // message: the dialog stays open until the upload answers, and its Done waits for it.
    const uploading = useUploadRunning()
    const done = () => {
      if (!uploading) {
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
            {/* An Automation's message also binds the Event its Enrollment began on (#752) and
                those earlier Wait for events arrived on (ADR 0136). */}
            <EmailContentFields
              form={form}
              fields={{
                subject: 'subject',
                previewText: 'previewText',
                style: 'style',
                doc: 'doc',
              }}
              bound={bound}
              fromTemplate
            />
            <Button onClick={done} disabled={uploading}>
              {t(($) => $.automations.messageDone)}
            </Button>
          </Stack>
        </Modal>
      </Stack>
    )
  },
})
