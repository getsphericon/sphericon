import { Navigate, Outlet } from '@tanstack/react-router'

import { StaffPermission } from '../generated/staff-orval/models.ts'
import { Route as consoleHomeRoute } from '../routes/console/_authed/index.tsx'
import { useStaffAccess } from './useStaffAccess.ts'

export function WorkspaceOversight() {
  const can = useStaffAccess()
  return can(StaffPermission.workspacesread) ? <Outlet /> : <Navigate to={consoleHomeRoute.to} />
}
