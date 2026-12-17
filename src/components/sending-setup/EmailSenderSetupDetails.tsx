import { Alert, Button, Group, Radio, Stack, Title } from '@mantine/core'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { siteIntegrationsTestSendMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  SiteSetupSender,
  SiteIntegrationResource,
  SiteWorkspaceResource,
} from '../../generated/site/types.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { can } from '../../utils/permissions.ts'
import { QueryBoundary } from '../QueryBoundary.tsx'
import { BlockSkeleton } from '../Skeletons.tsx'
import { ConsentStatementSection } from '../workspace-settings/ConsentStatementSection.tsx'
import { WorkspaceForm } from '../workspace-settings/WorkspaceForm.tsx'
import { missingSenderFeedback } from './senderSetup.ts'
import type { EmailSendingUse } from './senderSetup.ts'

export function EmailSenderSetupDetails({
  workspace,
  sender,
  readiness,
  intendedUse,
  onDone,
}: {
  workspace: SiteWorkspaceResource
  sender: SiteIntegrationResource
  readiness: SiteSetupSender | undefined
  intendedUse: EmailSendingUse | undefined
  onDone: () => void
}) {
  const { t } = useTranslation()
  const [selectedUse, setSelectedUse] = useState<EmailSendingUse>('marketing')
  const effectiveUse = intendedUse ?? selectedUse
  const marketing = effectiveUse === 'marketing'
  const ready = marketing ? readiness?.status === 'ready' : readiness?.transactionalReady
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
      <ReadinessRequirements workspace={workspace} readiness={readiness} marketing={marketing} />
      {ready && (
        <Alert color="green">
          {effectiveUse === 'marketing'
            ? t(($) => $.settings.sendingProviders.emailSetupDetails.marketingReady)
            : t(($) => $.settings.sendingProviders.emailSetupDetails.transactionalReady)}
        </Alert>
      )}
      {missingSenderFeedback(sender) && (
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
        {ready && can(workspace, 'integrations:manage') && (
          <Button
            variant="default"
            loading={test.isPending}
            onClick={() => test.mutate({ path: { workspaceId: workspace.id, id: sender.id } })}
          >
            {t(($) => $.settings.sendingProviders.emailSetupDetails.sendTest)}
          </Button>
        )}
        <Button disabled={test.isPending} onClick={onDone}>
          {ready
            ? t(($) => $.settings.sendingProviders.finishSetup)
            : t(($) => $.settings.sendingProviders.finishLater)}
        </Button>
      </Group>
    </Stack>
  )
}

function ReadinessRequirements({
  workspace,
  readiness,
  marketing,
}: {
  workspace: SiteWorkspaceResource
  readiness: SiteSetupSender | undefined
  marketing: boolean
}) {
  const { t } = useTranslation()
  const hold = readiness?.routeHold
  return (
    <>
      {!readiness?.routeReady && (
        <Alert color="red">
          {hold
            ? t(($) => $.holdReasons[hold])
            : t(($) => $.settings.sendingProviders.emailSetupDetails.routeUnavailable)}
        </Alert>
      )}
      {!marketing && readiness?.routeReady && !readiness.transactionalReady && (
        <Alert color="yellow">
          {t(($) => $.settings.sendingProviders.emailSetupDetails.transactionalDefaultRequired)}
        </Alert>
      )}
      {marketing && readiness?.needsPostalAddress && (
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
      {marketing && readiness?.needsConsent && <ConsentStatementSection workspace={workspace} />}
    </>
  )
}
