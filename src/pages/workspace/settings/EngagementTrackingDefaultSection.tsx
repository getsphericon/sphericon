import { Button, Group, Stack, Text, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import type { SiteWorkspaceResource } from '../../../generated/site-orval/models.ts'
import {
  getSiteWorkspacesGetEngagementTrackingDefaultSuspenseQueryOptions,
  useSiteWorkspacesSetEngagementTrackingDefault,
} from '../../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { useConfirmation } from '../../../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { can } from '../../../utils/permissions.ts'

// EngagementTrackingDefaultSection holds the Workspace's Engagement tracking default (ADR 0120):
// whether a Destination with no tracking consent recorded has its opens and clicks tracked. Every
// member sees it; an Owner or Admin changes it, after a confirmation that says what changes.
export function EngagementTrackingDefaultSection({
  workspace,
}: {
  workspace: SiteWorkspaceResource
}) {
  const { t } = useTranslation()
  return (
    <Stack gap="xs">
      <Title order={4}>{t(($) => $.settings.engagementTrackingDefault.title)}</Title>
      <Text variant="description" size="sm" c="dimmed">
        {t(($) => $.settings.engagementTrackingDefault.description)}
      </Text>
      <QueryBoundary
        fallback={<BlockSkeleton />}
        errorTitle={t(($) => $.settings.engagementTrackingDefault.errorTitle)}
      >
        <EngagementTrackingDefault workspace={workspace} />
      </QueryBoundary>
    </Stack>
  )
}

function EngagementTrackingDefault({ workspace }: { workspace: SiteWorkspaceResource }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const confirm = useConfirmation()
  const { data } = useSuspenseQuery(
    getSiteWorkspacesGetEngagementTrackingDefaultSuspenseQueryOptions(workspace.id),
  )
  const mutation = useSiteWorkspacesSetEngagementTrackingDefault({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.settings.engagementTrackingDefault.saved)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.engagementTrackingDefault.errorTitle),
        ),
    },
  })
  const tracks = data.engagementTrackingDefault === 'track'
  const change = () =>
    confirm({
      title: tracks
        ? t(($) => $.settings.engagementTrackingDefault.toDontTrackTitle)
        : t(($) => $.settings.engagementTrackingDefault.toTrackTitle),
      description: tracks
        ? t(($) => $.settings.engagementTrackingDefault.toDontTrackDescription)
        : t(($) => $.settings.engagementTrackingDefault.toTrackDescription),
      confirmLabel: t(($) => $.settings.engagementTrackingDefault.confirm),
      onConfirm: () =>
        mutation.mutate({
          workspaceId: workspace.id,
          data: { engagementTrackingDefault: tracks ? 'dont_track' : 'track' },
        }),
    })

  return (
    <Stack gap="xs">
      <Text size="sm">
        {tracks
          ? t(($) => $.settings.engagementTrackingDefault.track)
          : t(($) => $.settings.engagementTrackingDefault.dontTrack)}
      </Text>
      {can(workspace, 'workspace:update') ? (
        <Group>
          <Button variant="default" loading={mutation.isPending} onClick={change}>
            {tracks
              ? t(($) => $.settings.engagementTrackingDefault.changeToDontTrack)
              : t(($) => $.settings.engagementTrackingDefault.changeToTrack)}
          </Button>
        </Group>
      ) : null}
    </Stack>
  )
}
