import { useQuery } from '@tanstack/react-query'

import { staffMeGetOptions } from '../generated/staff/@tanstack/react-query.gen.ts'
import type { StaffPermission } from '../generated/staff/types.gen.ts'

// The same query guards the console and refreshes its actions when current grants change.
export function useStaffAccess() {
  const { data, isError } = useQuery({ ...staffMeGetOptions(), retry: false })
  return (permission: StaffPermission) =>
    !isError && (data?.permissions.includes(permission) ?? false)
}
