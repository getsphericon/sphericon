import { Button, EmptyState, Group, Modal, Stack, Tabs, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { CursorTable } from '../components/CursorTable.tsx'
import { DataTable } from '../components/DataTable.tsx'
import { PageHeader } from '../components/PageHeader.tsx'
import { QueryBoundary } from '../components/QueryBoundary.tsx'
import { RowButton } from '../components/RowLink.tsx'
import { BlockSkeleton } from '../components/Skeletons.tsx'
import { StaffJobState, StaffPermission } from '../generated/staff-orval/models.ts'
import type { StaffJob, StaffJobQueue } from '../generated/staff-orval/models.ts'
import {
  getStaffJobsGetSuspenseQueryOptions,
  getStaffJobsListSuspenseInfiniteQueryOptions,
  getStaffJobsListQueuesSuspenseQueryOptions,
  useStaffJobsRetry,
  useStaffJobsCancel,
  useStaffJobsDelete,
  useStaffJobsPauseQueue,
  useStaffJobsResumeQueue,
} from '../generated/staff-orval/staffmember-jobs/staffmember-jobs.ts'
import { useConfirmation } from '../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../hooks/useMutationFeedback.ts'
import { useStaffAccess } from './useStaffAccess.ts'

// The words of every job state, typed against the contract so that a new state must be named.
function useJobStateNames(): Record<StaffJobState, string> {
  const { t } = useTranslation()
  return {
    [StaffJobState.available]: t(($) => $.console.jobs.states.available),
    [StaffJobState.cancelled]: t(($) => $.console.jobs.states.cancelled),
    [StaffJobState.completed]: t(($) => $.console.jobs.states.completed),
    [StaffJobState.discarded]: t(($) => $.console.jobs.states.discarded),
    [StaffJobState.pending]: t(($) => $.console.jobs.states.pending),
    [StaffJobState.retryable]: t(($) => $.console.jobs.states.retryable),
    [StaffJobState.running]: t(($) => $.console.jobs.states.running),
    [StaffJobState.scheduled]: t(($) => $.console.jobs.states.scheduled),
  }
}

function JobDetails({ id, onClose }: { id: string; onClose: () => void }) {
  const { t } = useTranslation()
  const job = useSuspenseQuery(getStaffJobsGetSuspenseQueryOptions(id)).data
  const stateNames = useJobStateNames()

  return (
    <Stack>
      <Text>{job.kind}</Text>
      <Text size="sm" c="dimmed">
        {stateNames[job.state]}
      </Text>
      <Text size="sm">
        {t(($) => $.console.jobs.attempt, { attempt: job.attempt, max: job.maxAttempts })}
      </Text>
      <JobActions job={job} onClose={onClose} />
    </Stack>
  )
}

const jobActions = {
  [StaffJobState.available]: { retry: true, cancel: true, delete: true },
  [StaffJobState.cancelled]: { retry: true, cancel: false, delete: true },
  [StaffJobState.completed]: { retry: true, cancel: false, delete: true },
  [StaffJobState.discarded]: { retry: true, cancel: false, delete: true },
  [StaffJobState.pending]: { retry: true, cancel: true, delete: true },
  [StaffJobState.retryable]: { retry: true, cancel: true, delete: true },
  [StaffJobState.running]: { retry: false, cancel: true, delete: false },
  [StaffJobState.scheduled]: { retry: true, cancel: true, delete: true },
} satisfies Record<StaffJobState, { retry: boolean; cancel: boolean; delete: boolean }>

function JobActions({ job, onClose }: { job: StaffJob; onClose: () => void }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const can = useStaffAccess()
  const confirm = useConfirmation()
  const errorTitle = t(($) => $.console.jobs.changeError)
  const mutation = { onError: (error: unknown) => actionFeedback.error(error, errorTitle) }
  const retry = useStaffJobsRetry({ mutation })
  const cancel = useStaffJobsCancel({ mutation })
  const remove = useStaffJobsDelete({ mutation: { ...mutation, onSuccess: onClose } })
  const variables = { jobId: job.id }
  const name = `${job.kind} · ${job.id}`
  const allowed = jobActions[job.state]

  function cancelJob() {
    confirm({
      title: t(($) => $.console.jobs.cancelTitle),
      name,
      description: t(($) => $.console.jobs.cancelMessage),
      confirmLabel: t(($) => $.console.jobs.cancel),
      onConfirm: () => cancel.mutate(variables),
    })
  }

  function removeJob() {
    confirm({
      title: t(($) => $.console.jobs.deleteTitle),
      name,
      description: t(($) => $.console.jobs.deleteMessage),
      confirmLabel: t(($) => $.console.jobs.delete),
      onConfirm: () => remove.mutate(variables),
    })
  }

  return (
    <Group gap="xs">
      {allowed.retry && can(StaffPermission.jobsretry) && (
        <Button variant="default" loading={retry.isPending} onClick={() => retry.mutate(variables)}>
          {t(($) => $.console.jobs.retry)}
        </Button>
      )}
      {allowed.cancel && can(StaffPermission.jobscancel) && (
        <Button variant="default" loading={cancel.isPending} onClick={cancelJob}>
          {t(($) => $.console.jobs.cancel)}
        </Button>
      )}
      {allowed.delete && can(StaffPermission.jobsdelete) && (
        <Button variant="default" loading={remove.isPending} onClick={removeJob}>
          {t(($) => $.console.jobs.delete)}
        </Button>
      )}
    </Group>
  )
}

function JobList() {
  const { t } = useTranslation()
  const [selected, setSelected] = useState<string | null>(null)
  const stateNames = useJobStateNames()
  const close = () => setSelected(null)

  return (
    <Stack>
      <CursorTable
        options={getStaffJobsListSuspenseInfiniteQueryOptions()}
        loadMoreLabel={t(($) => $.console.jobs.loadMore)}
        loadErrorTitle={t(($) => $.console.jobs.loadError)}
        getRowId={(job) => job.id}
        rowClick={{ open: (job) => setSelected(job.id) }}
        emptyState={<EmptyState title={t(($) => $.console.jobs.empty)} />}
        columns={[
          {
            id: 'id',
            header: t(($) => $.console.jobs.id),
            cell: ({ row }) => (
              <RowButton onClick={() => setSelected(row.original.id)}>{row.original.id}</RowButton>
            ),
          },
          { id: 'kind', accessorKey: 'kind', header: t(($) => $.console.jobs.kind) },
          { id: 'queue', accessorKey: 'queue', header: t(($) => $.console.jobs.queue) },
          {
            id: 'state',
            header: t(($) => $.console.jobs.state),
            cell: ({ row }) => stateNames[row.original.state],
          },
        ]}
      />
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
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const errorTitle = t(($) => $.console.jobs.changeError)
  const mutation = { onError: (error: unknown) => actionFeedback.error(error, errorTitle) }
  const pause = useStaffJobsPauseQueue({ mutation })
  const resume = useStaffJobsResumeQueue({ mutation })
  const action = queue.pausedAt ? resume : pause
  return (
    <Button
      variant="default"
      loading={action.isPending}
      onClick={() => action.mutate({ queueName: queue.name })}
    >
      {queue.pausedAt ? t(($) => $.console.jobs.resume) : t(($) => $.console.jobs.pause)}
    </Button>
  )
}

function QueueList() {
  const { t } = useTranslation()
  const can = useStaffAccess()
  const query = getStaffJobsListQueuesSuspenseQueryOptions()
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
        ...(can(StaffPermission.queueswrite)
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
  if (!can(StaffPermission.jobsread)) {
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
