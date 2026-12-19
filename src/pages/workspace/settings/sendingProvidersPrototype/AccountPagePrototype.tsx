// PROTOTYPE (throwaway): /settings/sending-providers/$providerId/accounts/$accountId, the account's
// page (show): today's sections of the account page (access, readiness, Sending domain, business
// details, senders), each edited in place; no /edit page.
import { Group, Stack } from '@mantine/core'
import { useSuspenseQueries } from '@tanstack/react-query'
import { Outlet } from '@tanstack/react-router'

import { QueryBoundary } from '../../../../components/QueryBoundary.tsx'
import { useResourceKind } from '../../../../components/resourceKind.tsx'
import { SendingProviderLogo } from '../../../../components/sending-setup/ProviderHeader.tsx'
import { TableSkeleton } from '../../../../components/Skeletons.tsx'
import {
  siteConnectionsCatalogOptions,
  siteConnectionsGetOptions,
  siteIntegrationsListOptions,
} from '../../../../generated/site/@tanstack/react-query.gen.ts'
import { Route as senderRoute } from '../../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId/senders/$senderId.tsx'
import { Route as newSenderRoute } from '../../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId/senders/new.tsx'
import { Route } from '../../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId.tsx'
import { Route as providerRoute } from '../../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId.tsx'
import { can } from '../../../../utils/permissions.ts'
import { accountSenders } from '../accountSenders.ts'
import { ConnectionActions } from '../ConnectionActions.tsx'
import { AccountSections } from '../sending-account.tsx'
import { SettingsFrame } from '../SettingsFrame.tsx'
import { PrototypeVariantSwitcher } from './switcher.tsx'

export function AccountPagePrototype() {
  return (
    <QueryBoundary fallback={<TableSkeleton />} errorTitle="Could not load">
      <AccountPage />
      <PrototypeVariantSwitcher />
    </QueryBoundary>
  )
}

function AccountPage() {
  const kind = useResourceKind('sendingProvider')
  const { workspaceId, providerId, accountId } = Route.useParams()
  const { variant } = Route.useSearch()
  const navigate = Route.useNavigate()
  const path = { workspaceId }
  const [{ data: connection }, { data: catalog }, { data: senders }] = useSuspenseQueries({
    queries: [
      siteConnectionsGetOptions({ path: { ...path, id: accountId } }),
      siteConnectionsCatalogOptions({ path }),
      siteIntegrationsListOptions({ path }),
    ],
  })
  const provider = catalog.find((entry) => entry.providerId === connection.providerId)
  return (
    <Stack>
      <SettingsFrame
        workspaceId={workspaceId}
        kind={kind}
        title={connection.name}
        logo={provider && <SendingProviderLogo provider={provider} workspaceId={workspaceId} />}
        renderAdd={(workspace) => (
          <Group gap="xs">
            <ConnectionActions
              workspaceId={workspaceId}
              connection={connection}
              canManage={can(workspace, 'integrations:manage')}
              accessOnPage
              menuLabel="Account actions"
              onDelete={() =>
                void navigate({
                  to: providerRoute.to,
                  params: { workspaceId, providerId },
                  search: { variant },
                })
              }
            />
          </Group>
        )}
      >
        {(workspace) => (
          <AccountSections
            workspace={workspace}
            connection={connection}
            provider={provider}
            senders={accountSenders(senders, connection.id)}
            onOpenSender={(sender) =>
              void navigate({
                to: senderRoute.to,
                params: { workspaceId, providerId, accountId, senderId: sender.id },
                search: { variant },
              })
            }
            onAddSender={() =>
              void navigate({
                to: newSenderRoute.to,
                params: { workspaceId, providerId, accountId },
                search: { variant },
              })
            }
          />
        )}
      </SettingsFrame>
      <Outlet />
    </Stack>
  )
}
