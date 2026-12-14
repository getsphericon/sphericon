import { Stack } from '@mantine/core'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { EmailContentFields, PreviewTextField } from '../../components/EmailContentFields.tsx'
import { submitRefusals } from '../../forms/refusals.ts'
import { withForm } from '../../forms/useAppForm.ts'
import type {
  BrandKitResource,
  EmailBlock,
  TemplatePurpose,
} from '../../generated/site/types.gen.ts'
import { zSiteUpdateTemplateInput, zTemplatePurpose } from '../../generated/site/zod.gen.ts'
import { NOTHING_BOUND } from '../../utils/mergeTags.ts'
import { BLANK_STYLE, brandStyle } from '../../utils/messageStyle.ts'

// The Template the form edits is the /site Template as it is (ADR 0203, ADR 0206): an edit starts
// from the read Template and a create from its blanks, and Save sends the values as they are. The
// update's schema checks them: it takes the read's members the form does not edit (the id, the
// authors, the warnings, the revision, the timestamps, the rendered body) and the server ignores
// them. Each field the form edits is in every read, so the form holds all of them, where an update
// may leave one out.
export const templateUpdate = zSiteUpdateTemplateInput
  .required({
    name: true,
    subject: true,
    previewText: true,
    style: true,
    doc: true,
  })
  // The purpose is chosen when the Template is created and never changed (ADR 0255): the update
  // takes it as read and ignores it.
  .extend({ purpose: zTemplatePurpose })
export type TemplateValues = z.input<typeof templateUpdate>

// The document a new Template of the purpose starts with: the Brand kit's footer, copied into it as it
// is authored, for a marketing Template (ADR 0255); a transactional Template has none.
export function startingDoc(kit: BrandKitResource, purpose: TemplatePurpose): EmailBlock[] | null {
  return purpose === 'marketing' ? kit.footer : null
}

// A new Template: a blank name, subject and preview text, the Brand kit's style (ADR 0218), copied
// into it as it is authored, and the footer of the Brand kit a marketing Template starts with.
export function blankTemplate(kit: BrandKitResource): TemplateValues {
  return {
    name: '',
    purpose: 'marketing',
    subject: '',
    previewText: '',
    style: brandStyle(kit),
    doc: startingDoc(kit, 'marketing'),
  }
}

const noValues: TemplateValues = {
  name: '',
  purpose: 'marketing',
  subject: '',
  previewText: '',
  style: BLANK_STYLE,
  doc: null,
}

// The fields of a Template, which its create page and its edit page both render in a form of their
// own. The message is written in the editor in its style: its document, from which the server
// builds the body (ADR 0218).
export const TemplateFields = withForm({
  defaultValues: noValues,
  validators: { onDynamic: templateUpdate, onSubmitAsync: submitRefusals },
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
          fields={{ subject: 'subject', previewText: 'previewText', style: 'style', doc: 'doc' }}
          bound={NOTHING_BOUND}
        />
      </Stack>
    )
  },
})
