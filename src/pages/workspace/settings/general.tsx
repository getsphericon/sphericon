import { Stack, Text } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { LeaveDialog } from '../../../components/LeaveDialog.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { useAppForm } from '../../../forms/useAppForm.ts'
import {
  sitePostalAddressFormatsGetOptions,
  sitePostalAddressFormatsListCountriesOptions,
  siteWorkspacesGetOptions,
  siteWorkspacesSetTimezoneMutation,
  siteWorkspacesUpdateMutation,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type {
  SitePostalAddress,
  SiteWorkspaceResource,
  SiteWorkspaceUpdateResult,
} from '../../../generated/site/types.gen.ts'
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
import { Setting, SettingActions } from './Setting.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

type TimezoneValues = z.input<typeof zSiteWorkspaceTimezoneInput>

// The update's answer advises on the postal code it saved (a code off its country's usual format).
const POSTAL_CODE_ADVICE = 'postalAddress.postalCode'

// The advice of the last update on the postal code the Workspace holds, until that code changes.
function postalCodeAdvice(
  saved: SiteWorkspaceUpdateResult | undefined,
  address: SitePostalAddress | null,
) {
  const advised = saved?.workspace.postalAddress
  return advised &&
    address &&
    advised.country === address.country &&
    advised.postalCode === address.postalCode
    ? saved.warnings[POSTAL_CODE_ADVICE]
    : undefined
}

// The Workspace's name or its postal address, each a setting of its own: the update sends the
// Workspace as read with the one setting changed (ADR 0206), so the other goes back as it was.
// Changing either needs workspace:update (ADR 0043). `onSaved` hands the update's answer to the
// page, which shows its advice on the postal code once the modal is gone.
function WorkspaceForm({
  workspaceId,
  part,
  saved,
  onSaved,
  onClose,
}: {
  workspaceId: string
  part: 'name' | 'postalAddress'
  saved: SiteWorkspaceUpdateResult | undefined
  onSaved: (saved: SiteWorkspaceUpdateResult) => void
  onClose: () => void
}) {
  const { t } = useTranslation()
  const path = { workspaceId }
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
    form,
    onDone: (answer) => {
      onSaved(answer)
      onClose()
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  function save(value: GeneralValues) {
    mutation.mutate({ path, body: value })
  }
  // isDirty stays once a field changed, even when it is typed back; this follows the values.
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)

  return (
    <>
      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          {part === 'name' ? (
            <form.AppField name="name">
              {(field) => (
                <field.TextField
                  label={t(($) => $.settings.nameLabel)}
                  withAsterisk
                  data-autofocus
                />
              )}
            </form.AppField>
          ) : (
            <PostalAddressFields form={form} saved={saved} />
          )}
          <SettingActions onCancel={onClose} pending={mutation.isPending} />
        </Stack>
      </SaveForm>
      {/* A pending Save carries the changes: leaving then loses nothing. */}
      <LeaveDialog dirty={changed && !mutation.isPending} message={t(($) => $.leave.message)} />
    </>
  )
}

// The Workspace time zone (ADR 0057): the zone every report counts its days in. Changing it needs
// workspace:timezone.
function TimezoneForm({ workspaceId, onClose }: { workspaceId: string; onClose: () => void }) {
  const { t } = useTranslation()
  const path = { workspaceId }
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
    form,
    onDone: onClose,
  })
  function save(value: TimezoneValues) {
    mutation.mutate({ path, body: value })
  }
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)

  return (
    <>
      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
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
          <SettingActions onCancel={onClose} pending={mutation.isPending} />
        </Stack>
      </SaveForm>
      <LeaveDialog dirty={changed && !mutation.isPending} message={t(($) => $.leave.message)} />
    </>
  )
}

// The postal address as lines of text, in its country's layout, the country last.
function AddressLines({ address }: { address: SitePostalAddress }) {
  const { data: countries } = useSuspenseQuery(sitePostalAddressFormatsListCountriesOptions())
  const { data: format } = useSuspenseQuery(
    sitePostalAddressFormatsGetOptions({ path: { country: address.country } }),
  )
  const lines = format.fields
    .map((name) =>
      name === 'region'
        ? (format.regions.find(({ code }) => code === address.region)?.name ?? address.region)
        : address[name],
    )
    .filter((line) => line !== '')
  const country = countries.items.find(({ code }) => code === address.country)?.name
  return (
    <Stack gap={0}>
      {[...lines, country ?? address.country].map((line) => (
        <Text key={line} size="sm">
          {line}
        </Text>
      ))}
    </Stack>
  )
}

// The Workspace's name, postal address and time zone, each shown as read and edited alone.
function GeneralSettings({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  const workspaceId = workspace.id
  const { data } = useSuspenseQuery(siteWorkspacesGetOptions({ path: { workspaceId } }))
  // The last update's answer, whose advice on the postal code outlives its modal.
  const [saved, setSaved] = useState<SiteWorkspaceUpdateResult>()
  const advice = postalCodeAdvice(saved, data.postalAddress)
  const canUpdate = can(workspace, 'workspace:update')
  const errorTitle = t(($) => $.settings.loadErrorTitle)

  return (
    <Stack>
      <Setting
        label={t(($) => $.settings.nameLabel)}
        value={data.name}
        editLabel={canUpdate ? t(($) => $.settings.editName) : undefined}
        errorTitle={errorTitle}
        renderForm={(close) => (
          <WorkspaceForm
            workspaceId={workspaceId}
            part="name"
            saved={saved}
            onSaved={setSaved}
            onClose={close}
          />
        )}
      />
      <Setting
        label={t(($) => $.settings.postalAddressLabel)}
        value={
          data.postalAddress ? (
            <Stack gap={4}>
              <QueryBoundary fallback={<BlockSkeleton />} errorTitle={errorTitle}>
                <AddressLines address={data.postalAddress} />
              </QueryBoundary>
              {advice ? (
                <Text size="xs" c="dimmed">
                  {advice}
                </Text>
              ) : null}
            </Stack>
          ) : null
        }
        editLabel={canUpdate ? t(($) => $.settings.editPostalAddress) : undefined}
        errorTitle={errorTitle}
        renderForm={(close) => (
          <WorkspaceForm
            workspaceId={workspaceId}
            part="postalAddress"
            saved={saved}
            onSaved={setSaved}
            onClose={close}
          />
        )}
      />
      <Setting
        label={t(($) => $.settings.timezoneLabel)}
        value={data.timezone}
        editLabel={
          can(workspace, 'workspace:timezone') ? t(($) => $.settings.editTimezone) : undefined
        }
        errorTitle={errorTitle}
        renderForm={(close) => <TimezoneForm workspaceId={workspaceId} onClose={close} />}
      />
    </Stack>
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
            <GeneralSettings workspace={workspace} />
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
