import { Stack, Text } from '@mantine/core'
import { useQuery, useQueryClient, useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import {
  AuditExportAction,
  AuditFilterBar,
  AuditLogTable,
} from '../../components/AuditLogTable.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { TableSkeleton } from '../../components/Skeletons.tsx'
import { OrganizationAuditAction as zOrganizationAuditAction } from '../../generated/site-orval/forms.ts'
import {
  getSiteOrganizationAuditExportSuspenseQueryOptions,
  getSiteOrganizationAuditFacetsSuspenseQueryOptions,
  getSiteOrganizationAuditListQueryOptions,
} from '../../generated/site-orval/site-organization-audit/site-organization-audit.ts'
import { useTimeZone } from '../../hooks/useFormat.ts'
import { Route as auditLogRoute } from '../../routes/organizations/$organizationId/audit-log.tsx'
import { Route as organizationRoute } from '../../routes/organizations/$organizationId/route.tsx'
import { withPage } from '../../searchSchemas.ts'
import { hasErrorStatus } from '../../utils/apiErrors.ts'
import { auditQuery, withAction } from '../../utils/auditFilter.ts'
import { organizationAuditListParams } from '../../utils/listParams.ts'

// The API answers 402 without an Enterprise license and 403 to a Billing member; in both cases
// the log is simply not offered.
const HIDDEN_STATUSES = [402, 403]

const isHidden = (error: unknown) => hasErrorStatus(error, HIDDEN_STATUSES)

// The log narrowed by the route's search, the single owner of its filter and page.
function OrganizationAuditTable({ organizationId }: { organizationId: string }) {
  const timeZone = useTimeZone()
  const queryClient = useQueryClient()
  const navigate = auditLogRoute.useNavigate()
  const { page, ...filter } = auditLogRoute.useSearch()
  const facets = useSuspenseQuery(
    getSiteOrganizationAuditFacetsSuspenseQueryOptions(organizationId),
  )
  // A new filter leaves the page out of the search, which starts again from the first.
  const setFilter = (next: typeof filter) => void navigate({ search: next })

  return (
    <AuditLogTable
      options={getSiteOrganizationAuditListQueryOptions(
        organizationId,
        organizationAuditListParams(filter, page, timeZone),
      )}
      filter={filter}
      onFilterChange={setFilter}
      onPageChange={(next) => void navigate({ search: withPage(next) })}
      filterBar={
        <AuditFilterBar
          facets={facets.data}
          filter={filter}
          onFilterChange={setFilter}
          withAction={(value) => withAction(filter, value, zOrganizationAuditAction)}
        />
      }
      tableActions={
        <AuditExportAction
          load={async () =>
            queryClient.query({
              ...getSiteOrganizationAuditExportSuspenseQueryOptions(
                organizationId,
                auditQuery(filter, timeZone),
              ),
              staleTime: 0,
              gcTime: 0,
            })
          }
          fileName={`organization-audit-log-${organizationId}.csv`}
        />
      }
    />
  )
}

// OrganizationAuditLogPage is the Organization audit log (ADR 0411), for its Organization Owners:
// who changed the Organization itself and when. It shows no log without a license or when the API
// refuses it.
export function OrganizationAuditLogPage() {
  const { t } = useTranslation()
  const { organizationId } = organizationRoute.useParams()
  const probe = useQuery(getSiteOrganizationAuditListQueryOptions(organizationId, { pageSize: 1 }))

  return (
    <Stack>
      <PageHeader title={t(($) => $.settings.nav.auditLog)}>{null}</PageHeader>
      {isHidden(probe.error) ? null : (
        <>
          <Text variant="description" c="dimmed" size="sm">
            {t(($) => $.organization.auditLog.description)}
          </Text>
          <QueryBoundary
            fallback={<TableSkeleton />}
            errorTitle={t(($) => $.settings.auditLog.loadError)}
            renderError={(error) => (isHidden(error) ? null : undefined)}
          >
            <OrganizationAuditTable organizationId={organizationId} />
          </QueryBoundary>
        </>
      )}
    </Stack>
  )
}
