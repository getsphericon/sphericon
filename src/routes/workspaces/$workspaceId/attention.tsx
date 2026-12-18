import { createFileRoute } from '@tanstack/react-router'

import { i18n } from '../../../i18n.ts'
import { workspacePageHead } from '../../../utils/pageHead.ts'

// Needs attention: what in the Workspace needs a member's action now, a page of its own (ADR 0209).
export const Route = createFileRoute('/workspaces/$workspaceId/attention')({
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.attention.title),
    ),
})
