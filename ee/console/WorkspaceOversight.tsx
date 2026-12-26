import { Navigate, Outlet } from '@tanstack/react-router'

import { useStaffAccess } from '#core/console/useStaffAccess.ts'
import { StaffPermission } from '#core/generated/staff-orval/models.ts'
import { Route as consoleHomeRoute } from '#core/routes/console/_authed/index.tsx'

export function WorkspaceOversight() {
  const can = useStaffAccess()
  return can(StaffPermission.workspacesread) ? <Outlet /> : <Navigate to={consoleHomeRoute.to} />
}
