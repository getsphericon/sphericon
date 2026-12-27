import { Group, Stack, Text } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../../components/PageHeader.tsx'
import { getSiteContactConsentsGetQueryOptions } from '../../generated/site-orval/site-consent/site-consent.ts'
import { useOptOutVias } from '../../hooks/useConsentLabels.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { channelConsent } from './channelConsent.ts'
import { ConfirmationList } from './ConfirmationList.tsx'
import { ConsentHistory, PastConsent } from './ConsentHistory.tsx'
import { RecordOptOut } from './RecordOptOut.tsx'

interface Props {
  workspaceId: string
  contactId: string
}

// Whether the contact's phone may be messaged on WhatsApp (ADR 0077): the number is confirmed,
// opted out or neither, as the WhatsApp entry of the contact's consent read says, with how the
// person opted out and the number's Consent history. Consent is recorded through the API or an
// import; an opt-out that reached the Workspace by another route is recorded here. A contact without
// a phone has nothing to show but the history of a number it had, when one is kept.
export function WhatsappSection({ workspaceId, contactId }: Props) {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  const consent = useQuery(getSiteContactConsentsGetQueryOptions(workspaceId, contactId))
  const optOutVias = useOptOutVias()

  const whatsapp = channelConsent(consent.data, 'whatsapp')
  if (!whatsapp || !consent.data) {
    return null
  }
  if (whatsapp.destination === null) {
    return (
      <PastConsent
        title={t(($) => $.contacts.whatsappTitle)}
        workspaceId={workspaceId}
        names={consent.data}
        history={whatsapp.history}
      />
    )
  }
  // The opt-out of everything, else the first of the sources left on the Preference page.
  const stop =
    whatsapp.optOuts.find(({ sendingSource }) => sendingSource.kind === 'everything') ??
    whatsapp.optOuts[0]

  return (
    <Stack>
      <PageHeader order={2} title={t(($) => $.contacts.whatsappTitle)}>
        <Group gap="xs">
          <RecordOptOut workspaceId={workspaceId} contactId={contactId} entry={whatsapp} />
        </Group>
      </PageHeader>
      {stop?.sendingSource.kind === 'everything' ? (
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
      ) : null}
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
