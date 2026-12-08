import { Button, Drawer, Text } from '@mantine/core'
import { DataGrid } from '@mantine/data-grid'
import { useDisclosure } from '@mantine/hooks'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { ContactProfileLink } from '../../components/ContactProfileLink.tsx'
import { DataTable } from '../../components/DataTable.tsx'
import type { GridQuery } from '../../components/useGridQuery.ts'
import { useGridQuery } from '../../components/useGridQuery.ts'
import { siteEnrollmentsListOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { contactProfile } from '../../utils/contactProfile.ts'
import { serverPage } from '../../utils/serverPage.ts'

/**
 * A button with the number of Enrollments an HTTP step failed, opening the reason each recorded.
 * Renders nothing while none failed.
 */
export function FailedEnrollments({
  workspaceId,
  automationId,
}: {
  workspaceId: string
  automationId: string
}) {
  const { t } = useTranslation()
  const { formatNumber } = useFormat()
  const [opened, { open, close }] = useDisclosure(false)
  const listOptions = siteEnrollmentsListOptions({
    path: { workspaceId, automationId },
    query: { status: 'failed', withFailure: true },
  })
  const failedQuery = useQuery(listOptions)

  const [params, setParams] = useState<GridQuery>({})
  const grid = useGridQuery(params, setParams)
  const filteredOptions = siteEnrollmentsListOptions({
    path: { workspaceId, automationId },
    query: { status: 'failed', withFailure: true, ...grid.query },
  })
  const page = useQuery({
    ...filteredOptions,
    enabled: opened,
    placeholderData: keepPreviousData,
  }).data
  const failed = (page?.items ?? []).flatMap(({ id, contactId, failure }) =>
    failure ? [{ id, contactId, failure }] : [],
  )
  const total = failedQuery.data?.totalItems ?? 0
  if (total === 0) {
    return null
  }

  const title = t(($) => $.automations.failedEnrollmentsTitle)

  return (
    <>
      <Button color="red" variant="light" onClick={open}>
        {title} ({formatNumber(total)})
      </Button>
      <Drawer opened={opened} onClose={close} title={title} position="right" size="xl">
        <DataTable
          searchPlaceholder={t(($) => $.automations.skippedEntriesContactFilter)}
          options={{ ...grid.options, ...(page && serverPage(page, grid.setPage)) }}
          refreshQueryKey={filteredOptions.queryKey}
          mt="md"
          data={failed}
          rowClick={{ link: (record) => contactProfile(workspaceId, record.contactId) }}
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
                t(($) => $.automations.failureKind[failure.kind], {
                  status: Number(failure.status),
                }),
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
                  {failure.excerpt}
                </Text>
              ),
            },
          ]}
        >
          {page && page.totalPages > 1 && <DataGrid.Footer withPageSize={false} />}
        </DataTable>
      </Drawer>
    </>
  )
}
