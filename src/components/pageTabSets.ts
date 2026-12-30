import { useTranslation } from 'react-i18next'

import { Route as capturedMessagesRoute } from '../routes/workspaces/$workspaceId/captured-messages/index.tsx'
import { Route as messagesRoute } from '../routes/workspaces/$workspaceId/messages/index.tsx'
import type { WorkspacePage } from './RouterLink.tsx'

interface PageTab {
  route: { to: WorkspacePage }
  label: string
}

// The pages that share one entry of the navigation (ADR 0423): the entry's name, which heads each
// of them and ends their path (ADR 0395), and a tab for each. The entry opens the first.
export interface PageTabSet {
  title: string
  tabs: [PageTab, ...PageTab[]]
}

export function useMessagesTabs(): PageTabSet {
  const { t } = useTranslation()
  return {
    title: t(($) => $.nav.messages),
    tabs: [
      { route: messagesRoute, label: t(($) => $.pageTabs.sent) },
      { route: capturedMessagesRoute, label: t(($) => $.pageTabs.testInbox) },
    ],
  }
}
