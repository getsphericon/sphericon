import {
  Alert,
  Button,
  Card,
  DataList,
  EmptyState,
  Group,
  Menu,
  Modal,
  Stack,
  Text,
  Title,
} from '@mantine/core'
import { IconLogout, IconPlayerPause, IconSpeakerphone } from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { Icon } from '../../components/Icon.tsx'
import { ProviderLogo } from '../../components/ProviderLogo.tsx'
import { RelativeTime } from '../../components/RelativeTime.tsx'
import { ButtonLink } from '../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { StatusIndicator } from '../../components/StatusIndicator.tsx'
import { TableRefresh } from '../../components/TableRefresh.tsx'
import type {
  SiteAdAudienceConnection,
  SiteAdAudienceResource,
  SiteWorkspaceResource,
} from '../../generated/site-orval/models.ts'
import {
  getSiteAdAudiencesListSuspenseQueryOptions,
  useSiteAdAudiencesLeave,
  useSiteAdAudiencesSync,
  useSiteAdAudiencesTurnOff,
} from '../../generated/site-orval/site-ad-audiences/site-ad-audiences.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useConnectionPage } from '../../hooks/useConnectionPage.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { useProviderEntry } from '../../hooks/useProviderEntry.ts'
import { Route as adPlatformsRoute } from '../../routes/workspaces/$workspaceId/settings/ad-platforms.tsx'
import { can } from '../../utils/permissions.ts'
import { AdAudienceStatementForm } from './AdAudienceStatementForm.tsx'
import {
  adAudienceActions,
  adAudienceExplanation,
  adAudienceStatus,
  listIsStale,
  STATUS_TYPES,
} from './adAudienceStatus.ts'

interface Segment {
  workspaceId: string
  segmentId: string
  version: number
  archived: boolean
}

// What the statement's dialog is open for: a new Ad audience in one of the Connections, or one
// that takes the latest version.
type Stating =
  | { connections: SiteAdAudienceConnection[]; audience?: never }
  | { audience: SiteAdAudienceResource; connections?: never }

// The Ad audiences of a Segment (ADR 0402): the lists kept at Ad platforms. Any Member reads them;
// acting on them takes `ad_audiences:manage`.
export function SegmentAds({
  workspace,
  segment,
}: {
  workspace: SiteWorkspaceResource | undefined
  segment: Segment
}) {
  const { t } = useTranslation()
  const { workspaceId, segmentId } = segment
  const options = getSiteAdAudiencesListSuspenseQueryOptions(workspaceId, segmentId)
  const { data } = useSuspenseQuery(options)
  const [stating, setStating] = useState<Stating>()
  const canManage = can(workspace, 'ad_audiences:manage')
  const used = new Set(data.items.map((audience) => audience.connectionId))
  const free = data.connections.filter((connection) => !used.has(connection.connectionId))
  const canTurnOn = canManage && !segment.archived && free.length > 0
  const turnOnButton = (
    <Button variant="default" onClick={() => setStating({ connections: free })}>
      {t(($) => $.adAudiences.turnOn)}
    </Button>
  )
  const dialog = (
    <Modal
      opened={stating !== undefined}
      onClose={() => setStating(undefined)}
      title={
        stating?.audience
          ? t(($) => $.adAudiences.takeVersionTitle)
          : t(($) => $.adAudiences.turnOnTitle)
      }
    >
      {stating && (
        <AdAudienceStatementForm
          // A version saved meanwhile is another set of people: the statement is made anew.
          key={segment.version}
          segment={segment}
          connections={stating.connections ?? []}
          audience={stating.audience}
          onDone={() => setStating(undefined)}
        />
      )}
    </Modal>
  )
  if (data.items.length === 0) {
    const unconnected = data.connections.length === 0
    return (
      <>
        {unconnected ? (
          <EmptyState
            title={t(($) => $.adAudiences.noConnections)}
            description={t(($) => $.adAudiences.noConnectionsHint)}
          >
            {can(workspace, 'integrations:manage') && (
              <EmptyState.Actions>
                <ButtonLink variant="default" to={adPlatformsRoute.to} params={{ workspaceId }}>
                  {t(($) => $.adAudiences.openAdPlatforms)}
                </ButtonLink>
              </EmptyState.Actions>
            )}
          </EmptyState>
        ) : (
          <EmptyState title={t(($) => $.adAudiences.empty)}>
            {canTurnOn && <EmptyState.Actions>{turnOnButton}</EmptyState.Actions>}
          </EmptyState>
        )}
        {dialog}
      </>
    )
  }
  return (
    <Stack>
      <Group justify="flex-end">
        {canTurnOn && turnOnButton}
        <TableRefresh queryKey={options.queryKey} />
      </Group>
      {data.items.map((audience) => (
        <AdAudienceCard
          key={audience.id}
          segment={segment}
          audience={audience}
          canManage={canManage}
          canOpenConnection={can(workspace, 'integrations:manage')}
          onTurnOnAgain={() => {
            const connection = data.connections.find(
              ({ connectionId }) => connectionId === audience.connectionId,
            )
            if (connection) {
              setStating({ connections: [connection] })
            }
          }}
          onTakeVersion={() => setStating({ audience })}
        />
      ))}
      {dialog}
    </Stack>
  )
}

// A hold, and these issues, are put right on the Connection's page.
function needsConnection({ hold, issue }: SiteAdAudienceResource) {
  return (
    hold !== null ||
    issue === 'connectionUnavailable' ||
    issue === 'invalidCredentials' ||
    issue === 'permissionDenied'
  )
}

function AdAudienceCard({
  segment,
  audience,
  canManage,
  canOpenConnection,
  onTurnOnAgain,
  onTakeVersion,
}: {
  segment: Segment
  audience: SiteAdAudienceResource
  canManage: boolean
  canOpenConnection: boolean
  onTurnOnAgain: () => void
  onTakeVersion: () => void
}) {
  const { t } = useTranslation()
  const { formatNumber, formatDateTime, formatZonedDateTime } = useFormat()
  const { workspaceId } = segment
  const entry = useProviderEntry(workspaceId, audience.providerId)
  const opensConnection = canOpenConnection && needsConnection(audience)
  const connectionPage = useConnectionPage(
    workspaceId,
    opensConnection,
  )({
    id: audience.connectionId,
    providerId: audience.providerId,
  })
  const provider = audience.providerName
  const status = adAudienceStatus(audience)
  const explanation = adAudienceExplanation(audience)
  const actions = adAudienceActions(audience, segment)
  const values = {
    provider,
    count: audience.minimumMembers,
    formatted: formatNumber(audience.minimumMembers),
  }
  const listed = audience.lastListAt !== null
  // Nothing is due for a list the platform lost, and a held call waits for the Connection.
  const next = audience.hold === null && audience.state !== 'missing' ? audience.nextSyncAt : null
  return (
    <Card withBorder component="article" aria-label={`${provider}: ${audience.connectionName}`}>
      <Stack gap="sm">
        <Group justify="space-between" align="flex-start" wrap="nowrap">
          <Group gap="sm" wrap="nowrap">
            <ProviderLogo entry={entry} workspaceId={workspaceId} fallbackIcon={IconSpeakerphone} />
            <Stack gap={0}>
              <Title order={2}>{provider}</Title>
              <Text size="sm" c="dimmed">
                {audience.connectionName}
              </Text>
            </Stack>
          </Group>
          <Group gap="sm" wrap="nowrap">
            <StatusIndicator type={STATUS_TYPES[status]}>
              {t(($) => $.adAudiences.status[status])}
            </StatusIndicator>
            {canManage && (
              <AdAudienceMenu segment={segment} audience={audience} actions={actions} />
            )}
          </Group>
        </Group>
        <Text size="sm">{t(($) => $.adAudiences.explanation[explanation], values)}</Text>
        {listIsStale(audience) && <Alert>{t(($) => $.adAudiences.stale, { provider })}</Alert>}
        <DataList orientation="horizontal">
          <Fact label={t(($) => $.adAudiences.listName)}>{audience.name}</Fact>
          <Fact label={t(($) => $.adAudiences.version)}>
            {formatNumber(audience.segmentVersion)}
          </Fact>
          <Fact label={t(($) => $.adAudiences.peopleSent)}>
            {listed ? formatNumber(audience.peopleSent) : '-'}
          </Fact>
          <Fact label={t(($) => $.adAudiences.lastList)}>
            {audience.lastListAt ? <RelativeTime value={audience.lastListAt} /> : '-'}
          </Fact>
          <Fact label={t(($) => $.adAudiences.nextSync)}>
            {next ? formatZonedDateTime(next) : '-'}
          </Fact>
          <Fact label={t(($) => $.adAudiences.stated)}>
            {t(($) => $.adAudiences.statedBy, {
              who: audience.statedBy ?? t(($) => $.adAudiences.deletedUser),
              when: formatDateTime(audience.statedAt),
            })}
          </Fact>
        </DataList>
        {audience.wanted === 'on' && segment.version > audience.segmentVersion && (
          <Text size="sm">
            {t(($) => $.adAudiences.newerVersion, { latest: segment.version })}
            {audience.listMayStand &&
              ` ${t(($) => $.adAudiences.listHolds, { version: audience.segmentVersion })}`}
          </Text>
        )}
        {opensConnection && connectionPage && (
          <Group>
            <ButtonLink variant="default" {...connectionPage}>
              {t(($) => $.adAudiences.openConnection)}
            </ButtonLink>
          </Group>
        )}
        {canManage && (
          <AdAudienceButtons
            segment={segment}
            audience={audience}
            actions={actions}
            onTurnOnAgain={onTurnOnAgain}
            onTakeVersion={onTakeVersion}
          />
        )}
      </Stack>
    </Card>
  )
}

function Fact({ label, children }: { label: string; children: ReactNode }) {
  return (
    <DataList.Item>
      <DataList.ItemLabel>{label}</DataList.ItemLabel>
      <DataList.ItemValue>{children}</DataList.ItemValue>
    </DataList.Item>
  )
}

type Actions = ReturnType<typeof adAudienceActions>

function useSync(segment: Segment, audience: SiteAdAudienceResource) {
  const { t } = useTranslation()
  const feedback = useMutationFeedback()
  const sync = useSiteAdAudiencesSync({
    mutation: {
      onSuccess: () => feedback.success(t(($) => $.adAudiences.syncStarted)),
      onError: (error) =>
        feedback.error(
          error,
          t(($) => $.adAudiences.syncError),
        ),
    },
  })
  const path = {
    workspaceId: segment.workspaceId,
    segmentId: segment.segmentId,
    adAudienceId: audience.id,
  }
  return { pending: sync.isPending, run: () => sync.mutate(path) }
}

function AdAudienceButtons({
  segment,
  audience,
  actions,
  onTurnOnAgain,
  onTakeVersion,
}: {
  segment: Segment
  audience: SiteAdAudienceResource
  actions: Actions
  onTurnOnAgain: () => void
  onTakeVersion: () => void
}) {
  const { t } = useTranslation()
  const sync = useSync(segment, audience)
  if (!actions.sync && !actions.retryDeletion && !actions.takeVersion && !actions.turnOnAgain) {
    return null
  }
  return (
    <Group gap="xs">
      {actions.turnOnAgain && (
        <Button variant="default" onClick={onTurnOnAgain}>
          {t(($) => $.adAudiences.turnOnAgain)}
        </Button>
      )}
      {actions.takeVersion && (
        <Button variant="default" onClick={onTakeVersion}>
          {t(($) => $.adAudiences.takeVersion, { version: segment.version })}
        </Button>
      )}
      {(actions.sync || actions.retryDeletion) && (
        <Button variant="default" loading={sync.pending} onClick={sync.run}>
          {actions.sync ? t(($) => $.adAudiences.syncNow) : t(($) => $.adAudiences.retryDeletion)}
        </Button>
      )}
    </Group>
  )
}

// The destructive actions, which never stand in view (docs/standards/ui.md, "Page header").
function AdAudienceMenu({
  segment,
  audience,
  actions,
}: {
  segment: Segment
  audience: SiteAdAudienceResource
  actions: Actions
}) {
  const { t } = useTranslation()
  const feedback = useMutationFeedback()
  const confirm = useConfirmation()
  const provider = audience.providerName
  const path = {
    workspaceId: segment.workspaceId,
    segmentId: segment.segmentId,
    adAudienceId: audience.id,
  }
  const turnOff = useSiteAdAudiencesTurnOff({
    mutation: {
      onSuccess: () => feedback.success(t(($) => $.adAudiences.turnedOff)),
      onError: (error) =>
        feedback.error(
          error,
          t(($) => $.adAudiences.turnOffError),
        ),
    },
  })
  const leave = useSiteAdAudiencesLeave({
    mutation: {
      onSuccess: () => feedback.success(t(($) => $.adAudiences.left)),
      onError: (error) =>
        feedback.error(
          error,
          t(($) => $.adAudiences.turnOffError),
        ),
    },
  })
  if (!actions.turnOff && !actions.leave) {
    return null
  }
  const askToLeave = () =>
    confirm({
      title: t(($) => $.adAudiences.leaveTitle),
      name: audience.name,
      description: t(($) => $.adAudiences.leaveDescription, { provider }),
      confirmLabel: t(($) => $.adAudiences.leaveConfirm),
      onConfirm: () => leave.mutate(path),
    })
  return (
    <RowActionsMenu>
      {actions.turnOff && (
        <Menu.Item
          leftSection={<Icon icon={IconPlayerPause} />}
          onClick={() =>
            confirm({
              title: t(($) => $.adAudiences.turnOffTitle),
              name: audience.name,
              description:
                audience.state === 'missing' && !audience.listMayStand
                  ? t(($) => $.adAudiences.turnOffLostDescription, { provider })
                  : t(($) => $.adAudiences.turnOffDescription, { provider }),
              confirmLabel: t(($) => $.adAudiences.turnOffConfirm),
              onConfirm: () => turnOff.mutate(path),
            })
          }
        >
          {t(($) => $.adAudiences.turnOff)}
        </Menu.Item>
      )}
      {(actions.turnOffAndKeep || actions.leave) && (
        <Menu.Item leftSection={<Icon icon={IconLogout} />} onClick={askToLeave}>
          {t(($) => $.adAudiences.leave)}
        </Menu.Item>
      )}
    </RowActionsMenu>
  )
}
