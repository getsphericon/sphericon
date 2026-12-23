import { Menu } from '@mantine/core'
import { IconArchive, IconArchiveOff, IconPlayerPause } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import { Icon } from '../../components/Icon.tsx'
import type { SiteOnsiteFormStatus } from '../../generated/site-orval/models.ts'
import {
  useSiteOnsiteFormsDeactivate,
  useSiteOnsiteFormsArchive,
  useSiteOnsiteFormsUnarchive,
} from '../../generated/site-orval/site-on-site-forms/site-on-site-forms.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'

export function FormLifecycleActions({
  form,
  workspaceId,
}: {
  form: SiteOnsiteFormStatus
  workspaceId: string
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const confirm = useConfirmation()
  const path = { workspaceId, onsiteFormId: form.id }
  const errorTitle = t(($) => $.onsiteForms.actionError)
  const deactivate = useSiteOnsiteFormsDeactivate({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.onsiteForms.deactivated)),
      onError: (error) => actionFeedback.error(error, errorTitle),
    },
  })
  const archive = useSiteOnsiteFormsArchive({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.onsiteForms.archived)),
      onError: (error) => actionFeedback.error(error, errorTitle),
    },
  })
  const restore = useSiteOnsiteFormsUnarchive({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.onsiteForms.restored)),
      onError: (error) => actionFeedback.error(error, errorTitle),
    },
  })
  const pending = deactivate.isPending || archive.isPending || restore.isPending
  if (form.archivedAt) {
    return (
      <Menu.Item
        leftSection={<Icon icon={IconArchiveOff} />}
        disabled={pending}
        onClick={() =>
          restore.mutate({ workspaceId: path.workspaceId, onsiteFormId: path.onsiteFormId })
        }
      >
        {t(($) => $.actions.unarchive)}
      </Menu.Item>
    )
  }
  return (
    <>
      {form.activityState === 'active' && (
        <Menu.Item
          leftSection={<Icon icon={IconPlayerPause} />}
          disabled={pending}
          onClick={() =>
            confirm({
              title: t(($) => $.onsiteForms.deactivateTitle),
              name: form.name,
              description: t(($) => $.onsiteForms.deactivateDescription),
              confirmLabel: t(($) => $.onsiteForms.deactivate),
              onConfirm: () =>
                deactivate.mutate({
                  workspaceId: path.workspaceId,
                  onsiteFormId: path.onsiteFormId,
                }),
            })
          }
        >
          {t(($) => $.onsiteForms.deactivate)}
        </Menu.Item>
      )}
      <Menu.Item
        leftSection={<Icon icon={IconArchive} />}
        disabled={pending}
        onClick={() =>
          confirm({
            title: t(($) => $.onsiteForms.archiveTitle),
            name: form.name,
            description: t(($) => $.onsiteForms.archiveDescription),
            confirmLabel: t(($) => $.actions.archive),
            onConfirm: () =>
              archive.mutate({ workspaceId: path.workspaceId, onsiteFormId: path.onsiteFormId }),
          })
        }
      >
        {t(($) => $.actions.archive)}
      </Menu.Item>
    </>
  )
}
