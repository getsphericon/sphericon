import { Accordion, Group, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { EmailContentFields, PreviewTextField } from '../../../components/EmailContentFields.tsx'
import { MarketingEmailNotices } from '../../../components/MarketingEmailNotices.tsx'
import { isBuiltIn } from '../../../components/sending-setup/senderSetup.ts'
import { submitRefusals } from '../../../forms/refusals.ts'
import { withForm } from '../../../forms/useAppForm.ts'
import { SiteUpdateEmailBroadcastInput as zSiteUpdateEmailBroadcastInput } from '../../../generated/site-orval/forms.ts'
import type { SiteEmailBroadcastResource } from '../../../generated/site-orval/models.ts'
import { Route as workspaceRoute } from '../../../routes/workspaces/$workspaceId/route.tsx'
import { formatMailbox } from '../../../utils/emailAddress.ts'
import { NOTHING_BOUND } from '../../../utils/mergeTags.ts'
import { BLANK_STYLE } from '../../../utils/messageStyle.ts'
import { BASICS, BroadcastShell, checklistProps } from '../BroadcastForm.tsx'
import { SenderSelect } from '../SenderSelect.tsx'
import { useBroadcastSender } from '../useBroadcastSender.ts'
import { DomainChoicePaging, FromAddressInputs, FromDomainHints } from './FromAddressInputs.tsx'
import { useEmailSendingDomains } from './useEmailSendingDomains.ts'

// The email edit form holds the Broadcast as email's endpoint reads it (ADR 0203, ADR 0210): its
// name, its subject, From, preview text, style and document of Email blocks (ADR 0218), its Segment
// and its Integration. Email's update schema checks them; a Save sends them as they are. The document
// is in every read, null while nothing is written, so the form holds it where an update may leave it
// out.
export const emailBroadcastUpdate = zSiteUpdateEmailBroadcastInput.extend({
  variants: z
    .array(zSiteUpdateEmailBroadcastInput.shape.variants.element.required({ doc: true }))
    .min(1)
    .max(1),
})
export type EmailBroadcastValues = z.input<typeof emailBroadcastUpdate>

// The shape the form's parts are typed by (withForm): a blank email draft.
const blankEmail: EmailBroadcastValues = {
  name: '',
  variants: [
    {
      channel: 'email',
      subject: '',
      previewText: '',
      style: BLANK_STYLE,
      fromName: '',
      doc: null,
    },
  ],
  fromEmail: '',
  segmentId: null,
  topicId: null,
  integrationId: null,
}

const noWarnings: Required<Pick<SiteEmailBroadcastResource, 'warnings'>> = { warnings: [] }

// The editor of an email Broadcast: the shared checklist, its From, subject and message. It
// reaches every Contact of the Segment with an address, so the Send cap counts the Segment's match.
export const EmailBroadcastForm = withForm({
  defaultValues: blankEmail,
  validators: { onDynamic: emailBroadcastUpdate, onSubmitAsync: submitRefusals },
  props: { ...checklistProps, ...noWarnings },
  render: function Render({ form, warnings, ...props }) {
    const { t } = useTranslation()
    const { workspaceId } = workspaceRoute.useParams()
    // The From and the subject, not the content: its document changes with every keystroke.
    const fromName = useSelector(form.store, (state) => state.values.variants[0]?.fromName ?? '')
    const fromEmail = useSelector(form.store, (state) => state.values.fromEmail)
    const subject = useSelector(form.store, (state) => state.values.variants[0]?.subject ?? '')
    const integrationId = useSelector(form.store, (state) => state.values.integrationId)
    const sender = useBroadcastSender('email', integrationId)
    const config = sender.selected?.config
    // The Test inbox takes any From and delivers nothing outside sphericon (ADR 0233).
    const throughInbox = sender.selected !== undefined && isBuiltIn(sender.selected)
    const senderFrom = config?.kind === 'generic' ? config : undefined
    const effectiveEmail = fromEmail || (senderFrom?.address ?? '')
    const effectiveName = fromName || (senderFrom?.values.fromName ?? '')

    const verification = useEmailSendingDomains(
      workspaceId,
      effectiveEmail,
      sender.resolved && !throughInbox,
    )
    const override = fromEmail !== '' || fromName !== ''
    const effectiveFrom = formatMailbox(effectiveName, effectiveEmail)

    return (
      <BroadcastShell
        form={form}
        fields={BASICS}
        {...props}
        note={t(($) => $.broadcasts.segmentNote)}
        notice={<MarketingEmailNotices workspaceId={workspaceId} />}
        from={{
          summary:
            override && effectiveEmail && !sender.warn
              ? `${effectiveFrom} · ${sender.summary}`
              : sender.summary,
          done: sender.done,
          warn: sender.warn || verification.unverified || verification.noDomain,
          fields: ['variants[0].fromName', 'fromEmail', 'integrationId'],
          panel: (
            <Stack gap="sm">
              <form.AppField name="integrationId">
                {() => (
                  <SenderSelect
                    channel="email"
                    options={sender.options}
                    selected={sender.selected}
                  />
                )}
              </form.AppField>
              <FromDomainHints workspaceId={workspaceId} verification={verification} />
              <Accordion variant="contained" keepMounted keepMountedMode="display-none">
                <Accordion.Item value="override">
                  <Accordion.Control>{t(($) => $.broadcasts.fromOverride)}</Accordion.Control>
                  <Accordion.Panel>
                    <Stack gap="xs">
                      <Group grow align="flex-start">
                        <form.AppField name="variants[0].fromName">
                          {(field) => (
                            <field.TextField label={t(($) => $.broadcasts.fromNameLabel)} />
                          )}
                        </form.AppField>
                        {/* The From's address, shown as its local part beside a domain picked from
                            the verified Sending domains (ADR 0010): a widget's own shape. The field
                            is the address as the contract writes it, which the server trims and
                            checks; a saved From whose domain lost verification stays visible,
                            marked, so the reason for a hold can be seen. */}
                        <form.AppField name="fromEmail">
                          {() => (
                            <FromAddressInputs
                              verifiedDomains={verification.verifiedDomains}
                              unverified={verification.unverified}
                            />
                          )}
                        </form.AppField>
                      </Group>
                      <DomainChoicePaging domains={verification.domains} />
                    </Stack>
                  </Accordion.Panel>
                </Accordion.Item>
              </Accordion>
            </Stack>
          ),
        }}
        rows={[
          {
            value: 'subject',
            label: t(($) => $.broadcasts.checklist.subject),
            summary: subject || t(($) => $.broadcasts.checklist.subjectEmpty),
            done: subject.trim() !== '',
            form,
            fields: ['variants[0].subject', 'variants[0].previewText'],
            // The preview text is read after the subject in an inbox, so it is written beside it.
            panel: (
              <Stack gap="sm">
                <form.AppField name="variants[0].subject">
                  {(field) => <field.TextField label={t(($) => $.broadcasts.subjectLabel)} />}
                </form.AppField>
                <PreviewTextField form={form} fields={{ previewText: 'variants[0].previewText' }} />
              </Stack>
            ),
          },
        ]}
      >
        {/* A message is its document of Email blocks in its style, from which the server renders
            the body with the preview text (ADR 0218). */}
        <EmailContentFields
          form={form}
          fields={{
            subject: 'variants[0].subject',
            previewText: 'variants[0].previewText',
            style: 'variants[0].style',
            doc: 'variants[0].doc',
          }}
          bound={NOTHING_BOUND}
          warnings={warnings}
          fromTemplate
        />
      </BroadcastShell>
    )
  },
})
