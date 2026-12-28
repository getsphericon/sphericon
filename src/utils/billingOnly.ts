import { OrganizationRole } from '../generated/site-orval/models.ts'
import type { SiteUserResource } from '../generated/site-orval/models.ts'

// billingOnly is the Organization whose Billing page is all a User in no Workspace has (ADR 0411):
// the first they are a Billing member of that has such a page, or none.
export const billingOnly = ({ organizations }: SiteUserResource) =>
  organizations.find(
    ({ role, accountLinkAvailable }) =>
      role === OrganizationRole.billing_member && accountLinkAvailable,
  )
