import { Button, Fieldset, Group, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { LeaveDialog } from '../../../components/LeaveDialog.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { showFieldErrors } from '../../../forms/showFieldErrors.ts'
import { useAppForm } from '../../../forms/useAppForm.ts'
import {
  siteWorkspacesGetOptions,
  siteWorkspacesSetTimezoneMutation,
  siteWorkspacesUpdateMutation,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteWorkspaceResource } from '../../../generated/site/types.gen.ts'
import {
  zSiteUpdateWorkspaceInput,
  zSiteWorkspaceTimezoneInput,
} from '../../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../../hooks/useResourceMutation.ts'
import { Route as generalRoute } from '../../../routes/workspaces/$workspaceId/settings/index.tsx'
import { TIME_ZONES } from '../../../utils/datetime.ts'
import { can } from '../../../utils/permissions.ts'
import { ControlGroupSection } from './ControlGroupSection.tsx'
import { DangerZoneSection } from './DangerZoneSection.tsx'
import { EngagementTrackingDefaultSection } from './EngagementTrackingDefaultSection.tsx'
import { PostalAddressFields } from './PostalAddressFields.tsx'
import type { GeneralValues } from './PostalAddressFields.tsx'
import { RevenueSettingsSection } from './RevenueSettingsSection.tsx'
import { SendingRulesSection } from './SendingRulesSection.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

type TimezoneValues = z.input<typeof zSiteWorkspaceTimezoneInput>

// The Save of a settings section, offered only to who may change it: anyone else sees the values
// read-only (the API refuses them).
function SaveButton({ pending }: { pending: boolean }) {
  const { t } = useTranslation()
  return (
    <Group justify="flex-end">
      <Button type="submit" loading={pending}>
        {t(($) => $.actions.save)}
      </Button>
    </Group>
  )
}

// The Workspace's name and postal address. Each section of the page edits the Workspace as read
// (ADR 0206): its Save sends the read with its edits, and the server ignores what it does not take.
// Renaming needs workspace:update (ADR 0043); anyone else sees the values read-only.
function GeneralSection({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  const path = { workspaceId: workspace.id }
  const { data } = useSuspenseQuery(siteWorkspacesGetOptions({ path }))
  const values: GeneralValues = data
  const form = useAppForm({
    defaultValues: values,
    validators: { onChange: zSiteUpdateWorkspaceInput },
    onSubmit: ({ value }) => save(value),
  })
  const mutation = useResourceMutation({
    mutation: siteWorkspacesUpdateMutation(),
    successMessage: t(($) => $.settings.saved),
    errorTitle: t(($) => $.settings.errorTitle),
    form: { showFieldErrors: (error) => showFieldErrors(form, error) },
    onDone: (saved) => form.reset(saved.workspace),
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  function save(value: GeneralValues) {
    mutation.mutate({ path, body: value })
  }
  // isDirty stays once a field changed, even when it is typed back; this follows the values.
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)
  const canEdit = can(workspace, 'workspace:update')

  return (
    <>
      <SaveForm form={form} pending={mutation.isPending}>
        <Fieldset variant="unstyled" disabled={!canEdit}>
          <Stack maw={420}>
            <form.AppField name="name">
              {(field) => <field.TextField label={t(($) => $.settings.nameLabel)} withAsterisk />}
            </form.AppField>
            <PostalAddressFields form={form} saved={mutation.data} />
            {canEdit && <SaveButton pending={mutation.isPending} />}
          </Stack>
        </Fieldset>
      </SaveForm>
      {/* A pending Save carries the changes: leaving then loses nothing. */}
      <LeaveDialog dirty={changed && !mutation.isPending} message={t(($) => $.leave.message)} />
    </>
  )
}

// TimezoneSection sets the Workspace time zone (ADR 0057): the zone every report counts its days
// in. Changing it needs workspace:timezone.
function TimezoneSection({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  const path = { workspaceId: workspace.id }
  const { data } = useSuspenseQuery(siteWorkspacesGetOptions({ path }))
  const values: TimezoneValues = data
  const form = useAppForm({
    defaultValues: values,
    validators: { onChange: zSiteWorkspaceTimezoneInput },
    onSubmit: ({ value }) => save(value),
  })
  const mutation = useResourceMutation({
    mutation: siteWorkspacesSetTimezoneMutation(),
    successMessage: t(($) => $.settings.saved),
    errorTitle: t(($) => $.settings.errorTitle),
    form: { showFieldErrors: (error) => showFieldErrors(form, error) },
    onDone: (saved) => form.reset(saved),
  })
  function save(value: TimezoneValues) {
    mutation.mutate({ path, body: value })
  }
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)
  const canEdit = can(workspace, 'workspace:timezone')

  return (
    <>
      <SaveForm form={form} pending={mutation.isPending}>
        <Fieldset variant="unstyled" disabled={!canEdit}>
          <Stack maw={420}>
            <form.AppField name="timezone">
              {(field) => (
                <field.SelectField
                  label={t(($) => $.settings.timezoneLabel)}
                  description={t(($) => $.settings.timezoneDescription)}
                  data={TIME_ZONES}
                  searchable
                  allowDeselect={false}
                />
              )}
            </form.AppField>
            {canEdit && <SaveButton pending={mutation.isPending} />}
          </Stack>
        </Fieldset>
      </SaveForm>
      <LeaveDialog dirty={changed && !mutation.isPending} message={t(($) => $.leave.message)} />
    </>
  )
}

export function GeneralPage() {
  const { t } = useTranslation()
  const { workspaceId } = generalRoute.useParams()

  return (
    <SettingsFrame workspaceId={workspaceId} title={t(($) => $.settings.nav.general)}>
      {(workspace) => (
        <Stack gap="xl">
          <QueryBoundary fallback={<BlockSkeleton />} errorTitle={t(($) => $.settings.errorTitle)}>
            <GeneralSection workspace={workspace} />
            <TimezoneSection workspace={workspace} />
          </QueryBoundary>
          <RevenueSettingsSection workspace={workspace} />
          <ControlGroupSection workspace={workspace} />
          <EngagementTrackingDefaultSection workspace={workspace} />
          <SendingRulesSection workspace={workspace} />
          <DangerZoneSection workspace={workspace} />
        </Stack>
      )}
    </SettingsFrame>
  )
}
