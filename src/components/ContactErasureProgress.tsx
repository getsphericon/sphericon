import { Button, Group, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { SiteContactErasure } from '../generated/site-orval/models.ts'
import { useSiteContactErasuresStop } from '../generated/site-orval/site-contacts/site-contacts.ts'
import { useConfirmation } from '../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../hooks/useMutationFeedback.ts'

function ErasureProgress({ erasure }: { erasure: SiteContactErasure }) {
  const { t } = useTranslation()
  return {
    running: t(($) => $.contactErasure.running, { ...erasure }),
    stopping: t(($) => $.contactErasure.stopping, { ...erasure }),
    stopped: t(($) => $.contactErasure.stopped, { ...erasure }),
    completed: t(($) => $.contactErasure.completed, { ...erasure }),
  }[erasure.progressState]
}

// ContactErasureProgress is how far an erasure of many Contacts is (ADR 0283), and its stop while it
// runs. `name` is what it erases the Contacts of, as the confirmation of the stop shows it.
export function ContactErasureProgress({
  workspaceId,
  name,
  erasure,
}: {
  workspaceId: string
  name: string
  erasure: SiteContactErasure
}) {
  const { t } = useTranslation()
  const confirm = useConfirmation()
  const actionFeedback = useMutationFeedback()
  const stop = useSiteContactErasuresStop({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.contactErasure.stopError),
        ),
    },
  })
  return (
    <Group justify="space-between">
      <Text component="output" size="sm">
        <ErasureProgress erasure={erasure} />
      </Text>
      {erasure.progressState === 'running' && (
        <Button
          variant="default"
          loading={stop.isPending}
          onClick={() =>
            confirm({
              title: t(($) => $.contactErasure.stop),
              name,
              description: t(($) => $.contactErasure.stopDescription),
              confirmLabel: t(($) => $.contactErasure.stop),
              onConfirm: () => stop.mutate({ workspaceId, erasureId: erasure.id }),
            })
          }
        >
          {t(($) => $.contactErasure.stop)}
        </Button>
      )}
    </Group>
  )
}
