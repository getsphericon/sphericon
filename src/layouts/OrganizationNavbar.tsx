import { Stack } from '@mantine/core'
import {
  IconArrowLeft,
  IconCreditCard,
  IconHistory,
  IconKey,
  IconSettings,
  IconStack2,
  IconUsers,
} from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { Icon } from '../components/Icon.tsx'
import { NavLinkLink } from '../components/RouterLink.tsx'
import { OrganizationRole } from '../generated/site-orval/models.ts'
import { getSiteUserGetMeQueryOptions } from '../generated/site-orval/site-user/site-user.ts'
import { getSiteWorkspacesListQueryOptions } from '../generated/site-orval/site-workspaces/site-workspaces.ts'
import { useOrganizationAuditLogOffered } from '../hooks/useOrganizationAuditLogOffered.ts'
import { Route as indexRoute } from '../routes/index.tsx'
import { Route as auditLogRoute } from '../routes/organizations/$organizationId/audit-log.tsx'
import { Route as billingRoute } from '../routes/organizations/$organizationId/billing.tsx'
import { Route as generalRoute } from '../routes/organizations/$organizationId/general.tsx'
import { Route as peopleRoute } from '../routes/organizations/$organizationId/people.tsx'
import { Route as tokensRoute } from '../routes/organizations/$organizationId/tokens.tsx'
import { Route as workspacesRoute } from '../routes/organizations/$organizationId/workspaces.tsx'
import { organizationHome } from '../utils/organizationHome.ts'

// OrganizationNavbar is the sidebar of an Organization's pages: a way back to the Workspaces, then
// a link per page the User's role opens: a Billing member has Billing alone (ADR 0411).
export function OrganizationNavbar({ organizationId }: { organizationId: string }) {
  const { t } = useTranslation()
  const me = useQuery(getSiteUserGetMeQueryOptions()).data
  const organization = me?.organizations.find(({ id }) => id === organizationId)
  const workspaces = useQuery(getSiteWorkspacesListQueryOptions()).data
  const auditOffered = useOrganizationAuditLogOffered(
    organizationId,
    organization?.role === OrganizationRole.owner,
  )
  // A User in no Workspace starts here and has no dashboard to go back to (ADR 0411).
  const nowhereBack =
    workspaces?.length === 0 && me !== undefined && organizationHome(me) !== undefined

  return (
    <Stack gap={0}>
      {nowhereBack ? null : (
        <NavLinkLink
          to={indexRoute.to}
          label={t(($) => $.account.backToDashboard)}
          leftSection={<Icon icon={IconArrowLeft} />}
          activeOptions={{ exact: true }}
        />
      )}
      {organization?.role === OrganizationRole.owner ? (
        <>
          <NavLinkLink
            to={generalRoute.to}
            params={{ organizationId }}
            label={t(($) => $.settings.nav.general)}
            leftSection={<Icon icon={IconSettings} />}
          />
          <NavLinkLink
            to={peopleRoute.to}
            params={{ organizationId }}
            label={t(($) => $.nav.people)}
            leftSection={<Icon icon={IconUsers} />}
          />
          <NavLinkLink
            to={workspacesRoute.to}
            params={{ organizationId }}
            label={t(($) => $.organization.workspaces.title)}
            leftSection={<Icon icon={IconStack2} />}
          />
          <NavLinkLink
            to={tokensRoute.to}
            params={{ organizationId }}
            label={t(($) => $.organization.tokens.title)}
            leftSection={<Icon icon={IconKey} />}
          />
          {auditOffered ? (
            <NavLinkLink
              to={auditLogRoute.to}
              params={{ organizationId }}
              label={t(($) => $.settings.nav.auditLog)}
              leftSection={<Icon icon={IconHistory} />}
            />
          ) : null}
        </>
      ) : null}
      {organization?.accountLinkAvailable ? (
        <NavLinkLink
          to={billingRoute.to}
          params={{ organizationId }}
          label={t(($) => $.organization.billing)}
          leftSection={<Icon icon={IconCreditCard} />}
        />
      ) : null}
    </Stack>
  )
}
