import { Button, Group, Stack, Text } from '@mantine/core'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import type { SiteWorkspaceResource } from '../../../generated/site-orval/models.ts'
import { useSiteWorkspacesDeleteMembership } from '../../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { useConfirmation } from '../../../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { Route as indexRoute } from '../../../routes/index.tsx'

// LeaveWorkspaceSection removes the caller's own Membership (Leaving, ADR 0050). Every Role
// can leave; the server refuses when the caller is the only Owner and says why.
export function LeaveWorkspaceSection({ workspace }: { workspace: SiteWorkspaceResource }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const navigate = useNavigate()
  const confirmLeave = useConfirmation()

  const leaveMutation = useSiteWorkspacesDeleteMembership({
    mutation: {
      onSuccess: async () => {
        actionFeedback.success(t(($) => $.settings.danger.left))
        return navigate({ to: indexRoute.to })
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.danger.leaveError),
        ),
    },
  })

  const onLeave = () =>
    confirmLeave({
      title: t(($) => $.settings.danger.leaveConfirmTitle),
      description: t(($) => $.settings.danger.leaveConfirmDescription),
      confirmLabel: t(($) => $.settings.danger.leaveConfirm),
      onConfirm: () => leaveMutation.mutate({ workspaceId: workspace.id }),
    })

  return (
    <Stack gap="xs">
      <Text variant="description" size="sm" c="dimmed">
        {t(($) => $.settings.danger.leaveDescription)}
      </Text>
      <Group>
        <Button variant="default" onClick={onLeave}>
          {t(($) => $.settings.danger.leaveButton)}
        </Button>
      </Group>
    </Stack>
  )
}
