import { Alert, Button, Group, Menu, Select, Stack, TextInput } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { EmailContentFields, PreviewTextField } from '../../../components/EmailContentFields.tsx'
import { LintWarnings } from '../../../components/LintWarnings.tsx'
import { PostalAddressNotice } from '../../../components/PostalAddressNotice.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import { blurOf, shownError } from '../../../forms/fieldState.ts'
import { withForm } from '../../../forms/useAppForm.ts'
import {
  siteSendingDomainsListOptions,
  siteTemplatesGetOptions,
  siteTemplatesListOptions,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { LintFinding } from '../../../generated/site/types.gen.ts'
import {
  zSiteSendingDomainsListQuery,
  zSiteTemplatesListQuery,
  zSiteUpdateEmailBroadcastInput,
} from '../../../generated/site/zod.gen.ts'
import { useConfirmation } from '../../../hooks/useConfirmation.tsx'
import { useResourceMutation } from '../../../hooks/useResourceMutation.ts'
import { Route as workspaceRoute } from '../../../routes/workspaces/$workspaceId/route.tsx'
import { Route as domainsRoute } from '../../../routes/workspaces/$workspaceId/settings/domains.tsx'
import { maxPageSize } from '../../../utils/bounds.ts'
import { joinEmail, splitEmail } from '../../../utils/emailAddress.ts'
import { NOTHING_BOUND } from '../../../utils/mergeTags.ts'
import {
  BASICS,
  BroadcastShell,
  checklistProps,
  chosenIntegration,
  INTEGRATION,
  IntegrationSelect,
  useIntegrations,
} from '../BroadcastForm.tsx'
import type { ChecklistProps } from '../BroadcastForm.tsx'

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
    style: {
      backgroundColor: '',
      textColor: '',
      accentColor: '',
      buttonTextColor: '',
      headingFont: '',
      bodyFont: '',
      buttonRadius: 0,
    },
    fromName: '',
    fromEmail: '',
    doc: null,
  },
  segmentId: null,
  integrationId: null,
}

// What the edit page hands the form besides the checklist's: the lint's warnings of the Broadcast as
// stored.
interface EmailFormProps extends ChecklistProps {
  warnings: LintFinding[] | undefined
}
const formProps: EmailFormProps = { ...checklistProps, warnings: undefined }

// The From's address, shown as its local part beside a domain picked from the verified Sending
// domains (ADR 0010): a widget's own shape. The field is the address as the contract writes it,
// which the server trims and checks; a saved From whose domain lost verification stays visible,
// marked, so the reason for a hold can be seen.
const FromAddress = withForm({
  defaultValues: blankEmail,
  validators: { onChange: emailBroadcastUpdate },
  props: { verifiedDomains: [] as string[] },
  render: function Render({ form, verifiedDomains }) {
    const { t } = useTranslation()
    // The domain picked while no local part is typed, which the address cannot hold yet.
    const [chosenDomain, setChosenDomain] = useState('')
    return (
      <form.Field name="content.fromEmail">
        {(field) => {
          const { local, domain: savedDomain } = splitEmail(field.state.value)
          const domain = savedDomain || chosenDomain || (verifiedDomains[0] ?? '')
          const unverified = savedDomain !== '' && !verifiedDomains.includes(savedDomain)
          const options = [
            ...verifiedDomains.map((d) => ({ value: d, label: d })),
            ...(unverified
              ? [
                  {
                    value: savedDomain,
                    label: t(($) => $.broadcasts.fromNotVerified, { domain: savedDomain }),
                  },
                ]
              : []),
          ]
          // An empty local part is an empty From: the Integration's default.
          const setFrom = (nextLocal: string, nextDomain: string) => {
            setChosenDomain(nextDomain)
            field.handleChange(joinEmail(nextLocal, nextDomain))
          }
          return (
            <>
              <TextInput
                label={t(($) => $.broadcasts.fromEmailLabel)}
                name={field.name}
                disabled={options.length === 0}
                value={local}
                onChange={(event) => setFrom(event.currentTarget.value, domain)}
                onBlur={blurOf(field)}
                error={shownError(field.state.meta)}
              />
              <Select
                label={t(($) => $.broadcasts.fromDomainLabel)}
                data={options}
                value={domain}
                disabled={options.length === 0}
                allowDeselect={false}
                onChange={(next) => setFrom(local, next ?? '')}
              />
            </>
          )
        }}
      </form.Field>
    )
  },
})

// The editor of an email Broadcast: the shared checklist, its From, subject and message, and the
// lint's warnings of what is stored. It reaches every Contact of the Segment with an address, so the
// Send cap counts the Segment's match.
export const EmailBroadcastForm = withForm({
  defaultValues: blankEmail,
  validators: { onChange: emailBroadcastUpdate },
  props: formProps,
  render: function Render({ form, ...props }) {
    const { t } = useTranslation()
    const { workspaceId } = workspaceRoute.useParams()
    const confirm = useConfirmation()
    const queryClient = useQueryClient()
    const content = useSelector(form.store, (state) => state.values.content)
    const integrationId = useSelector(form.store, (state) => state.values.integrationId)
    const integrations = useIntegrations('email')
    const chosen = chosenIntegration(integrations, integrationId)

    const domainsQuery = useQuery(
      siteSendingDomainsListOptions({
        path: { workspaceId },
        query: { pageSize: maxPageSize(zSiteSendingDomainsListQuery) },
      }),
    )
    const verifiedDomains = (domainsQuery.data?.items ?? [])
      .filter((d) => d.verified)
      .map((d) => d.domain)
    const noDomain = domainsQuery.isSuccess && verifiedDomains.length === 0

    const templates =
      useQuery(
        siteTemplatesListOptions({
          path: { workspaceId },
          query: { pageSize: maxPageSize(zSiteTemplatesListQuery) },
        }),
      ).data?.items ?? []

    // A copy, never a reference (ADR 0003): the Template as it is stored now is read, and its
    // subject, preview text, style and document are written into the form; editing the Template
    // afterwards changes nothing here. The editor reads its document once when it mounts: the
    // copy's answer mounts it again (its key below).
    const copy = useResourceMutation({
      mutation: {
        mutationFn: async (id: string) =>
          queryClient.query({
            ...siteTemplatesGetOptions({ path: { workspaceId, id } }),
            staleTime: 0,
          }),
      },
      invalidate: false,
      errorTitle: t(($) => $.alerts.templateLoadErrorTitle),
      onDone: (tpl) => {
        form.setFieldValue('content', {
          ...form.getFieldValue('content'),
          ...(tpl.subject && { subject: tpl.subject }),
          previewText: tpl.previewText,
          style: tpl.style,
          doc: tpl.doc,
        })
      },
    })

    const { fromName, fromEmail, subject } = content
    const savedDomain = splitEmail(fromEmail).domain

    // It replaces what is written, so a message that has content asks first.
    const applyTemplate = (id: string, name: string) => {
      if (content.doc === null) {
        copy.mutate(id)
        return
      }
      confirm({
        title: t(($) => $.broadcasts.templateReplace.title),
        description: t(($) => $.broadcasts.templateReplace.description, { template: name }),
        confirmLabel: t(($) => $.broadcasts.templateReplace.confirm),
        destructive: true,
        onConfirm: () => copy.mutate(id),
      })
    }

    // Who it is from, as an inbox shows it; without a From, whose default it takes.
    const fromSummary = () => {
      if (fromEmail) {
        return fromName ? `${fromName} <${fromEmail}>` : fromEmail
      }
      if (chosen) {
        return t(($) => $.broadcasts.checklist.fromIntegration, { integration: chosen })
      }
      return t(($) => $.broadcasts.checklist.fromDefault)
    }

    const templateMenu =
      templates.length > 0 ? (
        <Menu position="bottom-start">
          <Menu.Target>
            <Button variant="default" size="xs" loading={copy.isPending}>
              {t(($) => $.broadcasts.useTemplate)}
            </Button>
          </Menu.Target>
          <Menu.Dropdown>
            {templates.map((tpl) => (
              <Menu.Item key={tpl.id} onClick={() => applyTemplate(tpl.id, tpl.name)}>
                {tpl.name}
              </Menu.Item>
            ))}
          </Menu.Dropdown>
        </Menu>
      ) : null

    return (
      <BroadcastShell
        form={form}
        fields={BASICS}
        {...props}
        note={t(($) => $.broadcasts.segmentNote)}
        notice={<PostalAddressNotice workspaceId={workspaceId} />}
        from={{
          summary: fromSummary(),
          warn: (savedDomain !== '' && !verifiedDomains.includes(savedDomain)) || noDomain,
          fields: ['content.fromName', 'content.fromEmail', 'integrationId'],
          panel: (
            <Stack gap="sm">
              <Group grow align="flex-start">
                <form.AppField name="content.fromName">
                  {(field) => <field.TextField label={t(($) => $.broadcasts.fromNameLabel)} />}
                </form.AppField>
                <FromAddress form={form} verifiedDomains={verifiedDomains} />
              </Group>
              {noDomain ? (
                <Alert color="blue" variant="light">
                  {t(($) => $.broadcasts.fromNoDomain)}{' '}
                  <AnchorLink to={domainsRoute.to} params={{ workspaceId }}>
                    {t(($) => $.broadcasts.fromNoDomainLink)}
                  </AnchorLink>
                </Alert>
              ) : null}
              <IntegrationSelect form={form} fields={INTEGRATION} integrations={integrations} />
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
          key={copy.data === undefined ? 'read' : copy.submittedAt}
          form={form}
          fields={{
            previewText: 'content.previewText',
            style: 'content.style',
            doc: 'content.doc',
          }}
          bound={NOTHING_BOUND}
          actions={templateMenu}
        />
        <LintWarnings warnings={props.warnings} />
      </BroadcastShell>
    )
  },
})
