import { createFileRoute } from '@tanstack/react-router'

import { i18n } from '../../../../../i18n.ts'
import { workspacePageHead } from '../../../../../utils/pageHead.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/contacts/imports/$importId')({
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.pageTitles.contactImportDetails),
    ),
})
