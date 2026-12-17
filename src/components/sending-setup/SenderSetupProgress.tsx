import { Alert, Button, Group, Stack, Text, Title } from '@mantine/core'
import { useQueryClient, useSuspenseQueries } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { siteSendingDomainsCreateMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteIntegrationResource } from '../../generated/site/types.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { useVerifySendingDomain } from '../../hooks/useVerifySendingDomain.ts'
import { hasErrorStatus } from '../../utils/apiErrors.ts'
import { can } from '../../utils/permissions.ts'
import { workspaceOptions } from '../../utils/workspace.ts'
import { SendingDomainRecords } from '../sending-domains/SendingDomainRecordsModal.tsx'
import { SendingDomainStatus } from '../sending-domains/SendingDomainStatus.tsx'
import { EmailSenderSetupDetails } from './EmailSenderSetupDetails.tsx'
import { senderDomainOptions } from './senderDomain.ts'
import { SenderFeedbackStep } from './SenderFeedbackStep.tsx'
import { missingSenderFeedback, senderSetupOptions } from './senderSetup.ts'
import type { EmailSendingUse } from './senderSetup.ts'

export function SenderSetupProgress({
  workspaceId,
  sender,
  domain,
  intendedUse,
  testOnly,
  onDone,
}: {
  workspaceId: string
  sender: SiteIntegrationResource
  domain: string
  intendedUse: EmailSendingUse | undefined
  testOnly: boolean | undefined
  onDone: (sender: SiteIntegrationResource) => void
}) {
  const { t } = useTranslation()
  const [feedbackComplete, setFeedbackComplete] = useState(false)
  const client = useQueryClient()
  const path = { workspaceId }
  const domainOptions = senderDomainOptions(workspaceId, domain)
  const [{ data: record, isFetching }, { data: workspace }, { data: setup }] = useSuspenseQueries({
    queries: [domainOptions, workspaceOptions(workspaceId), senderSetupOptions(workspaceId)],
  })
  const canEdit = workspace !== undefined && can(workspace, 'sending_domains:manage')
  const create = useResourceMutation({
    mutation: siteSendingDomainsCreateMutation(),
    successMessage: t(($) => $.settings.sendingDomains.saved),
    errorTitle: t(($) => $.settings.sendingDomains.createError),
    // If another admin added the domain, the refused write rereads the match before this runs.
    handleError: (error) =>
      hasErrorStatus(error, [409]) &&
      Boolean(client.getQueryData(domainOptions.queryKey)?.items.length),
  })
  const verify = useVerifySendingDomain()
  const finish = () => onDone(sender)

  if (record?.verified && workspace) {
    const needsFeedback = missingSenderFeedback(sender)
    const showFeedback =
      needsFeedback && sender.inboundAdapters.length > 0 && !testOnly && !feedbackComplete
    return (
      <Stack>
        <Group>
          <Text>{record.domain}</Text>
          <SendingDomainStatus record={record} />
        </Group>
        {showFeedback ? (
          <SenderFeedbackStep
            workspaceId={workspaceId}
            sender={sender}
            onDone={() => setFeedbackComplete(true)}
          />
        ) : (
          <EmailSenderSetupDetails
            workspace={workspace}
            sender={sender}
            readiness={setup.senders.find(({ id }) => id === sender.id)}
            intendedUse={intendedUse}
            onDone={finish}
          />
        )}
      </Stack>
    )
  }

  const missingDkim = record?.lastCheckedAt && !record.verificationLostAt
  return (
    <Stack>
      {'from' in sender.config && <Text>{sender.config.from}</Text>}
      <Group>
        <Title order={3}>{domain}</Title>
        {record && <SendingDomainStatus record={record} />}
      </Group>
      {!canEdit && <Alert>{t(($) => $.settings.sendingProviders.domainPermissionRequired)}</Alert>}
      {record && <SendingDomainRecords record={record} />}
      {missingDkim && (
        <Alert color="yellow" title={t(($) => $.settings.sendingDomains.notVerifiedTitle)}>
          {t(($) => $.settings.sendingDomains.notVerifiedYet)}
        </Alert>
      )}
      <Group justify="flex-end">
        <Button variant="default" onClick={finish}>
          {t(($) => $.settings.sendingProviders.finishLater)}
        </Button>
        {canEdit && record && (
          <Button
            loading={verify.isPending}
            onClick={() => verify.mutate({ path: { workspaceId, id: record.id } })}
          >
            {t(($) => $.settings.sendingDomains.verifyNow)}
          </Button>
        )}
        {canEdit && !record && (
          <Button
            disabled={isFetching}
            loading={create.isPending}
            onClick={() => create.mutate({ path, body: { domain, defaultReplyTo: null } })}
          >
            {t(($) => $.settings.sendingDomains.create)}
          </Button>
        )}
      </Group>
    </Stack>
  )
}
