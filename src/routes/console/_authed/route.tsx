import { createFileRoute, redirect } from '@tanstack/react-router'

import { StaffLicenseFeature } from '../../../generated/staff/types.gen.ts'
import { hasErrorStatus } from '../../../utils/apiErrors.ts'
import { Route as consoleLoginRoute } from '../login.tsx'

export const Route = createFileRoute('/console/_authed')({
  staticData: { providesMain: true },
  // Guarded by the Staff member session: anything but a signed-in Staff member (no cookie, an
  // expired one, or an Instance without the Staff sign-in, where the whole surface answers 404)
  // goes to the login. The Enterprise sections show when the Instance state lists the `staff`
  // License feature (ADR 0063); the Staff member's permission for a section comes from the profile.
  // Both are read in parallel and an expired License key shows in the next read (ADR 0035). A
  // Staff member without the Instance settings read grant cannot read the Instance state (403) and
  // sees no Enterprise section.
  beforeLoad: async ({ context }) => {
    const { staffMeGetOptions, staffInstanceGetStateOptions } =
      await import('../../../generated/staff/@tanstack/react-query.gen.ts')
    const [staff, instance] = await Promise.all([
      context.queryClient.query({ ...staffMeGetOptions(), retry: false }),
      context.queryClient
        .query({ ...staffInstanceGetStateOptions(), retry: false })
        .catch((error: unknown) => {
          if (hasErrorStatus(error, [403])) {
            return undefined
          }
          throw error
        }),
    ]).catch((error: unknown) => {
      if (hasErrorStatus(error, [401, 404])) {
        context.queryClient.clear()
      }
      throw redirect({ to: consoleLoginRoute.to })
    })
    const enterprise = instance?.licenseFeatures.includes(StaffLicenseFeature.STAFF) ?? false
    return { staff, enterprise }
  },
})
