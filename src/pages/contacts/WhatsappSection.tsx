import { Button, Group, Menu, Stack, Text } from '@mantine/core'
import { useClipboard } from '@mantine/hooks'
import { IconChevronDown } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { Icon } from '../../components/Icon.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import type { SiteIntegrationResource } from '../../generated/site-orval/models.ts'
import { getSiteContactConsentsGetQueryOptions } from '../../generated/site-orval/site-consent/site-consent.ts'
import { getSiteIntegrationsListQueryOptions } from '../../generated/site-orval/site-integrations/site-integrations.ts'
import { useSiteWhatsAppCreateStartLink } from '../../generated/site-orval/site-whatsapp/site-whatsapp.ts'
import { useOptOutVias } from '../../hooks/useConsentLabels.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { channelConsent } from './channelConsent.ts'
import { ConfirmationList } from './ConfirmationList.tsx'
import { ConsentHistory, PastConsent } from './ConsentHistory.tsx'
import { SendingSourceName } from './consentNames.tsx'
import { RecordOptOut } from './RecordOptOut.tsx'

interface Props {
  workspaceId: string
  contactId: string
}

// Whether the contact's phone may be messaged on WhatsApp (ADR 0077): the number is confirmed,
// opted out or neither, as the WhatsApp entry of the contact's consent read says, with how the
// person opted out and the number's Consent history. Consent is recorded through the API or an
// import; an opt-out that reached the Workspace by another route is recorded here. A contact without
// a phone has no state to show: only the history of a number it had, when one is kept, and the
// action that issues the start link, by which the person's own START brings their number.
export function WhatsappSection({ workspaceId, contactId }: Props) {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  const consent = useQuery(getSiteContactConsentsGetQueryOptions(workspaceId, contactId))
  const optOutVias = useOptOutVias()

  const integrations = useQuery(getSiteIntegrationsListQueryOptions(workspaceId))
  const numbers = (integrations.data ?? []).filter((i) => i.channel === 'whatsapp' && i.enabled)

  const whatsapp = channelConsent(consent.data, 'whatsapp')
  // The entry of a contact without a phone or a history may be missing: the link is still offered.
  if (!consent.data || (!whatsapp && numbers.length === 0)) {
    return null
  }
  const copyLink = <CopyLink workspaceId={workspaceId} contactId={contactId} numbers={numbers} />
  if (!whatsapp || whatsapp.destination === null) {
    const history = whatsapp?.history ?? []
    if (numbers.length === 0) {
      return (
        <PastConsent
          title={t(($) => $.contacts.whatsappTitle)}
          workspaceId={workspaceId}
          names={consent.data}
          history={history}
        />
      )
    }
    return (
      <Stack>
        <PageHeader order={2} title={t(($) => $.contacts.whatsappTitle)}>
          {copyLink}
        </PageHeader>
        <ConsentHistory workspaceId={workspaceId} names={consent.data} history={history} />
      </Stack>
    )
  }
  // An opt-out of everything says it all; else each source left on the Preference page is named.
  const stop = whatsapp.optOuts.find(({ sendingSource }) => sendingSource.kind === 'everything')

  return (
    <Stack>
      <PageHeader order={2} title={t(($) => $.contacts.whatsappTitle)}>
        <Group gap="xs">
          {copyLink}
          <RecordOptOut workspaceId={workspaceId} contactId={contactId} entry={whatsapp} />
        </Group>
      </PageHeader>
      {stop ? (
        <Stack gap={0}>
          <Text c="red" size="sm">
            {t(($) => $.contacts.whatsappOptedOut, { at: formatDateTime(stop.optedOutAt) })}
          </Text>
          {stop.via ? (
            <Text c="dimmed" size="sm">
              {t(($) => $.contacts.smsOptOutVia, { via: optOutVias[stop.via] })}
            </Text>
          ) : null}
        </Stack>
      ) : (
        whatsapp.optOuts.map(({ sendingSource, optedOutAt }) => (
          <Text
            key={`${sendingSource.kind} ${sendingSource.automationId ?? sendingSource.topicId ?? ''}`}
            c="red"
            size="sm"
          >
            {t(($) => $.contacts.whatsappOptedOutOfSome, { at: formatDateTime(optedOutAt) })}{' '}
            <SendingSourceName
              workspaceId={workspaceId}
              names={consent.data}
              source={sendingSource}
            />
          </Text>
        ))
      )}
      {whatsapp.confirmation ? (
        <ConfirmationList
          confirmation={whatsapp.confirmation}
          confirmedAtLabel={t(($) => $.contacts.smsConfirmedAt)}
        />
      ) : (
        <Text c="dimmed" size="sm">
          {t(($) => $.contacts.whatsappNoConsent)}
        </Text>
      )}
      <ConsentHistory workspaceId={workspaceId} names={consent.data} history={whatsapp.history} />
    </Stack>
  )
}

// CopyLink issues the contact's start link and copies it. With several numbers the control opens a
// menu of them: a chevron at its right says so.
function CopyLink({
  workspaceId,
  contactId,
  numbers,
}: Props & { numbers: SiteIntegrationResource[] }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const clipboard = useClipboard()
  const issue = useSiteWhatsAppCreateStartLink({
    mutation: {
      meta: { invalidates: false },
      onSuccess: (link) => {
        actionFeedback.success(t(($) => $.contacts.whatsappLinkCopied))
        return clipboard.copy(link.url)
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.contacts.whatsappLinkErrorTitle),
        ),
    },
  })
  const copy = (integrationId: string) =>
    issue.mutate({ workspaceId, contactId, data: { integrationId } })
  const [first, ...others] = numbers

  if (!first) {
    return null
  }
  if (others.length === 0) {
    return (
      <Button variant="default" loading={issue.isPending} onClick={() => copy(first.id)}>
        {t(($) => $.contacts.whatsappCopyLink)}
      </Button>
    )
  }
  return (
    <Menu position="bottom-end">
      <Menu.Target>
        <Button
          variant="default"
          rightSection={<Icon icon={IconChevronDown} />}
          loading={issue.isPending}
        >
          {t(($) => $.contacts.whatsappCopyLink)}
        </Button>
      </Menu.Target>
      <Menu.Dropdown>
        {numbers.map((number) => (
          <Menu.Item key={number.id} onClick={() => copy(number.id)}>
            {number.name}
          </Menu.Item>
        ))}
      </Menu.Dropdown>
    </Menu>
  )
}
