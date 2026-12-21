import { Stack } from '@mantine/core'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { EmailContentFields, PreviewTextField } from '../../components/EmailContentFields.tsx'
import { submitRefusals } from '../../forms/refusals.ts'
import { withForm } from '../../forms/useAppForm.ts'
import { SiteUpdateTemplateInput as zSiteUpdateTemplateInput } from '../../generated/site-orval/forms.ts'
import type {
  BrandKitResource,
  EmailBlock,
  TemplatePurpose,
} from '../../generated/site-orval/models.ts'
import { NOTHING_BOUND, usesFooterTag } from '../../utils/mergeTags.ts'
import { BLANK_STYLE, brandStyle } from '../../utils/messageStyle.ts'

// The Template the form edits is the /site Template as it is (ADR 0203, ADR 0206): an edit starts
// from the read Template and a create from its blanks, and Save sends the values as they are. The
// update's schema checks them: it takes the read's members the form does not edit (the id, the
// purpose, the authors, the warnings, the revision, the timestamps, the rendered body) and the
// server ignores them. Each field the form edits is in every read, so the form holds all of them,
// where an update may leave one out. The purpose is chosen once, where a Template is created
// (ADR 0255), and is no field of this form.
export const templateUpdate = zSiteUpdateTemplateInput.required({
  name: true,
  subject: true,
  previewText: true,
  style: true,
  doc: true,
})
export type TemplateValues = z.input<typeof templateUpdate>

// The document a new Template of the purpose starts with: the Brand kit's footer, copied into it as it
// is authored, for a marketing Template (ADR 0255); a transactional Template has none.
function startingDoc(kit: BrandKitResource, purpose: TemplatePurpose): EmailBlock[] | null {
  return purpose === 'marketing' ? kit.footer : null
}

// The document of a Template whose purpose is switched while it is written: what was typed stays,
// and only the footer comes or goes (ADR 0255). A marketing Template gets the Brand kit's footer
// after its content when none of the footer's tags is in it; a transactional one loses the blocks
// that use a tag, the footer it cannot have. A document left with nothing is none.
export function withPurposeFooter(
  doc: EmailBlock[] | null | undefined,
  kit: BrandKitResource,
  purpose: TemplatePurpose,
): EmailBlock[] | null {
  const blocks = doc ?? []
  const footerless = blocks.filter((block) => !usesFooterTag(block))
  const hasFooter = footerless.length < blocks.length
  if (purpose === 'transactional') {
    return footerless.length > 0 ? footerless : null
  }
  const switched = hasFooter ? blocks : [...blocks, ...kit.footer]
  return switched.length > 0 ? switched : null
}

// A new Template: a blank name, subject and preview text, the Brand kit's style (ADR 0218), copied
// into it as it is authored, and the footer of the Brand kit a marketing Template starts with.
export function blankTemplate(kit: BrandKitResource): TemplateValues {
  return {
    name: '',
    subject: '',
    previewText: '',
    style: brandStyle(kit),
    doc: startingDoc(kit, 'marketing'),
  }
}

const noValues: TemplateValues = {
  name: '',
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
