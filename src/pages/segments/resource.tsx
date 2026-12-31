import { Button, Group, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQuery } from '@tanstack/react-query'
import { linkOptions, Navigate, useNavigate } from '@tanstack/react-router'
import type { NavigateOptions } from '@tanstack/react-router'
import { isEqual } from 'es-toolkit'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { ViewLink } from '../../components/ResourceLinks.tsx'
import { AnchorLink, ButtonLink } from '../../components/RouterLink.tsx'
import { PageSkeleton } from '../../components/Skeletons.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import type { SiteSegmentResource } from '../../generated/site-orval/models.ts'
import {
  getSiteSegmentsGetSuspenseQueryOptions,
  useSiteSegmentsCreate,
  useSiteSegmentsUpdate,
} from '../../generated/site-orval/site-segments/site-segments.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { useStillHere } from '../../hooks/useStillHere.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { Route as segmentsDuplicateRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/duplicate.tsx'
import { Route as segmentsEditRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/edit.tsx'
import { Route as segmentsDetailRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/index.tsx'
import { Route as segmentsRoute } from '../../routes/workspaces/$workspaceId/segments/index.tsx'
import { SegmentFields } from './SegmentFields.tsx'
import { blankSegment, segmentSchema } from './segmentSchema.ts'
import type { SegmentValues } from './segmentSchema.ts'
import { SegmentSaveNotice } from './SegmentUses.tsx'

export function SegmentCreatePage() {
  const { workspaceId } = workspaceRoute.useParams()
  return (
    <SegmentCreateForm
      initial={blankSegment}
      cancel={linkOptions({ to: segmentsRoute.to, params: { workspaceId } })}
    />
  )
}

// A new Segment that starts from another one's Condition, under a name that says so. Nothing is
// made until it is saved.
export function SegmentDuplicatePage() {
  const { t } = useTranslation()
  const { segmentId } = segmentsDuplicateRoute.useParams()
  return (
    <QueryBoundary
      fallback={<PageSkeleton />}
      errorTitle={t(($) => $.alerts.segmentLoadErrorTitle)}
    >
      <SegmentDuplicate key={segmentId} />
    </QueryBoundary>
  )
}

function SegmentDuplicate() {
  const { t } = useTranslation()
  const { workspaceId, segmentId } = segmentsDuplicateRoute.useParams()
  const { data } = useSuspenseQuery(getSiteSegmentsGetSuspenseQueryOptions(workspaceId, segmentId))
  return (
    <SegmentCreateForm
      initial={{
        name: t(($) => $.segments.copyName, { name: data.name }),
        condition: data.condition,
      }}
      cancel={linkOptions({ to: segmentsDetailRoute.to, params: { workspaceId, segmentId } })}
    />
  )
}

// The form of a new Segment: a success opens the Segment's page, which shows whom it matches.
function SegmentCreateForm({
  initial,
  cancel,
}: {
  initial: SegmentValues
  cancel: NavigateOptions
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const navigate = useNavigate()
  const stillHere = useStillHere()
  const { workspaceId } = workspaceRoute.useParams()
  const form = useAppForm({
    defaultValues: initial,
    validators: {
      onDynamic: segmentSchema,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useSiteSegmentsCreate({
    mutation: {
      onSuccess: async (created) => {
        actionFeedback.success(t(($) => $.notifications.segmentCreated))
        if (stillHere()) {
          await navigate({
            to: segmentsDetailRoute.to,
            params: { workspaceId, segmentId: created.id },
          })
        }
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.segmentSaveErrorTitle),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(value: SegmentValues) {
    await mutation.mutateAsync({ workspaceId, data: segmentSchema.parse(value) })
  }

  return (
    <Stack>
      <PageHeader
        description="segments"
        trail={
          <AnchorLink to={segmentsRoute.to} params={{ workspaceId }}>
            {t(($) => $.nav.segments)}
          </AnchorLink>
        }
        title={t(($) => $.segments.createTitle)}
      />
      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          <SegmentFields form={form} saved={undefined} />
          <SegmentButtons cancel={cancel} pending={mutation.isPending} />
        </Stack>
      </SaveForm>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={mutation.isPending} />
      </form.AppForm>
    </Stack>
  )
}

export function SegmentEditPage() {
  const { t } = useTranslation()
  const { segmentId } = segmentsEditRoute.useParams()
  return (
    <QueryBoundary
      fallback={<PageSkeleton />}
      errorTitle={t(($) => $.alerts.segmentLoadErrorTitle)}
    >
      {/* Another Segment's edit is a form of its own, not this one with other values. */}
      <SegmentEdit key={segmentId} />
    </QueryBoundary>
  )
}

// An archived Segment is read-only until it is unarchived (ADR 0100): its edit URL opens its page,
// which has no Edit, instead of a form whose Save would answer 409.
function SegmentEdit() {
  const { workspaceId, segmentId } = segmentsEditRoute.useParams()
  const { data } = useSuspenseQuery(getSiteSegmentsGetSuspenseQueryOptions(workspaceId, segmentId))
  if (data.archivedAt) {
    return <Navigate to={segmentsDetailRoute.to} params={{ workspaceId, segmentId }} replace />
  }
  return <SegmentEditForm segment={data} />
}

// The edit of a read Segment (ADR 0205): its Save blocks the form and sends the form's values, and
// the Segment the server answered is the form's new start, so the form is clean once it is saved.
function SegmentEditForm({ segment }: { segment: SiteSegmentResource }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { workspaceId, segmentId } = segmentsEditRoute.useParams()

  // The read Segment is the form's values as it is; it is typed as the values its fields edit.
  const values: SegmentValues = segment
  const form = useAppForm({
    defaultValues: values,
    validators: {
      onDynamic: segmentSchema,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useSiteSegmentsUpdate({
    mutation: {
      onSuccess: (updated) => {
        actionFeedback.success(t(($) => $.notifications.segmentUpdated))
        return form.reset(updated)
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.segmentSaveErrorTitle),
          form,
        ),
    },
  })
  async function save(value: SegmentValues) {
    await mutation.mutateAsync({ workspaceId, segmentId, data: segmentSchema.parse(value) })
  }
  // The Condition itself, not whether the form changed: a rename makes no version (ADR 0316).
  const conditionChanged = useSelector(
    form.store,
    (state) => !isEqual(state.values.condition, segment.condition),
  )

  return (
    <Stack>
      {/* The header names the Segment, under the trail to its list (docs/standards/ui.md, "Page
          header"). */}
      <PageHeader
        title={t(($) => $.actions.editNamed, { name: segment.name })}
        description="segments"
        trail={
          <AnchorLink to={segmentsRoute.to} params={{ workspaceId }}>
            {t(($) => $.nav.segments)}
          </AnchorLink>
        }
      >
        <ViewLink target={{ to: segmentsDetailRoute.to, params: { workspaceId, segmentId } }} />
      </PageHeader>
      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          <SegmentFields form={form} saved={segment.condition} />
          {conditionChanged && (
            <SegmentSaveNotice
              workspaceId={workspaceId}
              segmentId={segmentId}
              version={segment.version}
            />
          )}
          <SegmentButtons
            cancel={linkOptions({ to: segmentsDetailRoute.to, params: { workspaceId, segmentId } })}
            pending={mutation.isPending}
          />
        </Stack>
      </SaveForm>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={mutation.isPending} />
      </form.AppForm>
    </Stack>
  )
}

// Cancel goes back to where the form was opened from: the list, or the Segment's page.
function SegmentButtons({ cancel, pending }: { cancel: NavigateOptions; pending: boolean }) {
  const { t } = useTranslation()
  return (
    <Group justify="flex-end">
      <ButtonLink variant="default" {...cancel}>
        {t(($) => $.actions.cancel)}
      </ButtonLink>
      <Button type="submit" loading={pending}>
        {t(($) => $.actions.save)}
      </Button>
    </Group>
  )
}
