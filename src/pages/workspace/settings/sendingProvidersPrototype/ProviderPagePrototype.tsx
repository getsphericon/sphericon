// PROTOTYPE (throwaway): /settings/sending-providers/$providerId. A lists the Provider's accounts,
// C its senders with the account a column. An account opens its page,
// /…/$providerId/accounts/$accountId.
import { Stack, Text, Title } from '@mantine/core'
import { IconPlus } from '@tabler/icons-react'

import { NotFoundPage } from '../../../../components/NotFoundPage.tsx'
import { QueryBoundary } from '../../../../components/QueryBoundary.tsx'
import { useResourceKind } from '../../../../components/resourceKind.tsx'
import { ButtonLink } from '../../../../components/RouterLink.tsx'
import {
  ProviderAbout,
  SendingProviderLogo,
} from '../../../../components/sending-setup/ProviderHeader.tsx'
import { TableSkeleton } from '../../../../components/Skeletons.tsx'
import { Route as newAccountRoute } from '../../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/new.tsx'
import { Route } from '../../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId.tsx'
import { SettingsFrame } from '../SettingsFrame.tsx'
import { AccountsTable } from './accounts.tsx'
import type { ProviderGroup } from './model.ts'
import { isTelegram } from './model.ts'
import { usePrototypeData } from './parts.tsx'
import { PrototypeVariantSwitcher } from './switcher.tsx'

export function ProviderPagePrototype() {
  return (
    <QueryBoundary fallback={<TableSkeleton />} errorTitle="Could not load">
      <ProviderPage />
      <PrototypeVariantSwitcher />
    </QueryBoundary>
  )
}

function ProviderPage() {
  const kind = useResourceKind('sendingProvider')
  const { workspaceId, providerId } = Route.useParams()
  const { variant } = Route.useSearch()
  const data = usePrototypeData(workspaceId)
  const entry = data.catalog.find((e) => e.providerId === providerId)
  if (!entry) {
    return <NotFoundPage />
  }
  const group: ProviderGroup = data.groups.find((g) => g.providerId === providerId) ?? {
    providerId,
    provider: entry,
    name: entry.displayName,
    accounts: [],
    channels: [],
    senders: 0,
    paused: 0,
    attention: 0,
    sent24h: 0,
  }
  const telegram = isTelegram(group)
  return (
    <Stack>
      <SettingsFrame
        workspaceId={workspaceId}
        kind={kind}
        title={entry.displayName}
        logo={<SendingProviderLogo provider={entry} workspaceId={workspaceId} />}
        renderAdd={() => (
          <ButtonLink
            variant="default"
            leftSection={<IconPlus size={16} />}
            to={newAccountRoute.to}
            params={{ workspaceId, providerId }}
            search={{ variant }}
          >
            {telegram ? 'Add bot' : 'Add account'}
          </ButtonLink>
        )}
      >
        {() => (
          <Stack gap="xl">
              <AccountsTable
                workspaceId={workspaceId}
                group={group}
                variant={variant}
              />
            <Stack gap="xs">
              <Title order={3}>How to connect {entry.displayName}</Title>
              <ProviderAbout workspaceId={workspaceId} provider={entry} />
              {entry.setupInstructions && (
                <Text size="sm" style={{ whiteSpace: 'pre-wrap' }}>
                  {entry.setupInstructions}
                </Text>
              )}
            </Stack>
          </Stack>
        )}
      </SettingsFrame>
    </Stack>
  )
}
