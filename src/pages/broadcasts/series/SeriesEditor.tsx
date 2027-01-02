import { Button, Divider, Group, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import type { AnyFormApi } from '@tanstack/react-form'
import { Fragment, useState } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { DraftActions } from '../../../components/DraftControls.tsx'
import { LeaveDialog } from '../../../components/LeaveDialog.tsx'
import { PageHeader } from '../../../components/PageHeader.tsx'
import { ViewLink } from '../../../components/ResourceLinks.tsx'
import { AnchorLink, ButtonLink } from '../../../components/RouterLink.tsx'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import type { useSubmitActions } from '../../../forms/useSubmitActions.ts'
import type { SiteBroadcastSeriesState } from '../../../generated/site-orval/models.ts'
import {
  useSiteBroadcastSeriesPublish,
  useSiteBroadcastSeriesRevert,
} from '../../../generated/site-orval/site-broadcast-series/site-broadcast-series.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { useUploadRunning } from '../../../hooks/useUploadRunning.ts'
import { Route as seriesListRoute } from '../../../routes/workspaces/$workspaceId/broadcast-series.tsx'
import { Route as seriesRoute } from '../../../routes/workspaces/$workspaceId/broadcast-series_/$broadcastSeriesId/index.tsx'
import { Route as workspaceRoute } from '../../../routes/workspaces/$workspaceId/route.tsx'
import type { ChecklistProps } from '../BroadcastForm.tsx'
import type { ChecklistRowId } from '../checklistRows.ts'
import { SeriesNotices } from './SeriesNotices.tsx'
import { SeriesStatus } from './SeriesStatus.tsx'
import { usePublishSeriesReview } from './usePublishSeriesReview.tsx'

// The submits of a series' form besides its Save: the review of its Publish, then the Publish once
// the review is confirmed, on the revision it was read on.
export type SeriesAction = { action: 'review' } | { action: 'publish'; revision: number }

// The edit page of a read series, whatever its Channel (ADR 0065, ADR 0210). The Channel's page owns
// its form, whose Save writes the draft, and hands it here with whether the Save is pending and how
// the form starts again from what is stored (`reload`, after a Revert dropped the draft). Publish and
// Revert act on the stored draft, so they wait while the form holds changes or a write is pending.
// Publish asks first, with the review of the draft (ADR 0132), and a draft the server would not
// publish is refused at the field it names.
export function SeriesEditor({
  series,
  form,
  submits,
  saving,
  reload,
  children,
}: {
  series: SiteBroadcastSeriesState
  form: AnyFormApi
  submits: ReturnType<typeof useSubmitActions<SeriesAction>>
  saving: boolean
  reload: () => Promise<void>
  children: (checklist: ChecklistProps) => ReactNode
}) {
  const { t } = useTranslation()
  const feedback = useMutationFeedback()
  const { workspaceId } = workspaceRoute.useParams()
  const path = { workspaceId, broadcastSeriesId: series.id }
  const [open, setOpen] = useState<ChecklistRowId | null>(null)
  // How many times the draft was reverted. The editors of a message keep their own document, read once
  // as they mount, so each Revert mounts the fields anew: otherwise the next edit would write the
  // dropped draft back.
  const [reverts, setReverts] = useState(0)
  const publish = useSiteBroadcastSeriesPublish({
    mutation: {
      onSuccess: () => feedback.success(t(($) => $.notifications.broadcastSeriesPublished)),
      onError: (error) =>
        feedback.error(
          error,
          t(($) => $.alerts.broadcastSeriesStatusErrorTitle),
          form,
        ),
    },
  })
  const revert = useSiteBroadcastSeriesRevert({
    mutation: {
      onSuccess: async () => {
        feedback.success(t(($) => $.notifications.broadcastSeriesReverted))
        await reload()
        setReverts((count) => count + 1)
      },
      onError: (error) =>
        feedback.error(
          error,
          t(($) => $.alerts.broadcastSeriesStatusErrorTitle),
        ),
    },
  })
  // isDirty stays once a field changed, even when it is typed back; this follows the values.
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)
  const uploading = useUploadRunning()
  const busy = saving || publish.isPending || revert.isPending
  const publishReview = usePublishSeriesReview({
    blocked: changed || busy,
    handleError: (error) => {
      feedback.error(
        error,
        t(($) => $.alerts.broadcastSeriesStatusErrorTitle),
        form,
      )
      return true
    },
  })
  const writing = busy || publishReview.reading
  submits.handle(async (meta) => {
    if (meta.action === 'review') {
      await publishReview.reviewAsync({
        broadcastSeriesId: series.id,
        publish: (revision) => void submits.submit(form, { action: 'publish', revision }),
      })
      return
    }
    await publish.mutateAsync({ ...path, data: { revision: meta.revision } })
  })

  return (
    <Stack>
      {publishReview.modal}
      <PageHeader
        rightSection={<SeriesStatus series={series} />}
        title={t(($) => $.actions.editNamed, { name: series.name })}
        description="broadcastSeries"
        trail={
          <AnchorLink to={seriesListRoute.to} params={{ workspaceId }}>
            {t(($) => $.nav.broadcastSeries)}
          </AnchorLink>
        }
      >
        <DraftActions
          revertTitle={t(($) => $.broadcastSeries.revertTitle)}
          name={series.name}
          pending={series.liveVersion !== null && series.draftVersion !== null}
          decision={series.publicationDecision}
          publishing={publish.isPending || publishReview.reading}
          reverting={revert.isPending}
          disabled={changed || writing}
          onPublish={() => void submits.submit(form, { action: 'review' })}
          onRevert={() => revert.mutate(path)}
        >
          <ViewLink target={{ to: seriesRoute.to, params: path }} />
        </DraftActions>
      </PageHeader>
      <SeriesNotices series={series} />
      <SaveForm form={form} pending={writing}>
        <Stack>
          <Fragment key={reverts}>{children({ open, onOpen: setOpen, sendRow: null })}</Fragment>
          <Divider mt="md" />
          <Group justify="flex-end" gap="xs">
            <ButtonLink variant="default" to={seriesRoute.to} params={path}>
              {t(($) => $.actions.cancel)}
            </ButtonLink>
            <Button type="submit" variant="default" loading={saving} disabled={uploading}>
              {t(($) => $.actions.save)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
      {/* A pending Save carries the changes: leaving then loses nothing. */}
      <LeaveDialog dirty={changed && !saving} message={t(($) => $.leave.message)} />
    </Stack>
  )
}
