import type { ReactNode } from 'react'

import { NavLinkLink } from '../components/RouterLink.tsx'
import type { WorkspacePage } from '../components/RouterLink.tsx'
import type { SiteAnalyticsRange } from '../generated/site-orval/models.ts'

// A page of a Workspace's sidebar. It is current on its route and anything under it; an `exact`
// page (the index of an area) only on itself. `rightSection` sits at the end of the link, such as
// the count of Needs attention.
export interface WorkspaceNavPage {
  route: { to: WorkspacePage }
  label: string
  icon?: ReactNode
  rightSection?: ReactNode
  exact?: boolean
}

// What a sidebar link carries along: the analytics window, from one report to the next.
export interface WorkspaceNavSearch {
  range: SiteAnalyticsRange | undefined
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
  search?: WorkspaceNavSearch | undefined
}) {
  return (
    <NavLinkLink
      to={page.route.to}
      params={{ workspaceId }}
      {...(search ? { search } : {})}
      label={page.label}
      leftSection={page.icon}
      rightSection={page.rightSection}
      activeOptions={{ exact: page.exact ?? false }}
    />
  )
}
