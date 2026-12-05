import { Button, Group, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQuery } from '@tanstack/react-query'
import { Navigate, useNavigate } from '@tanstack/react-router'
import { useReducer } from 'react'
import { useTranslation } from 'react-i18next'

import { LeaveDialog } from '../../components/LeaveDialog.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { ViewLink } from '../../components/ResourceLinks.tsx'
import { ButtonLink } from '../../components/RouterLink.tsx'
import { PageSkeleton } from '../../components/Skeletons.tsx'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { showFieldErrors } from '../../forms/showFieldErrors.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteSegmentsCreateMutation,
  siteSegmentsGetOptions,
  siteSegmentsUpdateMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteSegmentResource } from '../../generated/site/types.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { Route as segmentsEditRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/edit.tsx'
import { Route as segmentsDetailRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/index.tsx'
import { Route as segmentsRoute } from '../../routes/workspaces/$workspaceId/segments/index.tsx'
import { SegmentFields } from './SegmentFields.tsx'
import { blankSegment, segmentSchema } from './segmentSchema.ts'
import type { SegmentValues } from './segmentSchema.ts'

// A new Segment: a success opens its edit page, where the list reads it again (src/queryClient.ts).
export function SegmentCreatePage() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const { workspaceId } = workspaceRoute.useParams()
  const form = useAppForm({
    defaultValues: blankSegment,
    validators: { onChange: segmentSchema },
    onSubmit: ({ value }) => save(value),
  })
  const mutation = useResourceMutation({
    mutation: siteSegmentsCreateMutation(),
    successMessage: t(($) => $.notifications.segmentCreated),
    errorTitle: t(($) => $.alerts.segmentSaveErrorTitle),
    form: { showFieldErrors: (error) => showFieldErrors(form, error) },
    // The write stays pending until the edit page opens, so leaving for it asks nothing.
    onDone: async (created) =>
      navigate({ to: segmentsEditRoute.to, params: { workspaceId, segmentId: created.id } }),
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  function save(value: SegmentValues) {
    mutation.mutate({ path: { workspaceId }, body: value })
  }
  // isDirty stays once a field changed, even when it is typed back; this follows the values.
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)

  return (
    <Stack>
      <PageHeader title={t(($) => $.segments.createTitle)} />
      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          <SegmentFields form={form} loads={0} />
          <SegmentButtons pending={mutation.isPending} />
        </Stack>
      </SaveForm>
      {/* A pending Save carries the changes: leaving then loses nothing. */}
      <LeaveDialog dirty={changed && !mutation.isPending} message={t(($) => $.leave.message)} />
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
  const { data } = useSuspenseQuery(
    siteSegmentsGetOptions({ path: { workspaceId, id: segmentId } }),
  )
  if (data.archivedAt) {
    return <Navigate to={segmentsDetailRoute.to} params={{ workspaceId, segmentId }} replace />
  }
  return <SegmentEditForm segment={data} />
}

// The edit of a read Segment (ADR 0205): its Save blocks the form and sends the form's values, and
// the Segment the server answered is the form's new start, so the form is clean once it is saved.
function SegmentEditForm({ segment }: { segment: SiteSegmentResource }) {
  const { t } = useTranslation()
  const { workspaceId, segmentId } = segmentsEditRoute.useParams()
  const path = { workspaceId, id: segmentId }
  // The read Segment is the form's values as it is; it is typed as the values its fields edit.
  const values: SegmentValues = segment
  const form = useAppForm({
    defaultValues: values,
    validators: { onChange: segmentSchema },
    onSubmit: ({ value }) => save(value),
  })
  // How many times a Save's answer reset the form: the Condition builder starts again from it
  // (SegmentFields).
  const [loads, reloaded] = useReducer((count: number) => count + 1, 0)
  const mutation = useResourceMutation({
    mutation: siteSegmentsUpdateMutation(),
    successMessage: t(($) => $.notifications.segmentUpdated),
    errorTitle: t(($) => $.alerts.segmentSaveErrorTitle),
    form: { showFieldErrors: (error) => showFieldErrors(form, error) },
    onDone: (updated) => {
      form.reset(updated)
      reloaded()
    },
  })
  function save(value: SegmentValues) {
    mutation.mutate({ path, body: value })
  }
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)

  return (
    <Stack>
      <PageHeader title={t(($) => $.segments.editTitle)}>
        <ViewLink target={{ to: segmentsDetailRoute.to, params: { workspaceId, segmentId } }} />
      </PageHeader>
      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          <SegmentFields form={form} loads={loads} />
          <SegmentButtons pending={mutation.isPending} />
        </Stack>
      </SaveForm>
      {/* A pending Save carries the changes: leaving then loses nothing. */}
      <LeaveDialog dirty={changed && !mutation.isPending} message={t(($) => $.leave.message)} />
    </Stack>
  )
}

function SegmentButtons({ pending }: { pending: boolean }) {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  return (
    <Group justify="flex-end">
      <ButtonLink variant="default" to={segmentsRoute.to} params={{ workspaceId }}>
        {t(($) => $.actions.cancel)}
      </ButtonLink>
      <Button type="submit" loading={pending}>
        {t(($) => $.actions.save)}
      </Button>
    </Group>
  )
}
