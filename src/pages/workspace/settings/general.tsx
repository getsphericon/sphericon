import { DataList, Stack, Text } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { LeaveDialog } from '../../../components/LeaveDialog.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { FormActions } from '../../../forms/FormActions.tsx'
import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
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
import { SendCapSection } from '../SendCapSection.tsx'
import { ConsentStatementSection } from './ConsentStatementSection.tsx'
import { ControlGroupSection } from './ControlGroupSection.tsx'
import { DangerZoneSection } from './DangerZoneSection.tsx'
import { EngagementTrackingDefaultSection } from './EngagementTrackingDefaultSection.tsx'
import { PostalAddressFields, postalCodeAdvice } from './PostalAddressFields.tsx'
import type { GeneralValues } from './PostalAddressFields.tsx'
import { RevenueSettingsSection } from './RevenueSettingsSection.tsx'
import { SendingRulesSection } from './SendingRulesSection.tsx'
import { Setting } from './Setting.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

type TimezoneValues = z.input<typeof zSiteWorkspaceTimezoneInput>

// The Workspace's name or its postal address, each a setting of its own: the update sends the
// Workspace as read with the one `setting` changed (ADR 0206), so the other goes back as it was.
// Changing either needs workspace:update (ADR 0043). `onSaved` hands the update's answer to the
// page, which shows its advice on the postal code once the modal is gone.
function WorkspaceForm({
  workspaceId,
  setting,
  saved,
  onSaved,
  onClose,
}: {
  workspaceId: string
  setting: 'name' | 'postalAddress'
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
    validators: {
      onDynamic: zSiteUpdateWorkspaceInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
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
  async function save(value: GeneralValues) {
    await mutation.mutateAsync({ path, body: value })
  }
  // isDirty stays once a field changed, even when it is typed back; this follows the values.
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)

  return (
    <>
      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          {setting === 'name' ? (
            <form.AppField name="name">
              {(field) => (
                <field.TextField
                  aria-label={t(($) => $.settings.nameLabel)}
                  aria-required
                  data-autofocus
                />
              )}
            </form.AppField>
          ) : (
            <PostalAddressFields form={form} saved={saved} />
          )}
          <FormActions onCancel={onClose} loading={mutation.isPending} />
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
    validators: {
      onDynamic: zSiteWorkspaceTimezoneInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useResourceMutation({
    mutation: siteWorkspacesSetTimezoneMutation(),
    successMessage: t(($) => $.settings.saved),
    errorTitle: t(($) => $.settings.errorTitle),
    form,
    onDone: onClose,
  })
  async function save(value: TimezoneValues) {
    await mutation.mutateAsync({ path, body: value })
  }
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)

  return (
    <>
      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          <form.AppField name="timezone">
            {(field) => (
              <field.SelectField
                aria-label={t(($) => $.settings.timezoneLabel)}
                description={t(($) => $.settings.timezoneDescription)}
                data={TIME_ZONES}
                searchable
                allowDeselect={false}
              />
            )}
          </form.AppField>
          <FormActions onCancel={onClose} loading={mutation.isPending} />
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
    .map((name) => ({
      name,
      line:
        name === 'region'
          ? (format.regions.find(({ code }) => code === address.region)?.name ?? address.region)
          : address[name],
    }))
    .filter(({ line }) => line !== '')
  const country = countries.items.find(({ code }) => code === address.country)?.name
  return (
    <Stack gap={0}>
      {lines.map(({ name, line }) => (
        <Text key={name} size="sm">
          {line}
        </Text>
      ))}
      <Text size="sm">{country ?? address.country}</Text>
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
    <DataList>
      <Setting
        label={t(($) => $.settings.nameLabel)}
        value={data.name}
        editLabel={canUpdate ? t(($) => $.settings.editName) : undefined}
        errorTitle={errorTitle}
        renderForm={(close) => (
          <WorkspaceForm
            workspaceId={workspaceId}
            setting="name"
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
                <Text variant="description" size="xs" c="dimmed">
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
            setting="postalAddress"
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
    </DataList>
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
          <ConsentStatementSection workspace={workspace} />
          <EngagementTrackingDefaultSection workspace={workspace} />
          <SendingRulesSection workspace={workspace} />
          {/* The Send cap counts the sends of every Channel (ADR 0067), so it sits beside the
          Sending rules, which hold across Channels too, not on one Channel's page. */}
          <SendCapSection sendCap={workspace.sendCap} />
          <DangerZoneSection workspace={workspace} />
        </Stack>
      )}
    </SettingsFrame>
  )
}
