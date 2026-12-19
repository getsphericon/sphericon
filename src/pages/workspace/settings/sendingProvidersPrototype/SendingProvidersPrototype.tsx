// PROTOTYPE (throwaway): Settings → Sending providers as one row per Provider (the layout of Data
// sources, #3288). `?variant=current` shows today's page. Routes, resource style:
//   /settings/sending-providers                                  the list
//   /settings/sending-providers/$providerId                      a Provider: its accounts
//   /settings/sending-providers/$providerId/accounts/new         add an account (a page)
//   /settings/sending-providers/$providerId/accounts/$accountId  an account (show, edited in place)
//   /settings/sending-providers/senders/$senderId                a sender (today's page)
// Reads the real lists; every write is a stub.
import {
  Avatar,
  Badge,
  Button,
  EmptyState,
  Chip,
  Group,
  Menu,
  Modal,
  Paper,
  SimpleGrid,
  Stack,
  Text,
  Title,
  UnstyledButton,
} from '@mantine/core'
import type { DataGridColumnDef } from '@mantine/data-grid'
import { IconEye, IconInbox, IconMail, IconPlug, IconPlus } from '@tabler/icons-react'
import { createLink, linkOptions } from '@tanstack/react-router'
import { forwardRef, useState } from 'react'
import type { ReactNode } from 'react'

import { DataTable } from '../../../../components/DataTable.tsx'
import { ProviderLogo } from '../../../../components/ProviderLogo.tsx'
import { QueryBoundary } from '../../../../components/QueryBoundary.tsx'
import { RowActionsMenu } from '../../../../components/RowActionsMenu.tsx'
import {
  SendingProviderLogo,
  TestInboxLogo,
} from '../../../../components/sending-setup/ProviderHeader.tsx'
import { TableSkeleton } from '../../../../components/Skeletons.tsx'
import type { SiteProviderCatalogEntry } from '../../../../generated/site/types.gen.ts'
import { Route } from '../../../../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
import { Route as newAccountRoute } from '../../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/new.tsx'
import { Route as providerRoute } from '../../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId.tsx'
import { Route as testInboxRoute } from '../../../../routes/workspaces/$workspaceId/settings/sending-providers_/test-inbox.tsx'
import { SettingsFrame } from '../SettingsFrame.tsx'
import type { ProviderGroup } from './model.ts'
import { channelLabel } from './model.ts'
import type { PrototypeData } from './parts.tsx'
import { stub, usePrototypeData } from './parts.tsx'
import { PrototypeVariantSwitcher } from './switcher.tsx'

// The size of a logo in a row, as the list of Data sources draws it.
const ROW_LOGO = 20

function RowLogo({
  workspaceId,
  provider,
}: {
  workspaceId: string
  provider: SiteProviderCatalogEntry | undefined
}) {
  if (!provider) {
    return (
      <Avatar aria-hidden size={ROW_LOGO} radius="sm" color="gray">
        <IconInbox size={ROW_LOGO * 0.65} />
      </Avatar>
    )
  }
  return (
    <ProviderLogo
      entry={{ displayName: provider.displayName, logoHash: provider.logoHash }}
      workspaceId={workspaceId}
      fallbackIcon={provider.setup === 'smtp' ? IconMail : IconPlug}
      size={ROW_LOGO}
    />
  )
}

export function SendingProvidersSwitcher() {
  return <PrototypeVariantSwitcher />
}

export function SendingProvidersPrototype() {
  const { workspaceId } = Route.useParams()
  const [adding, setAdding] = useState(false)
  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title="Sending providers"
      renderAdd={() => (
        <Button
          variant="default"
          leftSection={<IconPlus size={16} />}
          onClick={() => setAdding(true)}
        >
          Add provider
        </Button>
      )}
    >
      {() => (
        <QueryBoundary fallback={<TableSkeleton />} errorTitle="Could not load">
          <Summary
            workspaceId={workspaceId}
            adding={adding}
            onAdd={() => setAdding(true)}
            onCloseAdd={() => setAdding(false)}
          />
        </QueryBoundary>
      )}
    </SettingsFrame>
  )
}

interface SummaryRow {
  id: string
  group: ProviderGroup | null
}

function Summary({
  workspaceId,
  adding,
  onAdd,
  onCloseAdd,
}: {
  workspaceId: string
  adding: boolean
  onAdd: () => void
  onCloseAdd: () => void
}) {
  const data = usePrototypeData(workspaceId)
  const { variant } = Route.useSearch()
  const [channels, setChannels] = useState<string[]>([])
  const rows: SummaryRow[] = [
    ...data.groups.map((group) => ({ id: group.providerId, group })),
    ...(data.inboxes.length > 0 ? [{ id: 'inbox', group: null }] : []),
  ].filter(
    ({ group }) =>
      channels.length === 0 ||
      (group ? group.channels.some((c) => channels.includes(c)) : channels.includes('email')),
  )
  const columns: DataGridColumnDef<SummaryRow>[] = [
    {
      id: 'service',
      header: 'Service',
      accessorFn: ({ group }) => group?.name ?? 'Test inbox',
      cell: ({ row: { original } }) =>
        original.group ? (
          <Group gap="sm" wrap="nowrap">
            <RowLogo workspaceId={workspaceId} provider={original.group.provider} />
            <Text size="sm" fw={500}>
              {original.group.name}
            </Text>
          </Group>
        ) : (
          <Group gap="sm" wrap="nowrap">
            <RowLogo workspaceId={workspaceId} provider={undefined} />
            <Text size="sm" fw={500}>
              Test inbox
            </Text>
            <Badge variant="light" color="gray" size="xs">
              Built-in
            </Badge>
          </Group>
        ),
    },
    {
      id: 'channels',
      header: 'Channels',
      accessorFn: ({ group }) =>
        group ? group.channels.map((c) => channelLabel[c]).join(', ') : 'Email',
    },
    {
      id: 'accounts',
      header: 'Accounts',
      cell: ({ row: { original } }) =>
        original.group ? (
          <Stack gap={0}>
            <Text size="sm">{original.group.accounts.length}</Text>
            {original.group.paused > 0 && (
              <Text size="xs" c="dimmed">
                {original.group.paused === original.group.accounts.length
                  ? 'All paused'
                  : `${original.group.paused} paused`}
              </Text>
            )}
          </Stack>
        ) : (
          <Text size="sm" c="dimmed">
            —
          </Text>
        ),
    },
    {
      id: 'senders',
      header: 'Senders',
      accessorFn: ({ group }) => group?.senders ?? data.inboxes.length,
    },
    {
      id: 'status',
      header: 'Status',
      cell: ({ row: { original } }) => <GroupStatus group={original.group} />,
    },
    {
      id: 'sent',
      header: 'Sent (24 h)',
      accessorFn: ({ group }) =>
        (
          group?.sent24h ?? data.inboxes.reduce((s, i) => s + i.providerLimit.sentLast24h, 0)
        ).toLocaleString(),
    },
    {
      id: 'actions',
      header: '',
      meta: { type: 'actions' },
      cell: ({ row: { original } }) =>
        original.group ? (
          <RowActionsMenu>
            <Menu.Item leftSection={<IconPlus size={16} />} onClick={stub('Add account')}>
              Add account
            </Menu.Item>
            <Menu.Item leftSection={<IconEye size={16} />} onClick={stub('Activity')}>
              View activity
            </Menu.Item>
          </RowActionsMenu>
        ) : null,
    },
  ]
  return (
    <>
        <DataTable
          data={rows}
          columns={columns}
          getRowId={(row) => row.id}
          search
          emptyState={
            <EmptyState title="No sending providers">
              <EmptyState.Actions>
                <Button variant="default" onClick={onAdd}>
                  Add provider
                </Button>
              </EmptyState.Actions>
            </EmptyState>
          }
          switches={
            <Chip.Group multiple value={channels} onChange={setChannels}>
              <Group gap="xs">
                {(['email', 'sms', 'telegram'] as const).map((c) => (
                  <Chip key={c} value={c} size="xs">
                    {channelLabel[c]}
                  </Chip>
                ))}
              </Group>
            </Chip.Group>
          }
          rowClick={{
            link: (row) =>
              row.group
                ? linkOptions({
                    to: providerRoute.to,
                    params: { workspaceId, providerId: row.id },
                    search: { variant },
                  })
                : linkOptions({ to: testInboxRoute.to, params: { workspaceId } }),
          }}
        />
      {adding && (
        <AddProviderModal
          workspaceId={workspaceId}
          data={data}
          variant={variant}
          onClose={onCloseAdd}
        />
      )}
    </>
  )
}

function GroupStatus({ group }: { group: ProviderGroup | null }) {
  if (!group) {
    return (
      <Badge variant="light" color="green">
        Ready
      </Badge>
    )
  }
  if (group.accounts.length > 0 && group.paused === group.accounts.length) {
    return (
      <Badge variant="light" color="yellow">
        Paused
      </Badge>
    )
  }
  if (group.attention > 0) {
    return (
      <Badge variant="light" color="orange">
        {group.attention} needs attention
      </Badge>
    )
  }
  return (
    <Badge variant="light" color="green">
      OK
    </Badge>
  )
}

// ---- Add provider: the catalog of Data sources' shape, a section per Channel ------------------

interface TileProps {
  logo: ReactNode
  name: string
  description: string
  connected: boolean
}

const TileAnchor = forwardRef<HTMLAnchorElement, TileProps & { href?: string }>(function TileAnchor(
  { logo, name, description, connected, ...props },
  ref,
) {
  return (
    <UnstyledButton ref={ref} component="a" {...props}>
      <Paper withBorder p="sm" h="100%">
        <Group gap="sm" wrap="nowrap" align="start">
          {logo}
          <Stack gap={4}>
            <Group gap="xs">
              <Text fw={500}>{name}</Text>
              {connected && (
                <Badge variant="light" color="green" size="xs">
                  Connected
                </Badge>
              )}
            </Group>
            {description && (
              <Text size="sm" c="dimmed" lineClamp={3}>
                {description}
              </Text>
            )}
          </Stack>
        </Group>
      </Paper>
    </UnstyledButton>
  )
})
const TileLink = createLink(TileAnchor)

const SECTIONS = [
  { title: 'Email', capability: 'emailSend' },
  { title: 'SMS', capability: 'smsSend' },
  { title: 'Messengers', capability: 'telegramBot' },
] as const

function AddProviderModal({
  workspaceId,
  data,
  variant,
  onClose,
}: {
  workspaceId: string
  data: PrototypeData
  variant: 'current' | 'A'
  onClose: () => void
}) {
  const connected = new Set(data.connections.map((c) => c.providerId))
  return (
    <Modal opened onClose={onClose} size="xl" title="Add provider">
      <Stack>
        {SECTIONS.map((section) => (
          <Stack key={section.title} gap="xs">
            <Title order={3} size="h4">
              {section.title}
            </Title>
            <SimpleGrid cols={{ base: 1, sm: 2 }} spacing="sm">
              {data.catalog
                .filter((entry) => entry.capabilities.some((c) => c === section.capability))
                .map((entry) => (
                  <TileLink
                    key={entry.providerId}
                    logo={<SendingProviderLogo provider={entry} workspaceId={workspaceId} />}
                    name={entry.displayName}
                    description={entry.description}
                    connected={connected.has(entry.providerId)}
                    to={
                      connected.has(entry.providerId) ? providerRoute.to : newAccountRoute.to
                    }
                    params={{ workspaceId, providerId: entry.providerId }}
                    search={{ variant }}
                  />
                ))}
              {section.capability === 'emailSend' && (
                <TileLink
                  logo={<TestInboxLogo />}
                  name="Test inbox"
                  description="Built in: keeps the mail in the app instead of sending it, to see what it looks like before any provider or DNS exists."
                  connected={false}
                  to={testInboxRoute.to}
                  params={{ workspaceId }}
                />
              )}
            </SimpleGrid>
          </Stack>
        ))}
      </Stack>
    </Modal>
  )
}
