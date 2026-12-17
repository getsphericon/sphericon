import { Alert, Stack, Title } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { SiteWorkspaceResource } from '../../generated/site/types.gen.ts'
import { can } from '../../utils/permissions.ts'
import { QueryBoundary } from '../QueryBoundary.tsx'
import { BlockSkeleton } from '../Skeletons.tsx'
import { ConsentStatementSection } from '../workspace-settings/ConsentStatementSection.tsx'
import { WorkspaceForm } from '../workspace-settings/WorkspaceForm.tsx'
import { SetupSection } from './SetupSection.tsx'

// The business details marketing email needs, shown for email senders only: the Workspace's postal
// address and its Consent statement. They belong to the Workspace, so every sender shares them.
export function BusinessDetailsSetup({
  workspace,
  needsPostalAddress,
  needsConsent,
  headingOrder,
}: {
  workspace: SiteWorkspaceResource
  needsPostalAddress: boolean
  needsConsent: boolean
  headingOrder: 2 | 3
}) {
  const { t } = useTranslation()
  const subheading = headingOrder === 2 ? 3 : 4
  return (
    <SetupSection
      title={t(($) => $.settings.sendingProviders.setup.businessDetailsTitle)}
      headingOrder={headingOrder}
      done={!needsPostalAddress && !needsConsent}
      doneText={t(($) => $.settings.sendingProviders.setup.businessDetailsDone)}
    >
      {needsPostalAddress && (
        <Stack>
          <Title order={subheading}>{t(($) => $.settings.postalAddressLabel)}</Title>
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
      {needsConsent && <ConsentStatementSection workspace={workspace} headingOrder={subheading} />}
    </SetupSection>
  )
}
