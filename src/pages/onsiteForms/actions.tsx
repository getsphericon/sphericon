import { Menu } from '@mantine/core'
import { IconArchive, IconArchiveOff, IconPlayerPause } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import {
  siteOnsiteFormsArchiveMutation,
  siteOnsiteFormsDeactivateMutation,
  siteOnsiteFormsUnarchiveMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteOnsiteFormStatus } from '../../generated/site/types.gen.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'

export function FormLifecycleActions({
  form,
  workspaceId,
}: {
  form: SiteOnsiteFormStatus
  workspaceId: string
}) {
  const { t } = useTranslation()
  const confirm = useConfirmation()
  const path = { workspaceId, onsiteFormId: form.id }
  const errorTitle = t(($) => $.onsiteForms.actionError)
  const deactivate = useResourceMutation({
    mutation: siteOnsiteFormsDeactivateMutation(),
    successMessage: t(($) => $.onsiteForms.deactivated),
    errorTitle,
  })
  const archive = useResourceMutation({
    mutation: siteOnsiteFormsArchiveMutation(),
    successMessage: t(($) => $.onsiteForms.archived),
    errorTitle,
  })
  const restore = useResourceMutation({
    mutation: siteOnsiteFormsUnarchiveMutation(),
    successMessage: t(($) => $.onsiteForms.restored),
    errorTitle,
  })
  const pending = deactivate.isPending || archive.isPending || restore.isPending
  if (form.archivedAt) {
    return (
      <Menu.Item
        leftSection={<IconArchiveOff size={16} />}
        disabled={pending}
        onClick={() => restore.mutate({ path })}
      >
        {t(($) => $.actions.unarchive)}
      </Menu.Item>
    )
  }
  return (
    <>
      {form.activityState === 'active' && (
        <Menu.Item
          leftSection={<IconPlayerPause size={16} />}
          disabled={pending}
          onClick={() =>
            confirm({
              title: t(($) => $.onsiteForms.deactivateTitle),
              description: t(($) => $.onsiteForms.deactivateDescription),
              confirmLabel: t(($) => $.onsiteForms.deactivate),
              onConfirm: () => deactivate.mutate({ path }),
            })
          }
        >
          {t(($) => $.onsiteForms.deactivate)}
        </Menu.Item>
      )}
      <Menu.Item
        leftSection={<IconArchive size={16} />}
        disabled={pending}
        onClick={() =>
          confirm({
            title: t(($) => $.onsiteForms.archiveTitle),
            description: t(($) => $.onsiteForms.archiveDescription),
            confirmLabel: t(($) => $.actions.archive),
            onConfirm: () => archive.mutate({ path }),
          })
        }
      >
        {t(($) => $.actions.archive)}
      </Menu.Item>
    </>
  )
}
