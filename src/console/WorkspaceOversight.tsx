import { Navigate, Outlet } from '@tanstack/react-router'

import { StaffPermission } from '../generated/staff/types.gen.ts'
import { Route as consoleHomeRoute } from '../routes/console/_authed/index.tsx'
import { useStaffAccess } from './useStaffAccess.ts'

export function WorkspaceOversight() {
  const can = useStaffAccess()
  return can(StaffPermission.WORKSPACES_READ) ? <Outlet /> : <Navigate to={consoleHomeRoute.to} />
}
