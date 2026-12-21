import { DataList, Stack, Text } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQueries, useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { LeaveDialog } from '../../../components/LeaveDialog.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { ConsentStatementSection } from '../../../components/workspace-settings/ConsentStatementSection.tsx'
import { postalCodeAdvice } from '../../../components/workspace-settings/PostalAddressFields.tsx'
import { WorkspaceForm } from '../../../components/workspace-settings/WorkspaceForm.tsx'
import { FormActions } from '../../../forms/FormActions.tsx'
import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { useAppForm } from '../../../forms/useAppForm.ts'
import { SiteUpdateWorkspaceInput as zSiteUpdateWorkspaceInput } from '../../../generated/site-orval/forms.ts'
import type {
  SitePostalAddress,
  SiteWorkspaceResource,
  SiteWorkspaceUpdateResult,
} from '../../../generated/site-orval/models.ts'
import {
  getSitePostalAddressFormatsListCountriesSuspenseQueryOptions,
  getSitePostalAddressFormatsGetSuspenseQueryOptions,
} from '../../../generated/site-orval/site-postal-address-formats/site-postal-address-formats.ts'
import {
  getSiteWorkspacesGetSuspenseQueryOptions,
  useSiteWorkspacesUpdate,
} from '../../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { Route as generalRoute } from '../../../routes/workspaces/$workspaceId/settings/index.tsx'
import { TIME_ZONES } from '../../../utils/datetime.ts'
import { can } from '../../../utils/permissions.ts'
import { SendCapSection } from '../SendCapSection.tsx'
import { ControlGroupSection } from './ControlGroupSection.tsx'
import { DangerZoneSection } from './DangerZoneSection.tsx'
import { EngagementTrackingDefaultSection } from './EngagementTrackingDefaultSection.tsx'
import { RevenueSettingsSection } from './RevenueSettingsSection.tsx'
import { SendingRulesSection } from './SendingRulesSection.tsx'
import { Setting } from './Setting.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

// The time zone is a field of the General form's singleton: the update sends the Workspace as read with
// the zone changed (ADR 0206).
type TimezoneValues = z.input<typeof zSiteUpdateWorkspaceInput>

// The Workspace time zone (ADR 0057): the zone every report counts its days in. Changing it needs
// workspace:timezone.
function TimezoneForm({ workspaceId, onClose }: { workspaceId: string; onClose: () => void }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()

  const { data } = useSuspenseQuery(getSiteWorkspacesGetSuspenseQueryOptions(workspaceId))
  const values: TimezoneValues = data
  const form = useAppForm({
    defaultValues: values,
    validators: {
      onDynamic: zSiteUpdateWorkspaceInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useSiteWorkspacesUpdate({
    mutation: {
      onSuccess: () => {
        actionFeedback.success(t(($) => $.settings.saved))
        return onClose()
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.errorTitle),
          form,
        ),
    },
  })
  async function save(value: TimezoneValues) {
    await mutation.mutateAsync({ workspaceId, data: value })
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
  const [{ data: countries }, { data: format }] = useSuspenseQueries({
    queries: [
      getSitePostalAddressFormatsListCountriesSuspenseQueryOptions(),
      getSitePostalAddressFormatsGetSuspenseQueryOptions(address.country),
    ],
  })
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
  const { data } = useSuspenseQuery(getSiteWorkspacesGetSuspenseQueryOptions(workspaceId))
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
