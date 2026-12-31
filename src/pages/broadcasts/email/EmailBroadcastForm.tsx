import { Accordion, Group, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useQuery } from '@tanstack/react-query'
import { isEqual, omit, range } from 'es-toolkit'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { EmailContentFields, PreviewTextField } from '../../../components/EmailContentFields.tsx'
import { MarketingEmailNotices } from '../../../components/MarketingEmailNotices.tsx'
import { isBuiltIn } from '../../../components/sending-setup/senderSetup.ts'
import { submitRefusals } from '../../../forms/refusals.ts'
import { withForm } from '../../../forms/useAppForm.ts'
import {
  SiteUpdateEmailBroadcastInput as zSiteUpdateEmailBroadcastInput,
  siteUpdateEmailBroadcastInputVariantsMax,
  siteUpdateEmailBroadcastInputVariantsMin,
} from '../../../generated/site-orval/forms.ts'
import type { SiteEmailBroadcastResource } from '../../../generated/site-orval/models.ts'
import { getSiteWorkspacesGetVerifiedAddressRuleQueryOptions } from '../../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { Route as workspaceRoute } from '../../../routes/workspaces/$workspaceId/route.tsx'
import { variantLetter } from '../../../utils/broadcastVariant.ts'
import { formatMailbox } from '../../../utils/emailAddress.ts'
import { NOTHING_BOUND } from '../../../utils/mergeTags.ts'
import { BLANK_STYLE } from '../../../utils/messageStyle.ts'
import { BASICS, BroadcastShell, checklistProps } from '../BroadcastForm.tsx'
import { refusedVariants } from '../refusedVariants.ts'
import { SenderSelect } from '../SenderSelect.tsx'
import { SPLIT_SETTINGS, splitTestProps, SplitTestSettings } from '../SplitTestSettings.tsx'
import { useBroadcastSender } from '../useBroadcastSender.ts'
import { VariantTabs } from '../VariantTabs.tsx'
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
    .min(siteUpdateEmailBroadcastInputVariantsMin)
    .max(siteUpdateEmailBroadcastInputVariantsMax),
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
  testShare: null,
  winnerMetric: null,
  testDuration: null,
  segmentId: null,
  topicId: null,
  integrationId: null,
}

const noWarnings: Required<Pick<SiteEmailBroadcastResource, 'warnings'>> = { warnings: [] }

// What the audience leaves out besides who the Segment does not match: with the verified address
// rule on, unverified addresses too (ADR 0428).
function useAudienceNote(workspaceId: string) {
  const { t } = useTranslation()
  const rule = useQuery(getSiteWorkspacesGetVerifiedAddressRuleQueryOptions(workspaceId))
  return rule.data?.requireVerifiedAddress
    ? t(($) => $.broadcasts.segmentNoteVerifiedOnly)
    : t(($) => $.broadcasts.segmentNote)
}

// The editor of an email Broadcast: the shared checklist, its From, subject and message. It
// reaches every Contact of the Segment with an address, so the Send cap counts the Segment's match.
export const EmailBroadcastForm = withForm({
  defaultValues: blankEmail,
  validators: { onDynamic: emailBroadcastUpdate, onSubmitAsync: submitRefusals },
  props: { ...checklistProps, ...splitTestProps, ...noWarnings },
  render: function Render({ form, warnings, splitTestDefaults, ...props }) {
    const { t } = useTranslation()
    const { workspaceId } = workspaceRoute.useParams()
    // The From and the subject, not the content: its document changes with every keystroke.
    const fromName = useSelector(form.store, (state) => state.values.variants[0]?.fromName ?? '')
    const count = useSelector(form.store, (state) => state.values.variants.length)
    const refused = useSelector(
      form.store,
      (state) => refusedVariants(state.fieldMeta, state.values.variants.length),
      { compare: isEqual },
    )
    const variants = range(count)
    // Each field of a Variant is named with its letter once there is more than one.
    const ofVariant = (label: string, index: number) =>
      count === 1
        ? label
        : t(($) => $.broadcasts.splitTest.fieldOfVariant, { label, letter: variantLetter(index) })
    const fromEmail = useSelector(form.store, (state) => state.values.fromEmail)
    const subject = useSelector(form.store, (state) => state.values.variants[0]?.subject ?? '')
    const integrationId = useSelector(form.store, (state) => state.values.integrationId)
    const sender = useBroadcastSender('email', integrationId)
    const note = useAudienceNote(workspaceId)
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
        note={note}
        notice={<MarketingEmailNotices workspaceId={workspaceId} />}
        from={{
          summary:
            override && effectiveEmail && !sender.warn
              ? `${effectiveFrom} · ${sender.summary}`
              : sender.summary,
          done: sender.done,
          warn: sender.warn || verification.unverified || verification.noDomain,
          fields: [
            ...variants.map((index) => `variants[${index}].fromName`),
            'fromEmail',
            'integrationId',
          ],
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
                        <Stack gap="xs">
                          {variants.map((index) => (
                            <form.AppField key={index} name={`variants[${index}].fromName`}>
                              {(field) => (
                                <field.TextField
                                  label={ofVariant(
                                    t(($) => $.broadcasts.fromNameLabel),
                                    index,
                                  )}
                                />
                              )}
                            </form.AppField>
                          ))}
                        </Stack>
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
            fields: variants.flatMap((index) => [
              `variants[${index}].subject`,
              `variants[${index}].previewText`,
            ]),
            // The preview text is read after the subject in an inbox, so it is written beside it.
            panel: (
              <Stack gap="sm">
                {variants.map((index) => (
                  <Stack gap="sm" key={index}>
                    <form.AppField name={`variants[${index}].subject`}>
                      {(field) => (
                        <field.TextField
                          label={ofVariant(
                            t(($) => $.broadcasts.subjectLabel),
                            index,
                          )}
                        />
                      )}
                    </form.AppField>
                    <PreviewTextField
                      form={form}
                      fields={{ previewText: `variants[${index}].previewText` }}
                    />
                  </Stack>
                ))}
              </Stack>
            ),
          },
        ]}
      >
        {/* A message is its document of Email blocks in its style, from which the server renders
            the body with the preview text (ADR 0218). */}
        <VariantTabs
          count={count}
          max={siteUpdateEmailBroadcastInputVariantsMax}
          refused={refused}
          settings={
            <SplitTestSettings
              form={form}
              fields={SPLIT_SETTINGS}
              splitTestDefaults={splitTestDefaults}
            />
          }
          onAdd={() => {
            const last = form.state.values.variants.at(-1)
            if (last) {
              form.pushFieldValue('variants', omit(last, ['id']))
            }
          }}
          onRemove={(index) => void form.removeFieldValue('variants', index)}
          render={(index) => (
            <EmailContentFields
              form={form}
              fields={{
                subject: `variants[${index}].subject`,
                previewText: `variants[${index}].previewText`,
                style: `variants[${index}].style`,
                doc: `variants[${index}].doc`,
              }}
              bound={NOTHING_BOUND}
              warnings={warnings}
              fromTemplate
            />
          )}
        />
      </BroadcastShell>
    )
  },
})
