import { Stack } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { Setting } from '../../../components/Setting.tsx'
import { FormActions } from '../../../forms/FormActions.tsx'
import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { useAppForm } from '../../../forms/useAppForm.ts'
import { CURRENCIES } from '../../../generated/currencies.gen.ts'
import {
  AdWindowDays as zAdWindowDays,
  AttributionWindowDays as zAttributionWindowDays,
  SiteUpdateRevenueSettingsInput as zSiteUpdateRevenueSettingsInput,
} from '../../../generated/site-orval/forms.ts'
import type { SiteWorkspaceResource } from '../../../generated/site-orval/models.ts'
import {
  getSiteWorkspacesGetRevenueSettingsSuspenseQueryOptions,
  useSiteWorkspacesUpdateRevenueSettings,
} from '../../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { boundsOf } from '../../../utils/bounds.ts'
import { can } from '../../../utils/permissions.ts'

type RevenueSetting = 'reportingCurrency' | WindowSetting
type WindowSetting = 'attributionWindowDays' | 'adWindowDays'

// The bounds the contract declares, read off its generated schema.
const WINDOW_DAYS = {
  attributionWindowDays: boundsOf(zAttributionWindowDays),
  adWindowDays: boundsOf(zAdWindowDays),
}

// The settings as the form holds them: the update's input, which the read is (ADR 0206). A
// Reporting currency not chosen yet is null, which the update keeps as it is.
type RevenueValues = z.input<typeof zSiteUpdateRevenueSettingsInput>

// The Reporting currency, the Attribution window or the Ad window, each a setting of its own: the update sends the
// settings as read with the one changed (ADR 0206), so the others go back as they were.
function RevenueForm({
  workspaceId,
  setting,
  onClose,
}: {
  workspaceId: string
  setting: RevenueSetting
  onClose: () => void
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()

  const { data } = useSuspenseQuery(
    getSiteWorkspacesGetRevenueSettingsSuspenseQueryOptions(workspaceId),
  )
  const values: RevenueValues = {
    reportingCurrency: data.reportingCurrency,
    attributionWindowDays: data.attributionWindowDays,
    adWindowDays: data.adWindowDays,
    revision: data.revision,
  }
  const form = useAppForm({
    defaultValues: values,
    validators: {
      onDynamic: zSiteUpdateRevenueSettingsInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const windows = {
    attributionWindowDays: {
      label: t(($) => $.settings.revenue.windowLabel),
      description: t(($) => $.settings.revenue.windowDescription),
    },
    adWindowDays: {
      label: t(($) => $.settings.revenue.adWindowLabel),
      description: t(($) => $.settings.revenue.adWindowDescription),
    },
  }
  const mutation = useSiteWorkspacesUpdateRevenueSettings({
    mutation: {
      onSuccess: () => {
        actionFeedback.success(t(($) => $.settings.saved))
        return onClose()
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.revenue.errorTitle),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(value: RevenueValues) {
    await mutation.mutateAsync({ workspaceId, data: value })
  }

  return (
    <>
      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          {setting === 'reportingCurrency' ? (
            <form.AppField name="reportingCurrency">
              {(field) => (
                <field.SelectField
                  aria-label={t(($) => $.settings.revenue.currencyLabel)}
                  description={t(($) => $.settings.revenue.currencyDescription)}
                  placeholder={t(($) => $.settings.revenue.currencyPlaceholder)}
                  data={CURRENCIES}
                  searchable
                  allowDeselect={false}
                />
              )}
            </form.AppField>
          ) : (
            <form.AppField name={setting}>
              {(field) => (
                <field.NumberField
                  aria-label={windows[setting].label}
                  description={windows[setting].description}
                  min={WINDOW_DAYS[setting].min}
                  max={WINDOW_DAYS[setting].max}
                  allowDecimal={false}
                  allowNegative={false}
                  clampBehavior="strict"
                  data-autofocus
                />
              )}
            </form.AppField>
          )}
          <FormActions onCancel={onClose} loading={mutation.isPending} />
        </Stack>
      </SaveForm>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={mutation.isPending} />
      </form.AppForm>
    </>
  )
}

// RevenueSettingRows are the rows of the Workspace's Reporting currency, Attribution window
// (ADR 0064) and Ad window (ADR 0427) in the list of the general settings. Every member sees them.
export function RevenueSettingRows({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  const workspaceId = workspace.id
  const { data } = useSuspenseQuery(
    getSiteWorkspacesGetRevenueSettingsSuspenseQueryOptions(workspaceId),
  )
  // An Owner or Admin changes them; a Member reads them (the server refuses a Member).
  const canEdit = can(workspace, 'revenue:configure')
  const errorTitle = t(($) => $.settings.revenue.loadError)
  return (
    <>
      <Setting
        label={t(($) => $.settings.revenue.currencyLabel)}
        value={data.reportingCurrency}
        editLabel={canEdit ? t(($) => $.settings.revenue.editCurrency) : undefined}
        errorTitle={errorTitle}
        renderForm={(close) => (
          <RevenueForm workspaceId={workspaceId} setting="reportingCurrency" onClose={close} />
        )}
      />
      <Setting
        label={t(($) => $.settings.revenue.windowLabel)}
        value={data.attributionWindowDays}
        editLabel={canEdit ? t(($) => $.settings.revenue.editWindow) : undefined}
        errorTitle={errorTitle}
        renderForm={(close) => (
          <RevenueForm workspaceId={workspaceId} setting="attributionWindowDays" onClose={close} />
        )}
      />
      <Setting
        label={t(($) => $.settings.revenue.adWindowLabel)}
        value={data.adWindowDays}
        editLabel={canEdit ? t(($) => $.settings.revenue.editAdWindow) : undefined}
        errorTitle={errorTitle}
        renderForm={(close) => (
          <RevenueForm workspaceId={workspaceId} setting="adWindowDays" onClose={close} />
        )}
      />
    </>
  )
}
