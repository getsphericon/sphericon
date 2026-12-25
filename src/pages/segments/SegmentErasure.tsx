import { Alert, Button, Group, Menu, Modal, Stack, Text } from '@mantine/core'
import { IconTrash } from '@tabler/icons-react'
import { useQuery, useQueryClient, useSuspenseQuery } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { ApiErrorAlert } from '../../components/ApiErrorAlert.tsx'
import { Icon } from '../../components/Icon.tsx'
import { TypedConfirmation } from '../../components/TypedConfirmation.tsx'
import type { SiteSegmentErasureJob } from '../../generated/site-orval/models.ts'
import {
  getSiteSegmentErasurePreviewsGetSuspenseQueryOptions,
  getSiteSegmentErasurePreviewsGetQueryOptions,
  getSiteSegmentContactsListQueryKey,
  useSiteSegmentErasureJobsStop,
  useSiteSegmentErasuresCreate,
} from '../../generated/site-orval/site-segments/site-segments.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'

function ErasureProgress({ job }: { job: SiteSegmentErasureJob }) {
  const { t } = useTranslation()
  return {
    running: t(($) => $.segments.erasureRunning, { ...job }),
    stopping: t(($) => $.segments.erasureStopping, { ...job }),
    stopped: t(($) => $.segments.erasureStopped, { ...job }),
    completed: t(($) => $.segments.erasureCompleted, { ...job }),
  }[job.progressState]
}

interface SegmentPath {
  workspaceId: string
  segmentId: string
}

export function SegmentErasureMenuItem({
  path,
  onClick,
}: {
  path: SegmentPath
  onClick: () => void
}) {
  const { t } = useTranslation()
  const { data } = useQuery({
    ...getSiteSegmentErasurePreviewsGetQueryOptions(path.workspaceId, path.segmentId),
    enabled: false,
  })
  return (
    <>
      <Menu.Divider />
      <Menu.Item
        leftSection={<Icon icon={IconTrash} />}
        disabled={!data?.count || data.active}
        onClick={onClick}
      >
        {t(($) => $.segments.eraseContacts)}
      </Menu.Item>
    </>
  )
}

export function SegmentErasure({
  path,
  name,
  opened,
  onClose,
}: {
  path: SegmentPath
  name: string
  opened: boolean
  onClose: () => void
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const client = useQueryClient()
  const confirm = useConfirmation()
  const {
    data: { active, count, job },
  } = useSuspenseQuery({
    ...getSiteSegmentErasurePreviewsGetSuspenseQueryOptions(path.workspaceId, path.segmentId),
    refetchInterval: ({ state: { data } }) => (data?.active ? 2_000 : false),
  })
  const stop = useSiteSegmentErasureJobsStop({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.segments.erasureStopError),
        ),
    },
  })
  const ownJobActive = job?.progressState === 'running' || job?.progressState === 'stopping'
  const erased = job?.erased ?? 0
  const { workspaceId, segmentId } = path
  useEffect(() => {
    if (erased > 0) {
      void client.invalidateQueries({
        queryKey: getSiteSegmentContactsListQueryKey(workspaceId, segmentId),
      })
    }
  }, [client, erased, workspaceId, segmentId])

  return (
    <>
      {job && (
        <Group justify="space-between">
          <Text component="output" size="sm">
            <ErasureProgress job={job} />
          </Text>
          {job.progressState === 'running' && (
            <Button
              variant="default"
              loading={stop.isPending}
              onClick={() =>
                confirm({
                  title: t(($) => $.segments.erasureStop),
                  name,
                  description: t(($) => $.segments.erasureStopDescription),
                  confirmLabel: t(($) => $.segments.erasureStop),
                  onConfirm: () =>
                    stop.mutate({ workspaceId: path.workspaceId, erasureId: job.id }),
                })
              }
            >
              {t(($) => $.segments.erasureStop)}
            </Button>
          )}
        </Group>
      )}
      {active && !ownJobActive && <Text size="sm">{t(($) => $.segments.erasureOtherActive)}</Text>}
      <Modal opened={opened} onClose={onClose} title={t(($) => $.segments.eraseMatchingContacts)}>
        {opened && count !== undefined && (
          <ErasureConfirmation path={path} count={count} onClose={onClose} />
        )}
      </Modal>
    </>
  )
}

function ErasureConfirmation({
  path,
  count,
  onClose,
}: {
  path: SegmentPath
  count: number
  onClose: () => void
}) {
  const { t } = useTranslation()
  const [confirmation, setConfirmation] = useState(count)
  const start = useSiteSegmentErasuresCreate({
    mutation: {
      onSuccess: (result) => {
        if (result.job) {
          onClose()
        } else if (result.count !== undefined) {
          setConfirmation(result.count)
        }
      },
    },
  })
  return (
    <Stack>
      {start.error && (
        <ApiErrorAlert error={start.error} title={t(($) => $.segments.erasureStartError)} />
      )}
      {confirmation === 0 ? (
        <Alert>{t(($) => $.segments.noMatchingContacts)}</Alert>
      ) : (
        <TypedConfirmation
          key={confirmation}
          warning={t(($) => $.segments.erasureWarning, { count: confirmation })}
          inputLabel={t(($) => $.segments.erasureInput)}
          name={String(confirmation)}
          confirmLabel={t(($) => $.segments.erasureStart)}
          loading={start.isPending}
          onCancel={onClose}
          onConfirm={(typed) =>
            start.mutate({
              workspaceId: path.workspaceId,
              segmentId: path.segmentId,
              data: { confirmedCount: Number(typed) },
            })
          }
        />
      )}
    </Stack>
  )
}
