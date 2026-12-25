import { Modal } from '@mantine/core'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { ContactErasureConfirmation } from '../../components/ContactErasureConfirmation.tsx'
import { ContactErasureProgress } from '../../components/ContactErasureProgress.tsx'
import type { SiteContactErasuresCreateParams } from '../../generated/site-orval/models.ts'
import {
  getSiteContactErasuresListQueryOptions,
  getSiteContactsListQueryKey,
  useSiteContactErasuresCreate,
} from '../../generated/site-orval/site-contacts/site-contacts.ts'
import { erasureActive } from '../../utils/contactErasure.ts'

// ContactErasures shows the erasure of many Contacts that runs in the Workspace, a Segment's too, over
// the list it empties. The one the page watches (`watchedId`: started here, or seen running) keeps its
// outcome in view once it ends, however soon; one that had ended before is not news.
export function ContactErasures({
  workspaceId,
  watchedId,
  onWatch,
}: {
  workspaceId: string
  watchedId: string | undefined
  onWatch: (erasureId: string) => void
}) {
  const { t } = useTranslation()
  const client = useQueryClient()
  const { data } = useQuery({
    ...getSiteContactErasuresListQueryOptions(workspaceId, { pageSize: 1 }),
    refetchInterval: ({ state }) => (erasureActive(state.data?.items[0]) ? 2_000 : false),
  })
  const latest = data?.items[0]
  const runningId = erasureActive(latest) ? latest?.id : undefined
  useEffect(() => {
    if (runningId) {
      onWatch(runningId)
    }
  }, [runningId, onWatch])
  const watched = latest?.id === (runningId ?? watchedId) ? latest : undefined
  const erased = watched?.erased ?? 0
  useEffect(() => {
    if (erased > 0) {
      void client.invalidateQueries({ queryKey: getSiteContactsListQueryKey(workspaceId) })
    }
  }, [client, erased, workspaceId])

  return watched ? (
    <ContactErasureProgress
      workspaceId={workspaceId}
      name={t(($) => $.nav.contacts)}
      erasure={watched}
    />
  ) : null
}

// What an erasure is of: the chosen Contacts, or all the list's filter matches, and how many the
// person was shown.
export interface ErasureOf {
  contactIds?: string[]
  filter?: SiteContactErasuresCreateParams
  count: number
}

// EraseContactsModal confirms the erasure of the selected Contacts by their number. It erases what it
// was opened for (`of`), whatever the list shows meanwhile.
export function EraseContactsModal({
  workspaceId,
  of,
  opened,
  onClose,
  onStarted,
}: {
  workspaceId: string
  of: ErasureOf
  opened: boolean
  onClose: () => void
  onStarted: (erasureId: string) => void
}) {
  const { t } = useTranslation()
  return (
    <Modal opened={opened} onClose={onClose} title={t(($) => $.contacts.selection.erase)}>
      <EraseContacts workspaceId={workspaceId} of={of} onClose={onClose} onStarted={onStarted} />
    </Modal>
  )
}

function EraseContacts({
  workspaceId,
  of: { contactIds, filter, count: shown },
  onClose,
  onStarted,
}: {
  workspaceId: string
  of: ErasureOf
  onClose: () => void
  onStarted: (erasureId: string) => void
}) {
  const { t } = useTranslation()
  const [count, setCount] = useState(shown)
  const start = useSiteContactErasuresCreate({
    mutation: {
      onSuccess: (result) => {
        if (result.erasure) {
          onStarted(result.erasure.id)
          onClose()
        } else {
          setCount(result.count)
        }
      },
    },
  })
  return (
    <ContactErasureConfirmation
      count={count}
      warning={t(($) => $.contacts.selection.eraseWarning, { count })}
      nothing={t(($) => $.contacts.selection.eraseNothing)}
      error={start.error}
      loading={start.isPending}
      onCancel={onClose}
      onConfirm={(confirmedCount) =>
        start.mutate({
          workspaceId,
          ...(filter && { params: filter }),
          data: { confirmedCount, ...(contactIds && { contactIds }) },
        })
      }
    />
  )
}
