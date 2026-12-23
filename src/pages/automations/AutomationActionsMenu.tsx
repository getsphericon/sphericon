import { Menu } from '@mantine/core'
import { IconArchive, IconArchiveOff, IconPlayerPause } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import { Icon } from '../../components/Icon.tsx'
import { ResourceActionsChevron } from '../../components/ResourceActionsChevron.tsx'
import { ResourceActionsMenu } from '../../components/ResourceActionsMenu.tsx'
import type { SiteAutomationResource } from '../../generated/site-orval/models.ts'
import {
  useSiteAutomationsArchive,
  useSiteAutomationsUnarchive,
} from '../../generated/site-orval/site-automations/site-automations.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { useDeactivateAutomation } from './deactivateAutomation.tsx'

// The menu of an Automation's page, with the actions its row offers besides Publish and Edit
// (docs/standards/ui.md, "Page header"): Deactivate, which asks first as a stop that Publish does
// not undo and that ends the Enrollments in flight (ADR 0212), and Archive, undone by Restore, so nothing in it is red (ADR 0100). An
// archived Automation is read-only, and Restore is the one action of its page: the menu then
// stands alone and shows its label.
export function AutomationActionsMenu({
  workspaceId,
  automation,
}: {
  workspaceId: string
  automation: SiteAutomationResource
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const path = { workspaceId, automationId: automation.id }
  const deactivation = useDeactivateAutomation(workspaceId)
  const archive = useSiteAutomationsArchive({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.automationArchived)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.automationArchiveErrorTitle),
        ),
    },
  })
  const restore = useSiteAutomationsUnarchive({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.automationRestored)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.automationRestoreErrorTitle),
        ),
    },
  })
  const label = t(($) => $.automations.actions)

  if (automation.archivedAt) {
    return (
      <ResourceActionsMenu label={label}>
        <Menu.Item
          leftSection={<Icon icon={IconArchiveOff} />}
          disabled={restore.isPending}
          onClick={() =>
            restore.mutate({ workspaceId: path.workspaceId, automationId: path.automationId })
          }
        >
          {t(($) => $.actions.unarchive)}
        </Menu.Item>
      </ResourceActionsMenu>
    )
  }
  return (
    <ResourceActionsChevron label={label}>
      {automation.activityState === 'active' ? (
        <Menu.Item
          leftSection={<Icon icon={IconPlayerPause} />}
          disabled={deactivation.isPending}
          onClick={() => deactivation.deactivate(automation.id)}
        >
          {t(($) => $.automations.deactivate)}
        </Menu.Item>
      ) : null}
      <Menu.Item
        leftSection={<Icon icon={IconArchive} />}
        disabled={archive.isPending}
        onClick={() =>
          archive.mutate({ workspaceId: path.workspaceId, automationId: path.automationId })
        }
      >
        {t(($) => $.actions.archive)}
      </Menu.Item>
    </ResourceActionsChevron>
  )
}
