import { Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { EmailContentFields, PreviewTextField } from '../../../components/EmailContentFields.tsx'
import { MarketingEmailNotices } from '../../../components/MarketingEmailNotices.tsx'
import { submitRefusals } from '../../../forms/refusals.ts'
import { withForm } from '../../../forms/useAppForm.ts'
import { SiteUpdateEmailBroadcastSeriesInput as zSiteUpdateEmailBroadcastSeriesInput } from '../../../generated/site-orval/forms.ts'
import { Route as workspaceRoute } from '../../../routes/workspaces/$workspaceId/route.tsx'
import { FEED_TAGS } from '../../../utils/mergeTags.ts'
import { BLANK_STYLE } from '../../../utils/messageStyle.ts'
import { checklistProps } from '../BroadcastForm.tsx'
import { SenderSelect } from '../SenderSelect.tsx'
import { SeriesShell } from '../series/SeriesShell.tsx'
import { blankSeriesDefinition, SERIES_FIELDS } from '../series/seriesValues.ts'
import { AudienceNote } from './AudienceNote.tsx'
import { EmailFromPanel } from './EmailFromPanel.tsx'
import { FromAddressInputs } from './FromAddressInputs.tsx'
import { useEmailFrom } from './useEmailFrom.ts'

// An email series' edit form holds the series as email's endpoint reads it (ADR 0203, ADR 0210).
export type EmailSeriesValues = z.input<typeof zSiteUpdateEmailBroadcastSeriesInput>

const blankEmailSeries: EmailSeriesValues = {
  name: '',
  definition: {
    ...blankSeriesDefinition,
    fromEmail: '',
    content: {
      channel: 'email',
      subject: '',
      previewText: '',
      style: BLANK_STYLE,
      fromName: '',
      doc: null,
    },
  },
}

// An email series' editor: the shared checklist with its feed and its schedule, its From and subject,
// then the message each issue is made from.
export const EmailSeriesForm = withForm({
  defaultValues: blankEmailSeries,
  validators: { onDynamic: zSiteUpdateEmailBroadcastSeriesInput, onSubmitAsync: submitRefusals },
  props: checklistProps,
  render: function Render({ form, ...checklist }) {
    const { t } = useTranslation()
    const { workspaceId } = workspaceRoute.useParams()
    const integrationId = useSelector(form.store, (state) => state.values.definition.integrationId)
    const fromEmail = useSelector(form.store, (state) => state.values.definition.fromEmail)
    const fromName = useSelector(form.store, (state) => state.values.definition.content.fromName)
    const subject = useSelector(form.store, (state) => state.values.definition.content.subject)
    const from = useEmailFrom({ workspaceId, integrationId, fromName, fromEmail })
    return (
      <SeriesShell
        form={form}
        fields={SERIES_FIELDS}
        {...checklist}
        note={<AudienceNote workspaceId={workspaceId} />}
        notice={<MarketingEmailNotices workspaceId={workspaceId} />}
        from={{
          summary: from.summary,
          done: from.done,
          warn: from.warn,
          fields: [
            'definition.integrationId',
            'definition.fromEmail',
            'definition.content.fromName',
          ],
          panel: (
            <EmailFromPanel
              workspaceId={workspaceId}
              verification={from.verification}
              integration={
                <form.AppField name="definition.integrationId">
                  {() => (
                    <SenderSelect
                      channel="email"
                      options={from.sender.options}
                      selected={from.sender.selected}
                    />
                  )}
                </form.AppField>
              }
              names={
                <form.AppField name="definition.content.fromName">
                  {(field) => <field.TextField label={t(($) => $.broadcasts.fromNameLabel)} />}
                </form.AppField>
              }
              address={
                <form.AppField name="definition.fromEmail">
                  {() => (
                    <FromAddressInputs
                      verifiedDomains={from.verification.verifiedDomains}
                      unverified={from.verification.unverified}
                    />
                  )}
                </form.AppField>
              }
            />
          ),
        }}
        rows={[
          {
            value: 'subject',
            label: t(($) => $.broadcasts.checklist.subject),
            summary: subject || t(($) => $.broadcasts.checklist.subjectEmpty),
            done: subject.trim() !== '',
            form,
            fields: ['definition.content.subject', 'definition.content.previewText'],
            panel: (
              <Stack gap="sm">
                <form.AppField name="definition.content.subject">
                  {(field) => <field.TextField label={t(($) => $.broadcasts.subjectLabel)} />}
                </form.AppField>
                <PreviewTextField
                  form={form}
                  fields={{ previewText: 'definition.content.previewText' }}
                />
              </Stack>
            ),
          },
        ]}
      >
        <EmailContentFields
          form={form}
          fields={{
            subject: 'definition.content.subject',
            previewText: 'definition.content.previewText',
            style: 'definition.content.style',
            doc: 'definition.content.doc',
          }}
          bound={FEED_TAGS}
          fromTemplate
        />
      </SeriesShell>
    )
  },
})
