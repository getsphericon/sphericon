import { Stack } from '@mantine/core'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { EmailContentFields, PreviewTextField } from '../../components/EmailContentFields.tsx'
import { withForm } from '../../forms/useAppForm.ts'
import type { BrandKitResource } from '../../generated/site/types.gen.ts'
import { zSiteUpdateTemplateInput } from '../../generated/site/zod.gen.ts'
import { NOTHING_BOUND } from '../../utils/mergeTags.ts'

// The Template the form edits is the /site Template as it is (ADR 0203, ADR 0206): an edit starts
// from the read Template and a create from its blanks, and Save sends the values as they are. The
// update's schema checks them: it takes the read's members the form does not edit (the id, the
// authors, the warnings, the revision, the timestamps, the rendered body) and the server ignores
// them. Each field the form edits is in every read, so the form holds all of them, where an update
// may leave one out.
export const templateUpdate = zSiteUpdateTemplateInput.required({
  name: true,
  subject: true,
  previewText: true,
  style: true,
  doc: true,
})
export type TemplateValues = z.input<typeof templateUpdate>

// A new Template: a blank name, subject and preview text, the Brand kit's style (ADR 0218), copied
// into it as it is authored, and no document yet, which the editor makes once the message is
// written in it.
export function blankTemplate(kit: BrandKitResource): TemplateValues {
  const { backgroundColor, textColor, accentColor, buttonTextColor, headingFont, bodyFont } = kit
  return {
    name: '',
    subject: '',
    previewText: '',
    style: {
      backgroundColor,
      textColor,
      accentColor,
      buttonTextColor,
      headingFont,
      bodyFont,
      buttonRadius: kit.buttonRadius,
    },
    doc: null,
  }
}

const noValues: TemplateValues = {
  name: '',
  subject: '',
  previewText: '',
  style: {
    backgroundColor: '',
    textColor: '',
    accentColor: '',
    buttonTextColor: '',
    headingFont: '',
    bodyFont: '',
    buttonRadius: 0,
  },
  doc: null,
}

// The fields of a Template, which its create page and its edit page both render in a form of their
// own. The message is written in the editor in its style: its document, from which the server
// builds the body (ADR 0218).
export const TemplateFields = withForm({
  defaultValues: noValues,
  validators: { onChange: templateUpdate },
  render: function Render({ form }) {
    const { t } = useTranslation()
    return (
      <Stack>
        <form.AppField name="name">
          {(field) => <field.TextField label={t(($) => $.templates.nameLabel)} withAsterisk />}
        </form.AppField>
        <form.AppField name="subject">
          {(field) => <field.TextField label={t(($) => $.templates.subjectLabel)} />}
        </form.AppField>
        <PreviewTextField form={form} fields={{ previewText: 'previewText' }} />
        <EmailContentFields
          form={form}
          fields={{ previewText: 'previewText', style: 'style', doc: 'doc' }}
          bound={NOTHING_BOUND}
        />
      </Stack>
    )
  },
})
