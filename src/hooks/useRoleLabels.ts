import { useTranslation } from 'react-i18next'

import type { SiteMembershipRole } from '../generated/site-orval/models.ts'

// useRoleLabels names a Workspace role, one per value of the contract: a value it gains fails the
// type until it is named here.
export function useRoleLabels(): Record<SiteMembershipRole, string> {
  const { t } = useTranslation()
  return {
    owner: t(($) => $.roles.owner),
    admin: t(($) => $.roles.admin),
    member: t(($) => $.roles.member),
  }
}
