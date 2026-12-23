import { useTranslation } from 'react-i18next'

import {
  useSiteIntegrationsDelete,
  useSiteIntegrationsUpdate,
} from '../../generated/site-orval/site-integrations/site-integrations.ts'
import { useDeleteResource } from '../../hooks/useDeleteResource.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'

export function useSenderActions(workspaceId: string) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  // A deleted provider is never restored: the person types its name to confirm.
  const deleteIntegrationMutation = useSiteIntegrationsDelete({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.settings.integrations.deleted)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.integrations.deleteError),
        ),
    },
  })
  const deleteIntegration = useDeleteResource({
    title: t(($) => $.settings.integrations.deleteTitle),
    consequence: t(($) => $.settings.integrations.deleteConsequence),
    remove: (id) => deleteIntegrationMutation.mutate({ workspaceId, integrationId: id }),
  })

  // Promoting a provider clears the channel's current default on the server; the QueryClient then
  // reads the list again.
  const update = useSiteIntegrationsUpdate({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.settings.integrations.defaultChanged)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.integrations.defaultError),
        ),
    },
  })
  return {
    deleteIntegration,
    isPending: update.isPending,
    makeDefault: (id: string) =>
      update.mutate({ workspaceId, integrationId: id, data: { isDefault: true } }),
  }
}
