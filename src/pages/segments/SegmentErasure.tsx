import { Menu, Modal, Text } from '@mantine/core'
import { IconTrash } from '@tabler/icons-react'
import { useQuery, useQueryClient, useSuspenseQuery } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { ContactErasureConfirmation } from '../../components/ContactErasureConfirmation.tsx'
import { ContactErasureProgress } from '../../components/ContactErasureProgress.tsx'
import { Icon } from '../../components/Icon.tsx'
import {
  getSiteSegmentErasurePreviewsGetSuspenseQueryOptions,
  getSiteSegmentErasurePreviewsGetQueryOptions,
  getSiteSegmentContactsListQueryKey,
  useSiteSegmentErasuresCreate,
} from '../../generated/site-orval/site-segments/site-segments.ts'
import { erasureActive } from '../../utils/contactErasure.ts'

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
  const { t } = useTranslation()
  const client = useQueryClient()
  const {
    data: { active, count, job },
  } = useSuspenseQuery({
    ...getSiteSegmentErasurePreviewsGetSuspenseQueryOptions(path.workspaceId, path.segmentId),
    refetchInterval: ({ state: { data } }) => (data?.active ? 2_000 : false),
  })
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
      {job && <ContactErasureProgress workspaceId={path.workspaceId} name={name} erasure={job} />}
      {active && !erasureActive(job) && (
        <Text size="sm">{t(($) => $.segments.erasureOtherActive)}</Text>
      )}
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
    <ContactErasureConfirmation
      count={confirmation}
      warning={t(($) => $.segments.erasureWarning, { count: confirmation })}
      nothing={t(($) => $.segments.noMatchingContacts)}
      error={start.error}
      loading={start.isPending}
      onCancel={onClose}
      onConfirm={(confirmedCount) =>
        start.mutate({
          workspaceId: path.workspaceId,
          segmentId: path.segmentId,
          data: { confirmedCount },
        })
      }
    />
  )
}
