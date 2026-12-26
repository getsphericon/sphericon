import { redirect } from '@tanstack/react-router'

import type { ConsoleSection } from '#core/console/section.ts'
import { StaffLicenseFeature, StaffPermission } from '#core/generated/staff-orval/models.ts'

import { Route as consoleWorkspacesRoute } from './routes/console/_authed/_enterprise/workspaces.index.tsx'
import { WorkspacesLink } from './WorkspacesLink.tsx'

// The Workspaces (ADR 0063): offered to licensed Staff with the viewing grant.
export const consoleSection: ConsoleSection = {
  offered: ({ features, can }) =>
    features.includes(StaffLicenseFeature.staff) && can(StaffPermission.workspacesread),
  redirect: () => redirect({ to: consoleWorkspacesRoute.to }),
  NavLink: WorkspacesLink,
}
