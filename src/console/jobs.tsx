import { Button, Group, Modal, Stack, Tabs, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useLocation, useRouter } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../components/DataTable.tsx'
import { PageHeader } from '../components/PageHeader.tsx'
import { QueryBoundary } from '../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../components/Skeletons.tsx'
import {
  staffJobsCancelMutation,
  staffJobsDeleteMutation,
  staffJobsGetOptions,
  staffJobsListQueuesOptions,
  staffJobsPauseQueueMutation,
  staffJobsResumeQueueMutation,
  staffJobsRetryMutation,
} from '../generated/staff/@tanstack/react-query.gen.ts'
import type { StaffJob, StaffJobQueue } from '../generated/staff/types.gen.ts'
import { StaffJobState, StaffPermission } from '../generated/staff/types.gen.ts'
import { useConfirmation } from '../hooks/useConfirmation.tsx'
import { useResourceMutation } from '../hooks/useResourceMutation.ts'
import { Route, staffJobsListQuery } from '../routes/console/_authed/jobs.tsx'
import { useStaffAccess } from './useStaffAccess.ts'

function JobDetails({ id, onClose }: { id: string; onClose: () => void }) {
  const { t } = useTranslation()
  const job = useSuspenseQuery(staffJobsGetOptions({ path: { id } })).data

  return (
    <Stack>
      <Text>{job.kind}</Text>
      <Text size="sm" c="dimmed">
        {job.state}
      </Text>
      <Text size="sm">
        {t(($) => $.console.jobs.attempt, { attempt: job.attempt, max: job.maxAttempts })}
      </Text>
      <JobActions job={job} onClose={onClose} />
    </Stack>
  )
}

const jobActions = {
  [StaffJobState.AVAILABLE]: { retry: true, cancel: true, delete: true },
  [StaffJobState.CANCELLED]: { retry: true, cancel: false, delete: true },
  [StaffJobState.COMPLETED]: { retry: true, cancel: false, delete: true },
  [StaffJobState.DISCARDED]: { retry: true, cancel: false, delete: true },
  [StaffJobState.PENDING]: { retry: true, cancel: true, delete: true },
  [StaffJobState.RETRYABLE]: { retry: true, cancel: true, delete: true },
  [StaffJobState.RUNNING]: { retry: false, cancel: true, delete: false },
  [StaffJobState.SCHEDULED]: { retry: true, cancel: true, delete: true },
} satisfies Record<StaffJobState, { retry: boolean; cancel: boolean; delete: boolean }>

function JobActions({ job, onClose }: { job: StaffJob; onClose: () => void }) {
  const { t } = useTranslation()
  const can = useStaffAccess()
  const confirm = useConfirmation()
  const errorTitle = t(($) => $.console.jobs.changeError)
  const retry = useResourceMutation({ mutation: staffJobsRetryMutation(), errorTitle })
  const cancel = useResourceMutation({ mutation: staffJobsCancelMutation(), errorTitle })
  const remove = useResourceMutation({
    mutation: staffJobsDeleteMutation(),
    errorTitle,
    onDone: onClose,
  })
  const path = { id: job.id }
  const allowed = jobActions[job.state]

  function cancelJob() {
    confirm({
      title: t(($) => $.console.jobs.cancelTitle, { id: job.id }),
      description: t(($) => $.console.jobs.cancelMessage),
      confirmLabel: t(($) => $.console.jobs.cancel),
      onConfirm: () => cancel.mutate({ path }),
    })
  }

  function removeJob() {
    confirm({
      title: t(($) => $.console.jobs.deleteTitle, { id: job.id }),
      description: t(($) => $.console.jobs.deleteMessage),
      confirmLabel: t(($) => $.console.jobs.delete),
      destructive: true,
      onConfirm: () => remove.mutate({ path }),
    })
  }

  return (
    <Group gap="xs">
      {allowed.retry && can(StaffPermission.JOBS_RETRY) && (
        <Button variant="default" loading={retry.isPending} onClick={() => retry.mutate({ path })}>
          {t(($) => $.console.jobs.retry)}
        </Button>
      )}
      {allowed.cancel && can(StaffPermission.JOBS_CANCEL) && (
        <Button variant="default" loading={cancel.isPending} onClick={cancelJob}>
          {t(($) => $.console.jobs.cancel)}
        </Button>
      )}
      {allowed.delete && can(StaffPermission.JOBS_DELETE) && (
        <Button color="red" variant="subtle" loading={remove.isPending} onClick={removeJob}>
          {t(($) => $.console.jobs.delete)}
        </Button>
      )}
    </Group>
  )
}

function JobList() {
  const { t } = useTranslation()
  const router = useRouter()
  const navigate = Route.useNavigate()
  const search = Route.useSearch()
  const previousPage = useLocation({ select: (location) => location.state.staffJobsPreviousPage })
  const [selected, setSelected] = useState<string | null>(null)
  const query = staffJobsListQuery(search)
  const { data, isFetching } = useSuspenseQuery(query)
  const { nextCursor } = data
  const close = () => setSelected(null)

  return (
    <Stack>
      <DataTable
        data={data.items}
        getRowId={(job) => job.id}
        loading={isFetching}
        loadingVariant="bar"
        refreshQueryKey={query.queryKey}
        rowClick="none"
        columns={[
          {
            id: 'id',
            header: t(($) => $.console.jobs.id),
            cell: ({ row }) => (
              <Button
                variant="subtle"
                size="compact-sm"
                onClick={() => setSelected(row.original.id)}
              >
                {row.original.id}
              </Button>
            ),
          },
          { id: 'kind', accessorKey: 'kind', header: t(($) => $.console.jobs.kind) },
          { id: 'queue', accessorKey: 'queue', header: t(($) => $.console.jobs.queue) },
          { id: 'state', accessorKey: 'state', header: t(($) => $.console.jobs.state) },
        ]}
      />
      <Group justify="flex-end">
        <Button
          variant="default"
          disabled={!search.cursor}
          onClick={() => {
            if (previousPage) {
              router.history.back()
            } else {
              void navigate({ search: {} })
            }
          }}
        >
          {previousPage ? t(($) => $.console.jobs.previous) : t(($) => $.console.jobs.firstPage)}
        </Button>
        <Button
          variant="default"
          disabled={!nextCursor}
          onClick={() => {
            if (nextCursor) {
              void navigate({
                search: { cursor: nextCursor },
                state: { staffJobsPreviousPage: true },
              })
            }
          }}
        >
          {t(($) => $.console.jobs.next)}
        </Button>
      </Group>
      <Modal
        opened={selected !== null}
        onClose={close}
        title={t(($) => $.console.jobs.detail, { id: selected ?? '' })}
      >
        {selected && (
          <QueryBoundary
            fallback={<BlockSkeleton />}
            errorTitle={t(($) => $.console.jobs.loadError)}
          >
            <JobDetails id={selected} onClose={close} />
          </QueryBoundary>
        )}
      </Modal>
    </Stack>
  )
}

function QueueAction({ queue }: { queue: StaffJobQueue }) {
  const { t } = useTranslation()
  const errorTitle = t(($) => $.console.jobs.changeError)
  const pause = useResourceMutation({ mutation: staffJobsPauseQueueMutation(), errorTitle })
  const resume = useResourceMutation({ mutation: staffJobsResumeQueueMutation(), errorTitle })
  const action = queue.pausedAt ? resume : pause
  return (
    <Button
      variant="default"
      loading={action.isPending}
      onClick={() => action.mutate({ path: { name: queue.name } })}
    >
      {queue.pausedAt ? t(($) => $.console.jobs.resume) : t(($) => $.console.jobs.pause)}
    </Button>
  )
}

function QueueList() {
  const { t } = useTranslation()
  const can = useStaffAccess()
  const query = staffJobsListQueuesOptions()
  const { data, isFetching } = useSuspenseQuery(query)

  return (
    <DataTable
      data={data.items}
      getRowId={(queue) => queue.name}
      loading={isFetching}
      loadingVariant="bar"
      refreshQueryKey={query.queryKey}
      rowClick="none"
      columns={[
        { id: 'name', accessorKey: 'name', header: t(($) => $.console.jobs.queue) },
        {
          id: 'status',
          header: t(($) => $.console.jobs.state),
          cell: ({ row }) =>
            row.original.pausedAt
              ? t(($) => $.console.jobs.paused)
              : t(($) => $.console.jobs.active),
        },
        ...(can(StaffPermission.QUEUES_WRITE)
          ? [
              {
                id: 'actions',
                header: t(($) => $.console.jobs.actions),
                cell: ({ row }: { row: { original: StaffJobQueue } }) => (
                  <QueueAction queue={row.original} />
                ),
              },
            ]
          : []),
      ]}
    />
  )
}

export function ConsoleJobsPage() {
  const { t } = useTranslation()
  const can = useStaffAccess()
  if (!can(StaffPermission.JOBS_READ)) {
    return null
  }

  return (
    <Stack>
      <PageHeader title={t(($) => $.console.nav.jobs)} />
      <Tabs defaultValue="jobs" keepMounted={false}>
        <Tabs.List>
          <Tabs.Tab value="jobs">{t(($) => $.console.jobs.jobs)}</Tabs.Tab>
          <Tabs.Tab value="queues">{t(($) => $.console.jobs.queues)}</Tabs.Tab>
        </Tabs.List>
        <Tabs.Panel value="jobs" pt="md">
          <QueryBoundary
            fallback={<BlockSkeleton />}
            errorTitle={t(($) => $.console.jobs.loadError)}
          >
            <JobList />
          </QueryBoundary>
        </Tabs.Panel>
        <Tabs.Panel value="queues" pt="md">
          <QueryBoundary
            fallback={<BlockSkeleton />}
            errorTitle={t(($) => $.console.jobs.loadError)}
          >
            <QueueList />
          </QueryBoundary>
        </Tabs.Panel>
      </Tabs>
    </Stack>
  )
}
