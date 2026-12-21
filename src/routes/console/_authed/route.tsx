import { createFileRoute, redirect } from '@tanstack/react-router'

import { StaffLicenseFeature } from '../../../generated/staff-orval/models.ts'
import { clearStaffQueries } from '../../../queryClient.ts'
import { hasStaffErrorStatus } from '../../../utils/apiErrors.ts'
import { Route as consoleLoginRoute } from '../sign-in.tsx'

export const Route = createFileRoute('/console/_authed')({
  staticData: { providesMain: true },
  // Guarded by the Staff member session: anything but a signed-in Staff member (no cookie, an
  // expired one, or an Instance without the Staff sign-in, where the whole surface answers 404)
  // goes to the login. The Enterprise sections show when the License lists the `staff` feature
  // (ADR 0063); the Staff member's permission for a section comes from the profile. Every
  // signed-in Staff member reads the License, so no permission decides it. Both are read in
  // parallel and an expired License key shows in the next read (ADR 0035).
  beforeLoad: async ({ context }) => {
    const [{ getStaffMeGetQueryOptions }, { getStaffInstanceGetLicenseQueryOptions }] =
      await Promise.all([
        import('../../../generated/staff-orval/staff-member/staff-member.ts'),
        import('../../../generated/staff-orval/staffmember-instance/staffmember-instance.ts'),
      ])
    const [staff, license] = await Promise.all([
      context.queryClient.query({ ...getStaffMeGetQueryOptions(), retry: false }),
      context.queryClient.query({ ...getStaffInstanceGetLicenseQueryOptions(), retry: false }),
    ]).catch((error: unknown) => {
      if (hasStaffErrorStatus(error, [401, 404])) {
        clearStaffQueries(context.queryClient)
      }
      throw redirect({ to: consoleLoginRoute.to })
    })
    const enterprise = license.features.includes(StaffLicenseFeature.staff)
    return { staff, enterprise }
  },
})
