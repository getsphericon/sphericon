import { createFileRoute } from '@tanstack/react-router'

import { i18n } from '../../../../i18n.ts'
import { listTextSearch } from '../../../../searchSchemas.ts'
import { workspacePageHead } from '../../../../utils/pageHead.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/custom-fields/')({
  validateSearch: listTextSearch,
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.nav.customFields),
    ),
})
