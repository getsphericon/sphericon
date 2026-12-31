import type { ComponentType } from 'react'

import type { StaffLicenseFeature, StaffPermission } from '../generated/staff-orval/models.ts'

// What a Staff member may open: the License features in effect on the Instance and their own
// permissions.
interface ConsoleAccess {
  features: readonly StaffLicenseFeature[]
  can: (permission: StaffPermission) => boolean
}

// The section an Edition adds to the Staff console. Where it is offered the Staff console opens on it, in
// place of the core's home.
export interface ConsoleSection {
  offered: (access: ConsoleAccess) => boolean
  // The redirect to the section's first page, for a route guard to throw.
  redirect: () => unknown
  // The section's entry in the Staff console's menu.
  NavLink: ComponentType
}
