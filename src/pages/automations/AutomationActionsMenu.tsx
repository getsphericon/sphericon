import { Menu } from '@mantine/core'
import { IconArchive, IconArchiveOff, IconPlayerPause } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import { ResourceActionsChevron } from '../../components/ResourceActionsChevron.tsx'
import { ResourceActionsMenu } from '../../components/ResourceActionsMenu.tsx'
import {
  siteAutomationsArchiveMutation,
  siteAutomationsDeactivateMutation,
  siteAutomationsUnarchiveMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteAutomationResource } from '../../generated/site/types.gen.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'

// The menu of an Automation's page, with the actions its row offers besides Publish and Edit
// (docs/standards/ui.md, "Page header"): Deactivate, which asks first as a stop that Publish does
// not undo (ADR 0212), and Archive, undone by Restore, so nothing in it is red (ADR 0100). An
// archived Automation is read-only, and Restore is the one action of its page: the menu then
// stands alone and shows its label.
export function AutomationActionsMenu({
  workspaceId,
  automation,
}: {
  workspaceId: string
  automation: SiteAutomationResource
}) {
  const { t } = useTranslation()
  const confirm = useConfirmation()
  const path = { workspaceId, id: automation.id }
  const deactivate = useResourceMutation({
    mutation: siteAutomationsDeactivateMutation(),
    successMessage: t(($) => $.notifications.automationDeactivated),
    errorTitle: t(($) => $.alerts.automationStatusErrorTitle),
  })
  const archive = useResourceMutation({
    mutation: siteAutomationsArchiveMutation(),
    successMessage: t(($) => $.notifications.automationArchived),
    errorTitle: t(($) => $.alerts.automationArchiveErrorTitle),
  })
  const restore = useResourceMutation({
    mutation: siteAutomationsUnarchiveMutation(),
    successMessage: t(($) => $.notifications.automationRestored),
    errorTitle: t(($) => $.alerts.automationRestoreErrorTitle),
  })
  const label = t(($) => $.automations.actions)

  if (automation.archivedAt) {
    return (
      <ResourceActionsMenu label={label}>
        <Menu.Item
          leftSection={<IconArchiveOff size={16} />}
          disabled={restore.isPending}
          onClick={() => restore.mutate({ path })}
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
          leftSection={<IconPlayerPause size={16} />}
          disabled={deactivate.isPending}
          onClick={() =>
            confirm({
              title: t(($) => $.automations.deactivateTitle),
              description: t(($) => $.automations.deactivateDescription),
              confirmLabel: t(($) => $.automations.deactivate),
              onConfirm: () => deactivate.mutate({ path }),
            })
          }
        >
          {t(($) => $.automations.deactivate)}
        </Menu.Item>
      ) : null}
      <Menu.Item
        leftSection={<IconArchive size={16} />}
        disabled={archive.isPending}
        onClick={() => archive.mutate({ path })}
      >
        {t(($) => $.actions.archive)}
      </Menu.Item>
    </ResourceActionsChevron>
  )
}
