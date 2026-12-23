import { Group, Menu, Text } from '@mantine/core'
import { IconRestore } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import {
  getSiteWorkspaceDeletionsListQueryOptions,
  useSiteWorkspaceDeletionsRestore,
} from '../generated/site-orval/site-workspaces/site-workspaces.ts'
import { useFormat } from '../hooks/useFormat.ts'
import { useMutationFeedback } from '../hooks/useMutationFeedback.ts'
import { Route as overviewRoute } from '../routes/workspaces/$workspaceId/index.tsx'
import { Icon } from './Icon.tsx'

// DeletedWorkspacesMenuSection lists the Workspaces the User owns that are in their
// deletion window, with the date their data is erased, and restores one (ADR 0043). It
// renders inside the open menu, so the list is fetched when the menu opens.
export function DeletedWorkspacesMenuSection() {
  const actionFeedback = useMutationFeedback()

  const { formatDate } = useFormat()
  const { t } = useTranslation()
  const navigate = useNavigate()
  const deleted = useQuery(getSiteWorkspaceDeletionsListQueryOptions())
  const restoreMutation = useSiteWorkspaceDeletionsRestore({
    mutation: {
      onSuccess: async (restored) => {
        actionFeedback.success(t(($) => $.deletedWorkspaces.restored))
        return navigate({ to: overviewRoute.to, params: { workspaceId: restored.id } })
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.deletedWorkspaces.restoreErrorTitle),
        ),
    },
  })

  const items = deleted.data ?? []
  if (items.length === 0) {
    return null
  }

  return (
    <>
      <Menu.Divider />
      <Menu.Label>{t(($) => $.deletedWorkspaces.title)}</Menu.Label>
      {items.map((workspace) => (
        <Menu.Item
          key={workspace.id}
          closeMenuOnClick={false}
          leftSection={<Icon icon={IconRestore} />}
          aria-label={t(($) => $.deletedWorkspaces.restore, { name: workspace.name })}
          disabled={restoreMutation.isPending}
          onClick={() => restoreMutation.mutate({ workspaceId: workspace.id })}
        >
          <Group gap="xs" wrap="nowrap">
            <Text size="sm">{workspace.name}</Text>
            <Text size="xs" c="dimmed">
              {t(($) => $.deletedWorkspaces.erasedOn, { date: formatDate(workspace.eraseAt) })}
            </Text>
          </Group>
        </Menu.Item>
      ))}
    </>
  )
}
