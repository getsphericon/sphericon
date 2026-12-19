// PROTOTYPE (throwaway): a Provider's accounts in a table; a row opens the account's page.
import { Badge, EmptyState, Group, Stack, Text } from '@mantine/core'
import type { DataGridColumnDef } from '@mantine/data-grid'
import { linkOptions } from '@tanstack/react-router'

import { DataTable } from '../../../../components/DataTable.tsx'
import { ButtonLink } from '../../../../components/RouterLink.tsx'
import { Route as newAccountRoute } from '../../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/new.tsx'
import { Route as accountRoute } from '../../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId.tsx'
import type { Account, ProviderGroup } from './model.ts'
import { channelLabel, isTelegram, senderAddress } from './model.ts'
import { AccountMenu, AccountStatus } from './parts.tsx'

export function AccountsTable({
  workspaceId,
  group,
  variant,
}: {
  workspaceId: string
  group: ProviderGroup
  variant: 'A' | 'current'
}) {
  const telegram = isTelegram(group)
  const columns: DataGridColumnDef<Account>[] = [
    {
      id: 'name',
      header: telegram ? 'Bot' : 'Account',
      accessorFn: (a) => a.connection.name,
      cell: ({ row: { original } }) => (
        <Group gap="xs">
          <Text size="sm" fw={500}>
            {original.connection.name}
          </Text>
          {original.connection.managed && (
            <Badge variant="light" color="gray" size="xs">
              Managed
            </Badge>
          )}
        </Group>
      ),
    },
    {
      id: 'senders',
      header: telegram ? 'Username' : 'Senders',
      cell: ({ row: { original } }) =>
        original.senders.length === 0 ? (
          <Text size="sm" c="dimmed">
            No senders
          </Text>
        ) : (
          <Stack gap={0}>
            {original.senders.map((s) => (
              <Text size="sm" key={s.id}>
                {senderAddress(s)}
                {!telegram && (
                  <Text span size="xs" c="dimmed">
                    {' '}
                    · {channelLabel[s.channel]}
                  </Text>
                )}
              </Text>
            ))}
          </Stack>
        ),
    },
    {
      id: 'status',
      header: 'Status',
      cell: ({ row: { original } }) => <AccountStatus account={original} />,
    },
    {
      id: 'sent',
      header: 'Sent (24 h)',
      accessorFn: (a) => a.sent24h.toLocaleString(),
    },
    {
      id: 'actions',
      header: '',
      meta: { type: 'actions' },
      cell: ({ row: { original } }) => (
        <AccountMenu telegram={telegram} paused={original.connection.paused} />
      ),
    },
  ]
  return (
    <DataTable
      data={group.accounts}
      columns={columns}
      getRowId={(a) => a.connection.id}
      search={group.accounts.length > 5}
      rowClick={{
        link: (a) =>
          linkOptions({
            to: accountRoute.to,
            params: { workspaceId, providerId: group.providerId, accountId: a.connection.id },
            search: { variant },
          }),
      }}
      emptyState={
        <EmptyState title={telegram ? 'No bots' : 'No accounts'}>
          <EmptyState.Actions>
            <ButtonLink
              variant="default"
              to={newAccountRoute.to}
              params={{ workspaceId, providerId: group.providerId }}
              search={{ variant }}
            >
              {telegram ? 'Add bot' : 'Add account'}
            </ButtonLink>
          </EmptyState.Actions>
        </EmptyState>
      }
    />
  )
}
