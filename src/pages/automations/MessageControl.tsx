import { Button, Modal, Stack } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useSelector } from '@tanstack/react-form'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { EmailContentFields } from '../../components/EmailContentFields.tsx'
import { TemplatePicker } from '../../components/TemplatePicker.tsx'
import { withForm } from '../../forms/useAppForm.ts'
import type {
  EmailBlock,
  MessageStyle,
  SiteEmailTemplateResource,
} from '../../generated/site/types.gen.ts'
import { useUploadGuard } from '../../hooks/useUploadGuard.ts'
import { NOTHING_BOUND } from '../../utils/mergeTags.ts'
import { BLANK_STYLE } from '../../utils/messageStyle.ts'

// An email step's panel as its form holds it: the draft, its style given (the Brand kit's for a new
// step).
export interface EmailStepValues {
  integrationId: string | null
  subject: string
  previewText: string
  style: MessageStyle
  doc: EmailBlock[] | null
}

const noValues: EmailStepValues = {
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
  props: { bound: NOTHING_BOUND },
  render: function Render({ form, bound }) {
    const { t } = useTranslation()
    const [opened, { open, close }] = useDisclosure(false)
    const written = useSelector(form.store, (state) => state.values.doc !== null)
    // Closing the dialog takes the editor away, and with it the address an upload puts into the
    // message: the dialog stays open until the upload answers. (A Save while one uploads is refused
    // for every write.)
    const uploadRunning = useUploadGuard()
    const done = () => {
      if (!uploadRunning()) {
        close()
      }
    }
    // The editor reads its document once, when it mounts: a copy mounts it again (its key below).
    const [copies, setCopies] = useState(0)

    // The Template's subject, preview text, style and document go into the step.
    const copyTemplate = (tpl: SiteEmailTemplateResource) => {
      if (tpl.subject !== '') {
        form.setFieldValue('subject', tpl.subject)
      }
      form.setFieldValue('previewText', tpl.previewText)
      form.setFieldValue('style', tpl.style)
      form.setFieldValue('doc', tpl.doc)
      setCopies((n) => n + 1)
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
              key={copies}
              form={form}
              fields={{ previewText: 'previewText', style: 'style', doc: 'doc' }}
              bound={bound}
              actions={<TemplatePicker written={written} onCopied={copyTemplate} />}
            />
            <Button onClick={done}>{t(($) => $.automations.messageDone)}</Button>
          </Stack>
        </Modal>
      </Stack>
    )
  },
})
