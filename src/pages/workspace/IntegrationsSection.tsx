import {
  Box,
  EmptyState,
  Button,
  Group,
  Menu,
  Modal,
  Paper,
  Stack,
  Text,
  ThemeIcon,
  Title,
  UnstyledButton,
} from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import {
  IconAdjustments,
  IconBrandAws,
  IconBrandTelegram,
  IconInbox,
  IconKey,
  IconMailOpened,
  IconMessage,
  IconPlugConnected,
  IconServer,
  IconStar,
  IconTrash,
} from '@tabler/icons-react'
import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { linkOptions } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../components/DataTable.tsx'
import { AddButton, PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { MenuItemLink } from '../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { RowLink } from '../../components/RowLink.tsx'
import { TableSkeleton } from '../../components/Skeletons.tsx'
import {
  siteIntegrationsCreateMutation,
  siteIntegrationsDeleteMutation,
  siteIntegrationsListOptions,
  siteIntegrationsUpdateMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  IntegrationChannel,
  IntegrationConfig,
  IntegrationProvider,
  SiteIntegrationResource,
  SiteWorkspaceResource,
} from '../../generated/site/types.gen.ts'
import { zIntegrationChannel, zIntegrationProvider } from '../../generated/site/zod.gen.ts'
import { useAuditLogOffered } from '../../hooks/useAuditLogOffered.ts'
import { useDeleteResource } from '../../hooks/useDeleteResource.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as credentialsRoute } from '../../routes/workspaces/$workspaceId/settings/integrations/$integrationId/credentials.tsx'
import { AUDIT_TARGET_INTEGRATION } from '../../utils/auditFilter.ts'
import { can } from '../../utils/permissions.ts'
import { HistoryMenuItem } from './AuditLogSection.tsx'
import { CreateIntegrationForm } from './CreateIntegrationForm.tsx'
import { InboundModal } from './InboundModal.tsx'
import { ProviderIssueBadge, ProviderIssuesModal } from './ProviderIssues.tsx'
import { ProviderLimitModal } from './ProviderLimitModal.tsx'
import { ProviderLimitStatus } from './ProviderLimitStatus.tsx'

// What the first step offers: SES-compatible services speak the SES API at an endpoint of their own.
type Tile = IntegrationProvider | 'sesCompatible'

// The place of each tile in the first step: keyed by every tile, so a provider the contract adds
// fails to compile until it has one.
const TILE_RANK: Record<Tile, number> = {
  ses: 0,
  sesCompatible: 1,
  smtp: 2,
  inbox: 3,
  telegram: 4,
  twilio: 5,
  smsHttp: 6,
}

// The tiles in display order: every provider of the contract, and the SES-compatible one.
const TILES: Tile[] = [...zIntegrationProvider.options, 'sesCompatible' as const].toSorted(
  (a, b) => TILE_RANK[a] - TILE_RANK[b],
)

// The provider a tile connects.
function providerOf(tile: Tile): IntegrationProvider {
  return tile === 'sesCompatible' ? 'ses' : tile
}

// The Channel each provider sends on (an Integration serves one Channel, ADR 0074). The API reads
// it back on each Integration as `channel`; a form for a provider not connected yet has none to read.
const CHANNEL_OF: Record<IntegrationProvider, IntegrationChannel> = {
  ses: 'email',
  smtp: 'email',
  inbox: 'email',
  telegram: 'telegram',
  twilio: 'sms',
  smsHttp: 'sms',
}

// The Channel a tile's provider sends on; email before a tile is picked.
function channelOf(tile: Tile | null): IntegrationChannel {
  return tile === null ? 'email' : CHANNEL_OF[providerOf(tile)]
}

// The order of the list's Channel groups and whether a lone group has a heading.
const CHANNEL_GROUPS: Record<IntegrationChannel, { rank: number; titleWhenAlone: boolean }> = {
  email: { rank: 0, titleWhenAlone: false },
  telegram: { rank: 1, titleWhenAlone: true },
  sms: { rank: 2, titleWhenAlone: true },
}

// The Channels of the contract in the order the list groups them.
const CHANNELS = zIntegrationChannel.options.toSorted(
  (a, b) => CHANNEL_GROUPS[a].rank - CHANNEL_GROUPS[b].rank,
)

const HAS_CREDENTIALS: Record<IntegrationConfig['kind'], boolean> = {
  smtp: true,
  ses: true,
  sesCompatible: true,
  smsHttp: true,
  inbox: false,
  telegram: true,
  twilioApiKey: true,
  twilioAuthToken: true,
}

// The Workspace's providers, read by the list and by the create form. A deleted one is not listed.
const integrationsOptions = (workspaceId: string) =>
  siteIntegrationsListOptions({ path: { workspaceId } })

// IntegrationsList shows the providers with the warnings about their send limits; the section's
// boundary shows the load and its failure.
function IntegrationsList({
  workspaceId,
  canManage,
  channelFilter,
  onMakeDefault,
  onEditLimits,
  onInbound,
  onDelete,
}: {
  workspaceId: string
  channelFilter?: IntegrationChannel | undefined
  canManage: boolean
  onMakeDefault: (record: SiteIntegrationResource) => void
  onEditLimits: (record: SiteIntegrationResource) => void
  onInbound: (record: SiteIntegrationResource) => void
  onDelete: (record: SiteIntegrationResource) => void
}) {
  const { t } = useTranslation()
  const listOptions = integrationsOptions(workspaceId)
  const { data } = useSuspenseQuery(listOptions)
  const records = channelFilter ? data.filter((record) => record.channel === channelFilter) : data
  const [issuesId, setIssuesId] = useState<string | null>(null)
  const selected = records.find((record) => record.id === issuesId)
  // A row opens the form of its credentials, which a manager reaches and an inbox has none of.
  const credentials = (record: SiteIntegrationResource) =>
    canManage && HAS_CREDENTIALS[record.config.kind]
      ? linkOptions({ to: credentialsRoute.to, params: { workspaceId, integrationId: record.id } })
      : null
  const historyOffered = useAuditLogOffered(workspaceId, records.length > 0)
  const channelLabels: Record<IntegrationChannel, string> = {
    email: t(($) => $.settings.integrations.channels.email),
    sms: t(($) => $.settings.integrations.channels.sms),
    telegram: t(($) => $.settings.integrations.channels.telegram),
  }
  // One list per Channel that has a provider, each with its own default; none yet is one empty list.
  const present = CHANNELS.filter((channel) => records.some((r) => r.channel === channel))
  const groups = (present.length === 0 ? ([channelFilter ?? 'email'] as const) : present).map(
    (channel) => ({
      channel,
      rows: records.filter((r) => r.channel === channel),
    }),
  )
  return (
    <>
      {groups.map(({ channel, rows }) => (
        <Stack key={channel} gap="xs" mb="md">
          {!channelFilter && (groups.length > 1 || CHANNEL_GROUPS[channel].titleWhenAlone) ? (
            <Title order={5}>{channelLabels[channel]}</Title>
          ) : null}
          <DataTable
            refreshQueryKey={listOptions.queryKey}
            data={rows}
            getRowId={(record) => record.id}
            rowClick={{ link: credentials }}
            columns={[
              {
                accessorKey: 'name',
                header: t(($) => $.settings.integrations.nameLabel),
                cell: ({ row: { original: record } }) => (
                  <Stack gap={4} align="flex-start">
                    <RowLink link={credentials(record)}>
                      <span>{record.name}</span>
                    </RowLink>
                    <ProviderIssueBadge record={record} onOpen={() => setIssuesId(record.id)} />
                  </Stack>
                ),
              },
              {
                id: 'provider',
                header: t(($) => $.settings.integrations.providerLabel),
                accessorFn: (record) => {
                  switch (record.config.kind) {
                    case 'telegram':
                      return `@${record.config.username}`
                    case 'twilioApiKey':
                    case 'twilioAuthToken':
                    case 'smsHttp':
                      return record.config.from
                    case 'smtp':
                    case 'ses':
                    case 'sesCompatible':
                    case 'inbox':
                      break
                  }
                  return record.provider
                },
              },
              {
                accessorKey: 'isDefault',
                header: t(($) => $.settings.integrations.default),
                cell: ({ row: { original: record } }) =>
                  record.isDefault ? t(($) => $.settings.integrations.default) : '',
              },
              {
                accessorKey: 'providerLimit',
                header: t(($) => $.settings.integrations.providerLimit.title),
                cell: ({ row: { original: record } }) => (
                  <ProviderLimitStatus status={record.providerLimit} />
                ),
              },
              {
                id: 'actions',
                header: '',
                meta: { type: 'actions' },
                cell: ({ row: { original: record } }) =>
                  canManage || historyOffered ? (
                    <RowActionsMenu>
                      {historyOffered ? (
                        <HistoryMenuItem
                          workspaceId={workspaceId}
                          targetType={AUDIT_TARGET_INTEGRATION}
                          targetId={record.id}
                        />
                      ) : null}
                      {canManage && !record.isDefault ? (
                        <Menu.Item
                          leftSection={<IconStar size={16} />}
                          onClick={() => onMakeDefault(record)}
                        >
                          {t(($) => $.settings.integrations.makeDefault)}
                        </Menu.Item>
                      ) : null}
                      {canManage ? (
                        <>
                          {HAS_CREDENTIALS[record.config.kind] ? (
                            <MenuItemLink
                              leftSection={<IconKey size={16} />}
                              to={credentialsRoute.to}
                              params={{ workspaceId, integrationId: record.id }}
                            >
                              {t(($) => $.settings.integrations.credentials.open)}
                            </MenuItemLink>
                          ) : null}
                          <Menu.Item
                            leftSection={<IconAdjustments size={16} />}
                            onClick={() => onEditLimits(record)}
                          >
                            {t(($) => $.settings.integrations.providerLimit.edit)}
                          </Menu.Item>
                          <Menu.Item
                            leftSection={<IconInbox size={16} />}
                            onClick={() => onInbound(record)}
                          >
                            {t(($) => $.settings.integrations.inbound.open)}
                          </Menu.Item>
                          <Menu.Item
                            leftSection={<IconTrash size={16} />}
                            onClick={() => onDelete(record)}
                          >
                            {t(($) => $.actions.delete)}
                          </Menu.Item>
                        </>
                      ) : null}
                    </RowActionsMenu>
                  ) : null,
              },
            ]}
            emptyState={<EmptyState title={t(($) => $.settings.integrations.empty)} />}
          />
        </Stack>
      ))}
      {selected ? (
        <ProviderIssuesModal record={selected} onClose={() => setIssuesId(null)} />
      ) : null}
    </>
  )
}

interface IntegrationsSectionProps {
  workspace: SiteWorkspaceResource
  channelFilter?: IntegrationChannel | undefined
  // On a page that opens with this list (a Channel's page), the page's own header holds Add and
  // opens the create modal through `create`; the section then draws no header of its own, so a
  // second title does not sit under the page's (docs/standards/ui.md, "Page header").
  create?: { opened: boolean; close: () => void }
  // The Integration whose inbound settings are open, when the page holds that choice in its URL so
  // that a link opens them (the Needs attention page does); otherwise the section holds it.
  inbound?: { id: string | undefined; onChange: (id: string | undefined) => void }
}

export function IntegrationsSection({
  workspace,
  channelFilter,
  create,
  inbound: inboundLink,
}: IntegrationsSectionProps) {
  const workspaceId = workspace.id
  const { t } = useTranslation()
  const [ownOpened, { open: openCreate, close: closeOwn }] = useDisclosure(false)
  const { opened: createOpened, close: closeCreate } = create ?? {
    opened: ownOpened,
    close: closeOwn,
  }
  const [tile, setTile] = useState<Tile | null>(null)
  const canManageIntegrations = can(workspace, 'integrations:manage')

  // The list the boundary below loads, read here only to know whether a provider exists yet.
  const integrationsQuery = useQuery(integrationsOptions(workspaceId))

  const [editing, setEditing] = useState<SiteIntegrationResource | null>(null)
  const [ownInboundId, setOwnInboundId] = useState<string | undefined>(undefined)
  const { id: inboundId, onChange: setInboundId } = inboundLink ?? {
    id: ownInboundId,
    onChange: setOwnInboundId,
  }
  const inbound = (integrationsQuery.data ?? []).find((r) => r.id === inboundId) ?? null
  function dismissCreate() {
    setTile(null)
    closeCreate()
  }

  const createMutation = useResourceMutation({
    mutation: siteIntegrationsCreateMutation(),
    successMessage: t(($) => $.settings.integrations.saved),
    errorTitle: t(($) => $.settings.integrations.createError),
    onDone: dismissCreate,
  })

  // A deleted provider is never restored: the person types its name to confirm.
  const deleteIntegration = useDeleteResource({
    mutation: siteIntegrationsDeleteMutation(),
    workspaceId,
    successMessage: t(($) => $.settings.integrations.deleted),
    errorTitle: t(($) => $.settings.integrations.deleteError),
    consequence: t(($) => $.settings.integrations.deleteConsequence),
  })

  // Promoting a provider clears the channel's current default on the server; the QueryClient then
  // reads the list again.
  const defaultMutation = useResourceMutation({
    mutation: siteIntegrationsUpdateMutation(),
    successMessage: t(($) => $.settings.integrations.defaultChanged),
    errorTitle: t(($) => $.settings.integrations.defaultError),
  })

  const providerLabels = {
    ses: {
      title: 'Amazon SES',
      hint: t(($) => $.settings.integrations.providers.sesHint),
      icon: <IconBrandAws size={22} />,
    },
    sesCompatible: {
      title: t(($) => $.settings.integrations.providers.sesCompatible),
      hint: t(($) => $.settings.integrations.providers.sesCompatibleHint),
      icon: <IconPlugConnected size={22} />,
    },
    inbox: {
      title: t(($) => $.settings.integrations.providers.inbox),
      hint: t(($) => $.settings.integrations.providers.inboxHint),
      icon: <IconMailOpened size={22} />,
    },
    smtp: {
      title: 'SMTP',
      hint: t(($) => $.settings.integrations.providers.smtpHint),
      icon: <IconServer size={22} />,
    },
    telegram: {
      title: t(($) => $.settings.integrations.providers.telegram),
      hint: t(($) => $.settings.integrations.providers.telegramHint),
      icon: <IconBrandTelegram size={22} />,
    },
    smsHttp: {
      title: t(($) => $.settings.integrations.providers.smsHttp),
      hint: t(($) => $.settings.integrations.providers.smsHttpHint),
      icon: <IconPlugConnected size={22} />,
    },
    twilio: {
      title: t(($) => $.settings.integrations.providers.twilio),
      hint: t(($) => $.settings.integrations.providers.twilioHint),
      icon: <IconMessage size={22} />,
    },
  }
  // The first provider of a Channel is its default; later ones ask.
  const hasActive = (integrationsQuery.data ?? []).some((r) => r.channel === channelOf(tile))

  return (
    <Box>
      {create ? null : (
        <PageHeader order={4} title={t(($) => $.settings.integrations.title)}>
          {canManageIntegrations ? (
            <AddButton label={t(($) => $.settings.integrations.add)} onClick={openCreate} />
          ) : null}
        </PageHeader>
      )}
      {!channelFilter && (
        <Text variant="description" c="dimmed" size="sm" mb="xs">
          {t(($) => $.settings.integrations.description)}
        </Text>
      )}

      <QueryBoundary
        fallback={<TableSkeleton />}
        errorTitle={t(($) => $.settings.integrations.loadError)}
      >
        <IntegrationsList
          workspaceId={workspaceId}
          channelFilter={channelFilter}
          canManage={canManageIntegrations}
          onMakeDefault={(record) =>
            defaultMutation.mutate({
              path: { workspaceId, id: record.id },
              body: { isDefault: true },
            })
          }
          onEditLimits={setEditing}
          onInbound={(record) => setInboundId(record.id)}
          onDelete={(record) => deleteIntegration(record.id, record.name)}
        />
      </QueryBoundary>
      {canManageIntegrations ? (
        <Modal
          opened={createOpened}
          onClose={dismissCreate}
          size="lg"
          title={t(($) => $.settings.integrations.create)}
        >
          {tile === 'inbox' ? (
            <Stack>
              <Text variant="description" size="sm">
                {t(($) => $.settings.integrations.inboxExplanation)}
              </Text>
              <Group justify="space-between">
                <Button variant="default" onClick={() => setTile(null)}>
                  {t(($) => $.settings.integrations.back)}
                </Button>
                <Button
                  loading={createMutation.isPending}
                  onClick={() =>
                    createMutation.mutate({
                      path: { workspaceId },
                      body: { config: { kind: 'inbox' } },
                    })
                  }
                >
                  {t(($) => $.settings.integrations.create)}
                </Button>
              </Group>
            </Stack>
          ) : null}
          {tile !== null && tile !== 'inbox' ? (
            <CreateIntegrationForm
              key={tile}
              workspaceId={workspaceId}
              tile={tile}
              hasActive={hasActive}
              onBack={() => setTile(null)}
              onDone={dismissCreate}
            />
          ) : null}
          {tile === null ? (
            <Stack>
              {TILES.filter((kind) => !channelFilter || channelOf(kind) === channelFilter).map(
                (kind) => (
                  <UnstyledButton key={kind} onClick={() => setTile(kind)}>
                    <Paper withBorder p="md">
                      <Group wrap="nowrap">
                        <ThemeIcon variant="light" size="xl" radius="md">
                          {providerLabels[kind].icon}
                        </ThemeIcon>
                        <Stack gap={2}>
                          <Text fw={600}>{providerLabels[kind].title}</Text>
                          <Text variant="description" size="sm" c="dimmed">
                            {providerLabels[kind].hint}
                          </Text>
                        </Stack>
                      </Group>
                    </Paper>
                  </UnstyledButton>
                ),
              )}
            </Stack>
          ) : null}
        </Modal>
      ) : null}
      <ProviderLimitModal
        workspaceId={workspaceId}
        integration={editing}
        onClose={() => setEditing(null)}
      />
      <InboundModal
        workspaceId={workspaceId}
        integration={inbound}
        onClose={() => setInboundId(undefined)}
      />
    </Box>
  )
}
