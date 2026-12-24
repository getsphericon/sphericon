import { createFileRoute, stripSearchParams } from '@tanstack/react-router'

import { i18n } from '../../../i18n.ts'
import { workspacePageHead } from '../../../utils/pageHead.ts'
import { DEFAULT_OVERVIEW_RANGE, reportPeriodSearch } from '../../../utils/reportPeriod.ts'

// The overview: its period is in the search params once one is picked.
export const Route = createFileRoute('/workspaces/$workspaceId/')({
  validateSearch: reportPeriodSearch(DEFAULT_OVERVIEW_RANGE),
  search: { middlewares: [stripSearchParams({ range: DEFAULT_OVERVIEW_RANGE })] },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.nav.overview),
    ),
})
