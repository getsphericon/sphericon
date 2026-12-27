import { createFileRoute } from '@tanstack/react-router'

import type { ResultMatcher } from '../../../../../../generated/site-orval/models.ts'
import { i18n } from '../../../../../../i18n.ts'
import { workspacePageHead } from '../../../../../../utils/pageHead.ts'

declare module '@tanstack/react-router' {
  interface HistoryState {
    // The goal chosen among the suggested ones, which fills the new Result's form.
    resultSuggestion?: ResultMatcher
  }
}

export const Route = createFileRoute('/workspaces/$workspaceId/settings/_general/results/new')({
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.settings.results.addTitle),
    ),
})
