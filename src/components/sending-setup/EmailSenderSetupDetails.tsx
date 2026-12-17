import { Alert, Button, Group, Radio, Stack, Title } from '@mantine/core'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { siteIntegrationsTestSendMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  ConnectionResource,
  SendingDomainResource,
  SiteIntegrationResource,
  SiteWorkspaceResource,
} from '../../generated/site/types.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { can } from '../../utils/permissions.ts'
import { QueryBoundary } from '../QueryBoundary.tsx'
import { BlockSkeleton } from '../Skeletons.tsx'
import { ConsentStatementSection } from '../workspace-settings/ConsentStatementSection.tsx'
import { WorkspaceForm } from '../workspace-settings/WorkspaceForm.tsx'
import { emailSenderReadiness } from './emailSenderReadiness.ts'
import type { EmailSendingUse } from './emailSenderReadiness.ts'

export function EmailSenderSetupDetails({
  workspace,
  sender,
  connection,
  domain,
  intendedUse,
  onDone,
}: {
  workspace: SiteWorkspaceResource
  sender: SiteIntegrationResource
  connection: ConnectionResource | undefined
  domain: SendingDomainResource
  intendedUse: EmailSendingUse | undefined
  onDone: () => void
}) {
  const { t } = useTranslation()
  const [selectedUse, setSelectedUse] = useState<EmailSendingUse>('marketing')
  const effectiveUse = intendedUse ?? selectedUse
  const readiness = emailSenderReadiness({
    workspace,
    sender,
    connection,
    domain,
    intendedUse: effectiveUse,
  })
  const test = useResourceMutation({
    mutation: siteIntegrationsTestSendMutation(),
    errorTitle: t(($) => $.settings.sendingProviders.emailSetupDetails.testError),
    invalidate: false,
  })
  const result = test.data
  return (
    <Stack>
      {intendedUse === undefined && (
        <Radio.Group
          label={t(($) => $.settings.sendingProviders.emailSetupDetails.intendedUse)}
          value={selectedUse}
          onChange={(value) =>
            setSelectedUse(value === 'transactional' ? 'transactional' : 'marketing')
          }
        >
          <Group>
            <Radio
              value="marketing"
              label={t(($) => $.settings.sendingProviders.emailSetupDetails.marketing)}
            />
            <Radio
              value="transactional"
              label={t(($) => $.settings.sendingProviders.emailSetupDetails.transactional)}
            />
          </Group>
        </Radio.Group>
      )}
      {!readiness.routeReady && (
        <Alert color="red">
          {t(($) => $.settings.sendingProviders.emailSetupDetails.routeUnavailable)}
        </Alert>
      )}
      {readiness.needsPostalAddress && (
        <Stack>
          <Title order={4}>{t(($) => $.settings.postalAddressLabel)}</Title>
          {can(workspace, 'workspace:update') ? (
            <QueryBoundary
              fallback={<BlockSkeleton />}
              errorTitle={t(($) => $.settings.loadErrorTitle)}
            >
              <WorkspaceForm workspaceId={workspace.id} setting="postalAddress" saved={undefined} />
            </QueryBoundary>
          ) : (
            <Alert color="yellow">
              {t(($) => $.settings.sendingProviders.emailSetupDetails.postalAddressPermission)}
            </Alert>
          )}
        </Stack>
      )}
      {readiness.needsConsent && <ConsentStatementSection workspace={workspace} />}
      {readiness.ready && (
        <Alert color="green">
          {effectiveUse === 'marketing'
            ? t(($) => $.settings.sendingProviders.emailSetupDetails.marketingReady)
            : t(($) => $.settings.sendingProviders.emailSetupDetails.transactionalReady)}
        </Alert>
      )}
      {readiness.missingFeedback && (
        <Alert color="yellow">{t(($) => $.settings.integrations.feedback.missing)}</Alert>
      )}
      {result && (
        <Alert color={result.sender === 'system' ? 'yellow' : 'green'}>
          {result.sender === 'system'
            ? t(($) => $.settings.sendingProviders.emailSetupDetails.testSentSystem, {
                from: result.from,
              })
            : t(($) => $.settings.sendingProviders.emailSetupDetails.testSent, {
                from: result.from,
              })}
        </Alert>
      )}
      <Group justify="flex-end">
        {readiness.ready && can(workspace, 'integrations:manage') && (
          <Button
            variant="default"
            loading={test.isPending}
            onClick={() => test.mutate({ path: { workspaceId: workspace.id, id: sender.id } })}
          >
            {t(($) => $.settings.sendingProviders.emailSetupDetails.sendTest)}
          </Button>
        )}
        <Button disabled={test.isPending} onClick={onDone}>
          {readiness.ready
            ? t(($) => $.settings.sendingProviders.finishSetup)
            : t(($) => $.settings.sendingProviders.finishLater)}
        </Button>
      </Group>
    </Stack>
  )
}
