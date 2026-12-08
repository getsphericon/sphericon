import { DataList, Editable, Stack, Text, useEditable } from '@mantine/core'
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
  zName,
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
import { PostalAddressFields, postalCodeAdvice } from './PostalAddressFields.tsx'
import type { GeneralValues } from './PostalAddressFields.tsx'
import { RevenueSettingsSection } from './RevenueSettingsSection.tsx'
import { SendingRulesSection } from './SendingRulesSection.tsx'
import { Setting, SettingActions, SettingItem } from './Setting.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

type TimezoneValues = z.input<typeof zSiteWorkspaceTimezoneInput>

// The Workspace's postal address: the update sends the Workspace as read with the address changed
// (ADR 0206), so the name goes back as it was. Changing it needs workspace:update (ADR 0043).
// `onSaved` hands the update's answer to the page, which shows its advice on the postal code once
// the modal is gone.
function PostalAddressForm({
  workspaceId,
  saved,
  onSaved,
  onClose,
}: {
  workspaceId: string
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
          <PostalAddressFields form={form} saved={saved} />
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

// The Workspace's name, edited in place with Mantine's Editable (docs/standards/ui.md, "Settings"):
// a click or the focus opens the field, Enter or leaving it saves, Escape drops the edit. The update
// sends the Workspace as read with the name changed (ADR 0206). A name left as it was, empty or
// longer than the contract allows sends nothing and the stored one comes back; a refusal brings the
// stored one back too, and its toast says why. Changing it needs workspace:update (ADR 0043).
function NameSetting({
  workspace,
  onSaved,
}: {
  workspace: SiteWorkspaceResource
  onSaved: (saved: SiteWorkspaceUpdateResult) => void
}) {
  const { t } = useTranslation()
  const path = { workspaceId: workspace.id }
  const { data } = useSuspenseQuery(siteWorkspacesGetOptions({ path }))
  const label = t(($) => $.settings.nameLabel)
  // The typed name, from the first keystroke until the save is answered; the stored one otherwise.
  const [draft, setDraft] = useState<string>()
  const mutation = useResourceMutation({
    mutation: siteWorkspacesUpdateMutation(),
    successMessage: t(($) => $.settings.saved),
    errorTitle: t(($) => $.settings.errorTitle),
    handleError: () => {
      setDraft(undefined)
      return false
    },
    onDone: (answer) => {
      setDraft(undefined)
      onSaved(answer)
    },
  })
  const editable = useEditable({
    value: draft ?? data.name,
    onChange: setDraft,
    onValueRevert: () => setDraft(undefined),
    onValueCommit: (name) => {
      // A pending save carries the name: a second one would go with the read it replaces. The field
      // stays enabled meanwhile, since a disabled preview drops the focus it was just given back.
      if (mutation.isPending) {
        return
      }
      if (name === data.name || name.trim() === '' || !zName.safeParse(name).success) {
        setDraft(undefined)
        return
      }
      mutation.mutate({ path, body: { ...data, name } })
    },
    readOnly: !can(workspace, 'workspace:update'),
  })

  return (
    <SettingItem label={label}>
      <Editable
        controller={editable}
        required
        {...(zName.maxLength === null ? {} : { maxLength: zName.maxLength })}
      >
        <Editable.Preview />
        <Editable.Input aria-label={label} />
      </Editable>
    </SettingItem>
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
      <NameSetting workspace={workspace} onSaved={setSaved} />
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
          <PostalAddressForm
            workspaceId={workspaceId}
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
          <EngagementTrackingDefaultSection workspace={workspace} />
          <SendingRulesSection workspace={workspace} />
          <DangerZoneSection workspace={workspace} />
        </Stack>
      )}
    </SettingsFrame>
  )
}
