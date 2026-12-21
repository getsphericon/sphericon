import { useTranslation } from 'react-i18next'

import {
  siteIntegrationsDeleteMutation,
  siteIntegrationsUpdateMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import { useDeleteResource } from '../../hooks/useDeleteResource.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'

export function useSenderActions(workspaceId: string) {
  const { t } = useTranslation()
  // A deleted provider is never restored: the person types its name to confirm.
  const deleteIntegration = useDeleteResource({
    mutation: siteIntegrationsDeleteMutation(),
    pathOf: (id) => ({ workspaceId, integrationId: id }),
    successMessage: t(($) => $.settings.integrations.deleted),
    errorTitle: t(($) => $.settings.integrations.deleteError),
    consequence: t(($) => $.settings.integrations.deleteConsequence),
  })

  // Promoting a provider clears the channel's current default on the server; the QueryClient then
  // reads the list again.
  const update = useResourceMutation({
    mutation: siteIntegrationsUpdateMutation(),
    successMessage: t(($) => $.settings.integrations.defaultChanged),
    errorTitle: t(($) => $.settings.integrations.defaultError),
  })
  return {
    deleteIntegration,
    isPending: update.isPending,
    makeDefault: (id: string) =>
      update.mutate({ path: { workspaceId, integrationId: id }, body: { isDefault: true } }),
  }
}
