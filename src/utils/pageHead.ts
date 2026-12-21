import { compact } from 'es-toolkit'

import { i18n } from '../i18n.ts'

// What a route's `head` is given that the title reads: whether the route ended in not found.
interface HeadContext {
  match: { _notFound?: boolean | undefined }
}

// The browser title of a page: its own title, the Workspace's name on a page of one, then the
// product. Every page's route sets it in its `head`, and the router shows the title of the deepest
// route that sets one (TanStack Router, "Document Head Management"). A route that ended in not
// found is titled so, as is a path no route matches (the root's `head`).
export function pageHead(
  { match: { _notFound: notFound } }: HeadContext,
  title?: string,
  workspace?: string,
) {
  const page = notFound ? i18n.t(($) => $.notFound.title) : title
  return { meta: [{ title: compact([page, workspace, 'sphericon']).join(' · ') }] }
}

// pageHead for a page of a Workspace, named from the Workspaces its layout route put in the context.
export function workspacePageHead(
  context: HeadContext & {
    match: { context: { workspaces: readonly { id: string; name: string }[] } }
    params: { workspaceId: string }
  },
  title: string,
) {
  const { match, params } = context
  const workspace = match.context.workspaces.find(({ id }) => id === params.workspaceId)?.name
  return pageHead(context, title, workspace)
}
