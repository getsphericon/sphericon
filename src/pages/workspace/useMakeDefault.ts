import { useTranslation } from 'react-i18next'

import { siteIntegrationsUpdateMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'

export function useMakeDefault() {
  const { t } = useTranslation()
  // Promoting a provider clears the channel's current default on the server; the QueryClient then
  // reads the list again.
  return useResourceMutation({
    mutation: siteIntegrationsUpdateMutation(),
    successMessage: t(($) => $.settings.integrations.defaultChanged),
    errorTitle: t(($) => $.settings.integrations.defaultError),
  })
}
