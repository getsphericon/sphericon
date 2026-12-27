import { useSuspenseQuery } from '@tanstack/react-query'
import { useLocation } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { matcherDraft, NO_MATCHER } from '../../../components/matcher/matcherDraft.ts'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { RoutedDialog } from '../../../components/RoutedDialog.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { useSiteWorkspaceResultsCreate } from '../../../generated/site-orval/site-workspace-results/site-workspace-results.ts'
import { Route as workspaceRoute } from '../../../routes/workspaces/$workspaceId/route.tsx'
import { Route as generalRoute } from '../../../routes/workspaces/$workspaceId/settings/_general/index.tsx'
import { can } from '../../../utils/permissions.ts'
import { workspaceOptions } from '../../../utils/workspace.ts'
import { ResultForm } from './ResultForm.tsx'

// The new Result's dialog is over the settings, at an address of its own (ADR 0348). A goal chosen
// among the suggestions comes in the history entry and fills the form; nothing is saved until the
// person saves.
export function NewResultModal() {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const { data: workspace } = useSuspenseQuery(workspaceOptions(workspaceId))
  const suggestion = useLocation({ select: (location) => location.state.resultSuggestion })
  const create = useSiteWorkspaceResultsCreate()

  return (
    <RoutedDialog
      list={generalRoute.to}
      title={t(($) => $.settings.results.addTitle)}
      size="lg"
      allowed={can(workspace, 'results:manage')}
    >
      {(close) => (
        <QueryBoundary
          fallback={<BlockSkeleton />}
          errorTitle={t(($) => $.settings.results.saveError)}
        >
          <ResultForm
            name=""
            matcher={suggestion ? matcherDraft(suggestion) : NO_MATCHER}
            pending={create.isPending}
            onCancel={() => close()}
            save={async (data) => {
              await create.mutateAsync(
                { workspaceId, data },
                { onSuccess: () => close({ replace: true }) },
              )
            }}
          />
        </QueryBoundary>
      )}
    </RoutedDialog>
  )
}
