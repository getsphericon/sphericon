import { Button, Drawer, Text } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { ContactProfileLink } from '../../components/ContactProfileLink.tsx'
import { DataTable } from '../../components/DataTable.tsx'
import { TableRefresh } from '../../components/TableRefresh.tsx'
import { siteEnrollmentsListOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { contactProfile } from '../../utils/contactProfile.ts'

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
  const failedQuery = useQuery(
    siteEnrollmentsListOptions({
      path: { workspaceId, automationId },
      query: { status: 'failed' },
    }),
  )

  const failed = (failedQuery.data?.items ?? []).flatMap(({ id, contactId, failure }) =>
    failure ? [{ id, contactId, failure }] : [],
  )
  if (failed.length === 0) {
    return null
  }

  const title = t(($) => $.automations.failedEnrollmentsTitle)

  return (
    <>
      <Button color="red" variant="light" onClick={open}>
        {title} ({formatNumber(failed.length)})
      </Button>
      <Drawer opened={opened} onClose={close} title={title} position="right" size="xl">
        <TableRefresh
          queryKey={
            siteEnrollmentsListOptions({
              path: { workspaceId, automationId },
              query: { status: 'failed' },
            }).queryKey
          }
        />
        <DataTable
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
        />
      </Drawer>
    </>
  )
}
