import { OrganizationRole } from '../generated/site-orval/models.ts'
import type { SiteUserResource } from '../generated/site-orval/models.ts'

// organizationHome is the Organization whose pages a User in no Workspace starts on (ADR 0411): the
// first they own, else the first they are a Billing member of that has a Billing page, or none.
export const organizationHome = ({ organizations }: SiteUserResource) =>
  organizations.find(({ role }) => role === OrganizationRole.owner) ??
  organizations.find(
    ({ role, accountLinkAvailable }) =>
      role === OrganizationRole.billing_member && accountLinkAvailable,
  )
