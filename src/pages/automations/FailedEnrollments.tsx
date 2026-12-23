import { Button, Drawer, Text } from '@mantine/core'
import { DataGrid } from '@mantine/data-grid'
import { useDisclosure } from '@mantine/hooks'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { ContactProfileLink } from '../../components/ContactProfileLink.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { getSiteEnrollmentsListSuspenseQueryOptions } from '../../generated/site-orval/site-automations/site-automations.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as editRoute } from '../../routes/workspaces/$workspaceId/automations_/$automationId/edit.tsx'
import { Route as enrollmentRoute } from '../../routes/workspaces/$workspaceId/automations_/$automationId/enrollments/$enrollmentId.tsx'
import { withPage } from '../../searchSchemas.ts'
import { failedEnrollmentsListParams } from '../../utils/listParams.ts'

/**
 * A button with the number of Enrollments an HTTP step failed, opening the reason each recorded.
 * Renders nothing while none failed.
 */
export function FailedEnrollments(props: { workspaceId: string; automationId: string }) {
  const { t } = useTranslation()
  // A count that fails to load leaves no button, as a count of none does.
  return (
    <QueryBoundary
      fallback={null}
      errorTitle={t(($) => $.automations.failedEnrollmentsLoadError)}
      renderError={() => null}
    >
      <FailedEnrollmentsButton {...props} />
    </QueryBoundary>
  )
}

function FailedEnrollmentsButton({
  workspaceId,
  automationId,
}: {
  workspaceId: string
  automationId: string
}) {
  const { t } = useTranslation()
  const { formatNumber } = useFormat()
  const [opened, { open, close }] = useDisclosure(false)
  const search = editRoute.useSearch()
  const pageNavigate = editRoute.useNavigate()
  // The count on the button is the total of the list unsearched, which the route's loader has read.
  const unsearched = useSuspenseQuery(
    getSiteEnrollmentsListSuspenseQueryOptions(
      workspaceId,
      automationId,
      failedEnrollmentsListParams({ page: 1 }),
    ),
  ).data
  const total = unsearched.totalItems
  if (total === 0) {
    return null
  }

  const title = t(($) => $.automations.failedEnrollmentsTitle)

  return (
    <>
      <Button variant="default" onClick={open}>
        {title} ({formatNumber(total)})
      </Button>
      <Drawer opened={opened} onClose={close} title={title} position="right" size="xl">
        <PagedTable
          onPageChange={(next) => void pageNavigate({ search: withPage(next) })}
          options={getSiteEnrollmentsListSuspenseQueryOptions(
            workspaceId,
            automationId,
            failedEnrollmentsListParams(search),
          )}
          search={search}
          searchField={
            <DataGrid.GlobalFilter
              placeholder={t(($) => $.automations.skippedEntriesContactFilter)}
            />
          }
          loadErrorTitle={t(($) => $.automations.failedEnrollmentsLoadError)}
          collection={title}
          empty={{ title: t(($) => $.automations.noFailedEnrollments) }}
          rowClick={{
            link: (record) => ({
              to: enrollmentRoute.to,
              params: { workspaceId, automationId, enrollmentId: record.id },
            }),
          }}
          columns={[
            {
              accessorKey: 'contactId',
              header: t(($) => $.automations.failedEnrollmentContact),
              cell: ({ row: { original: record } }) => (
                <ContactProfileLink workspaceId={workspaceId} contactId={record.contactId}>
                  {record.contactId}
                </ContactProfileLink>
              ),
            },
            {
              id: 'reason',
              header: t(($) => $.automations.failedEnrollmentReason),
              cell: ({
                row: {
                  original: { failure },
                },
              }) =>
                failure
                  ? t(($) => $.automations.failureKind[failure.kind], {
                      status: Number(failure.status),
                    })
                  : null,
            },
            {
              id: 'response',
              header: t(($) => $.automations.failedEnrollmentResponse),
              cell: ({
                row: {
                  original: { failure },
                },
              }) => (
                <Text size="sm" c="dimmed" lineClamp={2}>
                  {failure?.excerpt}
                </Text>
              ),
            },
          ]}
        />
      </Drawer>
    </>
  )
}
