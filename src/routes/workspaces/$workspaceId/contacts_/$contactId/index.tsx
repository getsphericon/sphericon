import { createFileRoute } from '@tanstack/react-router'

import { i18n } from '../../../../../i18n.ts'
import { workspacePageHead } from '../../../../../utils/pageHead.ts'

declare module '@tanstack/react-router' {
  interface HistoryState {
    // The likely typo a Contact's create found (ADR 0238), carried to the page the create opens.
    // `email` is the address it was found in: of any other address there is nothing to ask.
    emailTypo?: { email: string; suggestion: string } | undefined
  }
}

export const Route = createFileRoute('/workspaces/$workspaceId/contacts_/$contactId/')({
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.pageTitles.contact),
    ),
})
