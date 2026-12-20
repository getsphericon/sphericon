import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import { z } from 'zod'

import { i18n } from '../../../../i18n.ts'
import { workspacePageHead } from '../../../../utils/pageHead.ts'

// The tabs of the page, in the order they show.
export const TEAM_TABS = ['members', 'invitations', 'access'] as const
const DEFAULT_TAB = 'members'

export const Route = createFileRoute('/workspaces/$workspaceId/settings/team')({
  // The open tab is part of the URL, so a tab is linkable; an unknown one opens the default.
  validateSearch: z.object({ tab: z.enum(TEAM_TABS).default(DEFAULT_TAB).catch(DEFAULT_TAB) }),
  search: { middlewares: [stripSearchParams({ tab: DEFAULT_TAB })] },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.settings.nav.team),
    ),
})
