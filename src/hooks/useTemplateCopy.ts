import { useQueryClient } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { siteTemplatesGetOptions } from '../generated/site/@tanstack/react-query.gen.ts'
import type { SiteEmailTemplateResource } from '../generated/site/types.gen.ts'
import { Route as workspaceRoute } from '../routes/workspaces/$workspaceId/route.tsx'
import { useResourceMutation } from './useResourceMutation.ts'

// useTemplateCopy copies a Template into a message being written: a copy, never a reference (ADR
// 0003). `mutate(id)` reads the Template as it is stored now and hands it to `onCopied`, which
// writes its content into the form; editing the Template afterwards changes nothing there.
export function useTemplateCopy(onCopied: (template: SiteEmailTemplateResource) => void) {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const queryClient = useQueryClient()
  return useResourceMutation({
    mutation: {
      mutationFn: async (id: string) =>
        queryClient.query({
          ...siteTemplatesGetOptions({ path: { workspaceId, id } }),
          staleTime: 0,
        }),
    },
    invalidate: false,
    errorTitle: t(($) => $.alerts.templateLoadErrorTitle),
    onDone: onCopied,
  })
}
