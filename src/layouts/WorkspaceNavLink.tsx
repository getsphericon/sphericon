import type { ReactNode } from 'react'

import { NavLinkLink } from '../components/RouterLink.tsx'
import type { WorkspacePage } from '../components/RouterLink.tsx'
import type { ReportPeriod } from '../utils/reportPeriod.ts'
import { useViewing } from './useViewing.ts'

// A page of a Workspace's sidebar. It is current on its route and anything under it; an `exact`
// page (the index of an area) only on itself. `rightSection` sits at the end of the link, such as
// the count of Needs attention. An entry that several pages share names their `tabs` and is current
// on each of them.
export interface WorkspaceNavPage {
  route: { to: WorkspacePage }
  label: string
  icon?: ReactNode
  rightSection?: ReactNode
  exact?: boolean
  tabs?: { route: { to: WorkspacePage } }[]
}

// What a sidebar link carries along: the analytics period, from one report to the next.
export type WorkspaceNavSearch = ReportPeriod

// WorkspaceNavLink is one page of a Workspace's sidebar. The router's own active state drives the
// highlight: Mantine styles `aria-current="page"`, which the router sets. `search` is what the link
// carries along, such as the analytics period from one report to the next.
export function WorkspaceNavLink({
  workspaceId,
  page,
  search,
}: {
  workspaceId: string
  page: WorkspaceNavPage
  search?: WorkspaceNavSearch | undefined
}) {
  const viewing = useViewing(workspaceId)
  return (
    <NavLinkLink
      to={page.route.to}
      params={{ workspaceId }}
      {...(search ? { search } : {})}
      // The router marks a link current only on the page it leads to, not on the other tabs.
      {...(page.tabs && viewing(page) ? { active: true, 'aria-current': 'page' as const } : {})}
      label={page.label}
      leftSection={page.icon}
      rightSection={page.rightSection}
      activeOptions={{ exact: page.exact ?? false }}
    />
  )
}
