import { Button, Drawer, Stack } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconPalette } from '@tabler/icons-react'
import { useSelector } from '@tanstack/react-form'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { withFieldGroup } from '../forms/useAppForm.ts'
import type {
  EmailBlock,
  LintFinding,
  SiteEmailTemplateResource,
  SitePreviewEmailInput,
} from '../generated/site-orval/models.ts'
import { NOTHING_BOUND } from '../utils/mergeTags.ts'
import type { BoundTags } from '../utils/mergeTags.ts'
import { BLANK_STYLE } from '../utils/messageStyle.ts'
import { EmailMessageEditor } from './EmailMessageEditor.tsx'
import { EmailPreview } from './EmailPreview.tsx'
import { Icon } from './Icon.tsx'
import { LintWarnings } from './LintWarnings.tsx'
import { MessageStyleFields } from './MessageStyleFields.tsx'
import { TemplatePicker } from './TemplatePicker.tsx'

// A message's content on email as a form holds it (ADR 0218): its subject and what its Preview
// renders, every field held and the document of Email blocks null while nothing is written.
type EmailContentValues = Omit<Required<SitePreviewEmailInput>, 'doc'> & {
  subject: string
  doc: EmailBlock[] | null
}

const noContent: EmailContentValues = {
  subject: '',
  previewText: '',
  style: BLANK_STYLE,
  doc: null,
}

// What a surface gives the fields: the tags it binds, and whether its message may start from a
// Template.
interface EmailContentProps {
  bound: BoundTags
  warnings?: LintFinding[]
  fromTemplate?: boolean
}

const noProps: EmailContentProps = { bound: NOTHING_BOUND }

// The preview text of a message on email, which a form renders beside its subject (ADR 0218) with
// `fields={{ previewText: 'previewText' }}`.
export const PreviewTextField = withFieldGroup({
  defaultValues: { previewText: '' },
  render: function Render({ group }) {
    const { t } = useTranslation()
    return (
      <group.AppField name="previewText">
        {(field) => (
          <field.TextField
            label={t(($) => $.emailEditor.previewTextLabel)}
            description={t(($) => $.emailEditor.previewTextDescription)}
          />
        )}
      </group.AppField>
    )
  },
})

// The fields of a message's content on email, for every place that holds one; a form renders them
// with `fields={{ subject: 'subject', previewText: 'previewText', style: 'style', doc: 'doc' }}`.
// The subject and the preview text are rendered beside each other (PreviewTextField); the Preview
// here reads the preview text, and a copy of a Template writes both. The style is the message's own:
// it starts as the Brand kit's and is changed in its panel for this message alone, and the editor
// draws the message in it. With `fromTemplate`, the message may start from a Template, whose
// subject (when it has one), preview text, style and document are copied into it (ADR 0003).
export const EmailContentFields = withFieldGroup({
  defaultValues: noContent,
  props: noProps,
  render: function Render({ group, bound, warnings, fromTemplate = false }) {
    const { t } = useTranslation()
    const [opened, { open, close }] = useDisclosure(false)
    const previewText = useSelector(group.store, (state) => state.values.previewText)
    const written = useSelector(group.store, (state) => state.values.doc !== null)
    // The editor reads its document once, when it mounts: a copy mounts it again (its key below).
    const [copies, setCopies] = useState(0)
    const copyTemplate = (tpl: SiteEmailTemplateResource) => {
      if (tpl.subject !== '') {
        group.setFieldValue('subject', tpl.subject)
      }
      group.setFieldValue('previewText', tpl.previewText)
      group.setFieldValue('style', tpl.style)
      group.setFieldValue('doc', tpl.doc)
      setCopies((n) => n + 1)
    }
    return (
      <Stack>
        <Drawer
          opened={opened}
          onClose={close}
          position="right"
          title={t(($) => $.emailEditor.styleTitle)}
        >
          <Stack>
            <MessageStyleFields form={group} fields="style" />
          </Stack>
        </Drawer>
        <group.AppField name="style">
          {(style) => (
            <group.AppField name="doc">
              {(doc) => (
                <>
                  <EmailMessageEditor
                    key={copies}
                    doc={doc.state.value}
                    onChange={doc.handleChange}
                    messageStyle={style.state.value}
                    bound={bound}
                    actions={
                      <>
                        <LintWarnings warnings={warnings} compact />
                        {fromTemplate && (
                          <TemplatePicker written={written} onCopied={copyTemplate} />
                        )}
                        <Button
                          size="compact-sm"
                          variant="default"
                          leftSection={<Icon icon={IconPalette} />}
                          onClick={open}
                        >
                          {t(($) => $.emailEditor.styleButton)}
                        </Button>
                      </>
                    }
                    preview={
                      <EmailPreview
                        content={() => ({
                          previewText,
                          style: style.state.value,
                          doc: doc.state.value ?? [],
                        })}
                      />
                    }
                  />
                  <doc.ErrorText />
                </>
              )}
            </group.AppField>
          )}
        </group.AppField>
      </Stack>
    )
  },
})
