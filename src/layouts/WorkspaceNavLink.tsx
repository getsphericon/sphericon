import type { ReactNode } from 'react'

import { NavLinkLink } from '../components/RouterLink.tsx'
import type { WorkspacePage } from '../components/RouterLink.tsx'
import type { SiteAnalyticsRange } from '../generated/site/types.gen.ts'

// A page of a Workspace's sidebar. It is current on its route and anything under it; an `exact`
// page (the index of an area) only on itself.
export interface WorkspaceNavPage {
  route: { to: WorkspacePage }
  label: string
  icon?: ReactNode
  exact?: boolean
}

// WorkspaceNavLink is one page of a Workspace's sidebar. The router's own active state drives the
// highlight: Mantine styles `aria-current="page"`, which the router sets. `search` is what the link
// carries along, such as the analytics window from one report to the next.
export function WorkspaceNavLink({
  workspaceId,
  page,
  search,
}: {
  workspaceId: string
  page: WorkspaceNavPage
  search?: { range: SiteAnalyticsRange | undefined } | undefined
}) {
  return (
    <NavLinkLink
      to={page.route.to}
      params={{ workspaceId }}
      {...(search ? { search } : {})}
      label={page.label}
      leftSection={page.icon}
      activeOptions={{ exact: page.exact ?? false }}
    />
  )
}
