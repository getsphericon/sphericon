import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import { z } from 'zod'

import { i18n } from '../../../i18n.ts'
import { overviewRangeParam, DEFAULT_OVERVIEW_RANGE } from '../../../utils/analyticsRange.ts'
import { workspacePageHead } from '../../../utils/pageHead.ts'

// The overview: its period is the `range` search param once one is picked.
export const Route = createFileRoute('/workspaces/$workspaceId/')({
  validateSearch: z.object({ range: overviewRangeParam }),
  search: { middlewares: [stripSearchParams({ range: DEFAULT_OVERVIEW_RANGE })] },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.nav.overview),
    ),
})
