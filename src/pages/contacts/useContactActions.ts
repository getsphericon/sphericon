import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { useSiteContactsDelete } from '../../generated/site-orval/site-contacts/site-contacts.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useContactExport } from '../../hooks/useContactExport.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { can } from '../../utils/permissions.ts'
import { workspaceOptions } from '../../utils/workspace.ts'

export type ContactActions = ReturnType<typeof useContactActions>

// The actions on one Contact besides Edit, for its profile's menu and a list row's. The hook is
// called once by a component that stays mounted (the profile, the list), never inside a menu: a
// menu unmounts on click, and the erasure must outlive it. Erasure is irreversible, so it is
// offered only with contacts:erase, and exporting only with contacts:export (the API refuses
// everyone else with 403).
export function useContactActions(workspaceId: string, onErased?: () => Promise<void>) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const confirm = useConfirmation()
  const { data: workspace } = useQuery(workspaceOptions(workspaceId))

  const eraseMutation = useSiteContactsDelete({
    mutation: {
      onSuccess: async () => {
        actionFeedback.success(t(($) => $.notifications.contactErased))
        await onErased?.()
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.eraseErrorTitle),
        ),
    },
  })
  const exportMutation = useContactExport(workspaceId)

  return {
    canExport: can(workspace, 'contacts:export'),
    canMerge: can(workspace, 'contacts:merge'),
    canErase: can(workspace, 'contacts:erase'),
    exporting: exportMutation.isPending,
    // The File for a DownloadTrigger: the trigger sits in a menu, which unmounts on click.
    exportFile: async (contactId: string) => exportMutation.mutateAsync({ contactId }),
    // `name` is what the confirmation calls the Contact, since a list row is not the page of it.
    erase: (contactId: string, name: string) =>
      confirm({
        title: t(($) => $.contacts.eraseConfirmTitle),
        name,
        description: t(($) => $.contacts.eraseConfirmDescription),
        confirmLabel: t(($) => $.contacts.erase),
        onConfirm: () => eraseMutation.mutate({ workspaceId, contactId }),
      }),
  }
}
