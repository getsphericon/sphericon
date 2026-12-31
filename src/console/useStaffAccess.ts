import { useQuery } from '@tanstack/react-query'

import type { StaffPermission } from '../generated/staff-orval/models.ts'
import { getStaffMeGetQueryOptions } from '../generated/staff-orval/staff-member/staff-member.ts'

// The same query guards the Staff console and refreshes its actions when current grants change.
export function useStaffAccess() {
  const { data, isError } = useQuery({ ...getStaffMeGetQueryOptions(), retry: false })
  return (permission: StaffPermission) =>
    !isError && (data?.permissions.includes(permission) ?? false)
}
