import { IconBuilding, IconCreditCard } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { OrganizationRole } from '../generated/site-orval/models.ts'
import { getSiteUserGetMeQueryOptions } from '../generated/site-orval/site-user/site-user.ts'
import { Route as billingRoute } from '../routes/organizations/$organizationId/billing.tsx'
import { Route as generalRoute } from '../routes/organizations/$organizationId/general.tsx'
import { Icon } from './Icon.tsx'
import { MenuItemLink } from './RouterLink.tsx'

// The entries of a menu to the pages of the Organizations the User has a role in (ADR 0411): none
// for most, who have no role in any. An Organization Owner is led to its pages, a Billing member to
// its Billing page alone, where there is one.
export function OrganizationMenuItems() {
  const { t } = useTranslation()
  const me = useQuery(getSiteUserGetMeQueryOptions()).data

  return me?.organizations.map(({ id, name, role, accountLinkAvailable }) => {
    if (role === OrganizationRole.owner) {
      return (
        <MenuItemLink
          key={id}
          to={generalRoute.to}
          params={{ organizationId: id }}
          leftSection={<Icon icon={IconBuilding} />}
        >
          {t(($) => $.organization.menuEntry, { name })}
        </MenuItemLink>
      )
    }
    return accountLinkAvailable ? (
      <MenuItemLink
        key={id}
        to={billingRoute.to}
        params={{ organizationId: id }}
        leftSection={<Icon icon={IconCreditCard} />}
      >
        {t(($) => $.organization.billingMenuEntry, { name })}
      </MenuItemLink>
    ) : null
  })
}
