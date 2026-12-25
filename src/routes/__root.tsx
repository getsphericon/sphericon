import type { QueryClient } from '@tanstack/react-query'
import { createRootRouteWithContext } from '@tanstack/react-router'

import { AppRoot } from '../components/AppRoot.tsx'
import { showPage } from '../i18n.ts'
import { pageHead } from '../utils/pageHead.ts'

// The pages a recipient reaches from a message.
const RECIPIENT_PAGES: ReadonlySet<string> = new Set(['/preferences', '/confirm'])

// The root is cross-cutting concerns only. Layout chrome lives in the per-area layouts
// (WorkspaceLayout, AccountLayout); auth pages render bare.
//
// The dashboard intentionally does NOT self-track into customer workspaces: that would
// pollute their event stream and break the install-status check. Dashboard product
// analytics, if added later, must use a separate collect key.
export const Route = createRootRouteWithContext<{ queryClient: QueryClient }>()({
  // A page a recipient opens is in the browser's language, every other one in the Instance's
  // (ADR 0381). A preload only fetches ahead: it leaves the page on screen as it is.
  beforeLoad: async ({ location, preload }) => {
    if (!preload) {
      await showPage({ recipient: RECIPIENT_PAGES.has(location.pathname) })
    }
  },
  head: (context) => pageHead(context),
  component: AppRoot,
})
