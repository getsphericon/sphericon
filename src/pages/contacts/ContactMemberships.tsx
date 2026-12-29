import { Divider, Group, Stack, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { EnrollmentStatus } from '../../components/EnrollmentStatus.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { RowLink } from '../../components/RowLink.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import type { SiteContactEnrollment } from '../../generated/site-orval/models.ts'
import {
  getSiteContactEnrollmentsListQueryOptions,
  getSiteContactSegmentsListSuspenseQueryOptions,
} from '../../generated/site-orval/site-contacts/site-contacts.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as enrollmentRoute } from '../../routes/workspaces/$workspaceId/automations_/$automationId/enrollments/$enrollmentId.tsx'
import { Route as contactsDetailRoute } from '../../routes/workspaces/$workspaceId/contacts_/$contactId/index.tsx'
import { Route as segmentRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/index.tsx'
import { withPage } from '../../searchSchemas.ts'
import { contactEnrollmentsListParams } from '../../utils/listParams.ts'

interface Props {
  workspaceId: string
  contactId: string
}

// What a Contact is a part of, under its fields: the Segments it is in now and the Automations it
// went through.
export function ContactMemberships(props: Props) {
  const { t } = useTranslation()
  return (
    <>
      <Stack gap="xs">
        <Divider label={t(($) => $.nav.segments)} labelPosition="left" />
        <QueryBoundary fallback={<BlockSkeleton />} errorTitle={t(($) => $.alerts.loadErrorTitle)}>
          <ContactSegments {...props} />
        </QueryBoundary>
      </Stack>
      <ContactEnrollments {...props} />
    </>
  )
}

function ContactSegments({ workspaceId, contactId }: Props) {
  const { t } = useTranslation()
  const { data: segments } = useSuspenseQuery(
    getSiteContactSegmentsListSuspenseQueryOptions(workspaceId, contactId),
  )
  if (segments.items.length === 0) {
    return (
      <Text size="sm" c="dimmed">
        {t(($) => $.contacts.noSegments)}
      </Text>
    )
  }
  return (
    <Group gap="md">
      {segments.items.map(({ id, name }) => (
        <AnchorLink key={id} to={segmentRoute.to} params={{ workspaceId, segmentId: id }} size="sm">
          {name}
        </AnchorLink>
      ))}
    </Group>
  )
}

function ContactEnrollments({ workspaceId, contactId }: Props) {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  const search = contactsDetailRoute.useSearch()
  const navigate = contactsDetailRoute.useNavigate()
  const enrollment = ({ id, automationId }: SiteContactEnrollment) => ({
    to: enrollmentRoute.to,
    params: { workspaceId, automationId, enrollmentId: id },
  })
  return (
    <PagedTable
      options={getSiteContactEnrollmentsListQueryOptions(
        workspaceId,
        contactId,
        contactEnrollmentsListParams(search),
      )}
      onPageChange={(next) => void navigate({ search: withPage(next), resetScroll: false })}
      loadErrorTitle={t(($) => $.alerts.loadErrorTitle)}
      collection={t(($) => $.nav.automations)}
      empty={{ title: t(($) => $.contacts.noAutomations) }}
      rowClick={{ link: enrollment }}
      columns={[
        {
          accessorKey: 'automationName',
          header: t(($) => $.automations.nameLabel),
          cell: ({ row: { original: record } }) => (
            <RowLink link={enrollment(record)}>{record.automationName}</RowLink>
          ),
        },
        {
          accessorKey: 'progressState',
          header: t(($) => $.automations.statusLabel),
          cell: ({ row: { original: record } }) => (
            <EnrollmentStatus progressState={record.progressState} />
          ),
        },
        {
          accessorKey: 'createdAt',
          header: t(($) => $.automations.enrolledAt),
          cell: ({ row: { original: record } }) => formatDateTime(record.createdAt),
        },
        {
          accessorKey: 'endedAt',
          header: t(($) => $.contacts.enrollmentEndedAt),
          cell: ({ row: { original: record } }) =>
            record.endedAt === null ? '-' : formatDateTime(record.endedAt),
        },
      ]}
    />
  )
}
