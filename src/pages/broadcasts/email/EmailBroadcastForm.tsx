import { Accordion, Group, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useQuery } from '@tanstack/react-query'
import type { ComponentProps } from 'react'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { EmailContentFields, PreviewTextField } from '../../../components/EmailContentFields.tsx'
import { InlineHint } from '../../../components/InlineHint.tsx'
import { MarketingEmailNotices } from '../../../components/MarketingEmailNotices.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import { submitRefusals } from '../../../forms/refusals.ts'
import { withForm } from '../../../forms/useAppForm.ts'
import { siteSendingDomainsListOptions } from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteEmailBroadcastResource } from '../../../generated/site/types.gen.ts'
import {
  zSiteSendingDomainsListQuery,
  zSiteUpdateEmailBroadcastInput,
} from '../../../generated/site/zod.gen.ts'
import { Route as workspaceRoute } from '../../../routes/workspaces/$workspaceId/route.tsx'
import { Route as domainsRoute } from '../../../routes/workspaces/$workspaceId/settings/domains.tsx'
import { maxPageSize } from '../../../utils/bounds.ts'
import { splitEmail } from '../../../utils/emailAddress.ts'
import { NOTHING_BOUND } from '../../../utils/mergeTags.ts'
import { BLANK_STYLE } from '../../../utils/messageStyle.ts'
import { BASICS, BroadcastShell, checklistProps } from '../BroadcastForm.tsx'
import { SenderSelect } from '../SenderSelect.tsx'
import { useBroadcastSender } from '../useBroadcastSender.ts'
import { FromAddressInputs } from './FromAddressInputs.tsx'

// The email edit form holds the Broadcast as email's endpoint reads it (ADR 0203, ADR 0210): its
// name, its subject, From, preview text, style and document of Email blocks (ADR 0218), its Segment
// and its Integration. Email's update schema checks them; a Save sends them as they are. The document
// is in every read, null while nothing is written, so the form holds it where an update may leave it
// out.
export const emailBroadcastUpdate = zSiteUpdateEmailBroadcastInput.extend({
  content: zSiteUpdateEmailBroadcastInput.shape.content.required({ doc: true }),
})
export type EmailBroadcastValues = z.input<typeof emailBroadcastUpdate>

// The shape the form's parts are typed by (withForm): a blank email draft.
const blankEmail: EmailBroadcastValues = {
  name: '',
  content: {
    channel: 'email',
    subject: '',
    previewText: '',
    style: BLANK_STYLE,
    fromName: '',
    fromEmail: '',
    doc: null,
  },
  segmentId: null,
  topicId: null,
  integrationId: null,
}

const noDomains: ComponentProps<typeof FromAddressInputs> = { verifiedDomains: [] }
const noWarnings: Required<Pick<SiteEmailBroadcastResource, 'warnings'>> = { warnings: [] }

// The From's address, shown as its local part beside a domain picked from the verified Sending
// domains (ADR 0010): a widget's own shape. The field is the address as the contract writes it,
// which the server trims and checks; a saved From whose domain lost verification stays visible,
// marked, so the reason for a hold can be seen.
const FromAddress = withForm({
  defaultValues: blankEmail,
  validators: { onDynamic: emailBroadcastUpdate, onSubmitAsync: submitRefusals },
  props: noDomains,
  render: function Render({ form, verifiedDomains }) {
    return (
      <form.AppField name="content.fromEmail">
        {() => <FromAddressInputs verifiedDomains={verifiedDomains} />}
      </form.AppField>
    )
  },
})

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
    const fromName = useSelector(form.store, (state) => state.values.content.fromName)
    const fromEmail = useSelector(form.store, (state) => state.values.content.fromEmail)
    const subject = useSelector(form.store, (state) => state.values.content.subject)
    const integrationId = useSelector(form.store, (state) => state.values.integrationId)
    const sender = useBroadcastSender('email', integrationId)
    const config = sender.selected?.config
    // The Test inbox takes any From and delivers nothing outside sphericon (ADR 0233).
    const throughInbox = sender.selected?.provider === 'inbox'
    const effectiveEmail = fromEmail || (config && 'from' in config ? config.from : '')
    const effectiveName = fromName || (config && 'fromName' in config ? config.fromName : '')

    const { verifiedDomains, noDomain, unverified, effectiveDomain } = useEmailSendingDomains(
      workspaceId,
      effectiveEmail,
      throughInbox,
    )
    const override = fromEmail !== '' || fromName !== ''
    const effectiveFrom = effectiveName ? `${effectiveName} <${effectiveEmail}>` : effectiveEmail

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
          warn: sender.warn || unverified || noDomain,
          fields: ['content.fromName', 'content.fromEmail', 'integrationId'],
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
              {noDomain || unverified ? (
                <InlineHint>
                  {noDomain
                    ? t(($) => $.broadcasts.fromNoDomain)
                    : t(($) => $.broadcasts.fromDomainUnverified, { domain: effectiveDomain })}{' '}
                  <AnchorLink to={domainsRoute.to} params={{ workspaceId }}>
                    {t(($) => $.broadcasts.fromNoDomainLink)}
                  </AnchorLink>
                </InlineHint>
              ) : null}
              <Accordion variant="contained" keepMounted keepMountedMode="display-none">
                <Accordion.Item value="override">
                  <Accordion.Control>{t(($) => $.broadcasts.fromOverride)}</Accordion.Control>
                  <Accordion.Panel>
                    <Group grow align="flex-start">
                      <form.AppField name="content.fromName">
                        {(field) => (
                          <field.TextField label={t(($) => $.broadcasts.fromNameLabel)} />
                        )}
                      </form.AppField>
                      <FromAddress form={form} verifiedDomains={verifiedDomains} />
                    </Group>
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
            fields: ['content.subject', 'content.previewText'],
            // The preview text is read after the subject in an inbox, so it is written beside it.
            panel: (
              <Stack gap="sm">
                <form.AppField name="content.subject">
                  {(field) => <field.TextField label={t(($) => $.broadcasts.subjectLabel)} />}
                </form.AppField>
                <PreviewTextField form={form} fields={{ previewText: 'content.previewText' }} />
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
            subject: 'content.subject',
            previewText: 'content.previewText',
            style: 'content.style',
            doc: 'content.doc',
          }}
          bound={NOTHING_BOUND}
          warnings={warnings}
          fromTemplate
        />
      </BroadcastShell>
    )
  },
})

function useEmailSendingDomains(
  workspaceId: string,
  effectiveEmail: string,
  throughInbox: boolean,
) {
  const domainsQuery = useQuery(
    siteSendingDomainsListOptions({
      path: { workspaceId },
      query: { pageSize: maxPageSize(zSiteSendingDomainsListQuery) },
    }),
  )
  const verifiedDomains = (domainsQuery.data?.items ?? [])
    .filter((d) => d.verified)
    .map((d) => d.domain)
  const noDomain = domainsQuery.isSuccess && verifiedDomains.length === 0 && !throughInbox

  const effectiveDomain = splitEmail(effectiveEmail).domain
  const unverified =
    domainsQuery.isSuccess &&
    !throughInbox &&
    effectiveDomain !== '' &&
    !verifiedDomains.includes(effectiveDomain)
  return { verifiedDomains, noDomain, unverified, effectiveDomain }
}
