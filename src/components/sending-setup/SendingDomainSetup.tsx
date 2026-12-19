import { Alert, Button, Code, Group, Stack, Text } from '@mantine/core'
import { useQueryClient, useSuspenseQuery } from '@tanstack/react-query'
import { Trans, useTranslation } from 'react-i18next'

import { siteSendingDomainsCreateMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteWorkspaceResource } from '../../generated/site/types.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { useVerifySendingDomain } from '../../hooks/useVerifySendingDomain.ts'
import { hasErrorStatus } from '../../utils/apiErrors.ts'
import { can } from '../../utils/permissions.ts'
import { SendingDomainRecords } from '../sending-domains/SendingDomainRecordsModal.tsx'
import { SendingDomainStatus } from '../sending-domains/SendingDomainStatus.tsx'
import { senderDomainOptions } from './senderDomain.ts'
import { SetupSection } from './SetupSection.tsx'

// The Sending domain of one or more senders: its DNS records and their verification. A verified
// domain is one line, and every sender on it shares it; one whose verification was lost is to do
// again.
export function SendingDomainSetup({
  workspace,
  domain,
}: {
  workspace: SiteWorkspaceResource
  domain: string
}) {
  const { t } = useTranslation()
  const client = useQueryClient()
  const workspaceId = workspace.id
  const options = senderDomainOptions(workspaceId, domain)
  const { data: record, isFetching } = useSuspenseQuery(options)
  const canEdit = can(workspace, 'sending_domains:manage')
  const create = useResourceMutation({
    mutation: siteSendingDomainsCreateMutation(),
    successMessage: t(($) => $.settings.sendingDomains.saved),
    errorTitle: t(($) => $.settings.sendingDomains.createError),
    // If another admin added the domain, the refused write rereads the match before this runs.
    handleError: (error) =>
      hasErrorStatus(error, [409]) && Boolean(client.getQueryData(options.queryKey)?.items.length),
  })
  const verify = useVerifySendingDomain()
  const checkedWithoutDkim = record?.lastCheckedAt && !record.verificationLostAt
  return (
    <SetupSection
      title={t(($) => $.settings.sendingProviders.setup.domainTitle, { domain })}
      done={record?.verified === true}
      doneText={
        <Trans
          t={t}
          i18nKey={($) => $.settings.sendingProviders.setup.domainVerified}
          values={{ domain }}
          components={{ code: <Code /> }}
        />
      }
    >
      <Stack>
        {record && (
          <Group gap="xs">
            <Text>{domain}</Text>
            <SendingDomainStatus record={record} />
          </Group>
        )}
        {!canEdit && (
          <Alert>{t(($) => $.settings.sendingProviders.domainPermissionRequired)}</Alert>
        )}
        {record && <SendingDomainRecords record={record} />}
        {checkedWithoutDkim && (
          <Alert color="yellow" title={t(($) => $.settings.sendingDomains.notVerifiedTitle)}>
            {t(($) => $.settings.sendingDomains.notVerifiedYet)}
          </Alert>
        )}
        {canEdit && (
          <Group>
            {record ? (
              <Button
                loading={verify.isPending}
                onClick={() => verify.mutate({ path: { workspaceId, id: record.id } })}
              >
                {t(($) => $.settings.sendingDomains.verifyNow)}
              </Button>
            ) : (
              <Button
                disabled={isFetching}
                loading={create.isPending}
                onClick={() =>
                  create.mutate({
                    path: { workspaceId },
                    body: { domain, defaultReplyTo: null },
                  })
                }
              >
                {t(($) => $.settings.sendingDomains.create)}
              </Button>
            )}
          </Group>
        )}
      </Stack>
    </SetupSection>
  )
}
