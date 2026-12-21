import { DataList, Stack, Title } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQuery } from '@tanstack/react-query'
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
import { Setting } from './Setting.tsx'

// The bounds the contract declares, read off its generated schema.
const WINDOW_DAYS = boundsOf(zAttributionWindowDays)
const CURRENCIES = Intl.supportedValuesOf('currency')

// The settings as the form holds them: the update's input, which the read is (ADR 0206). A
// Reporting currency not chosen yet is null, which the update keeps as it is.
type RevenueValues = z.input<typeof zSiteUpdateRevenueSettingsInput>

// The Reporting currency or the Attribution window, each a setting of its own: the update sends the
// settings as read with the one changed (ADR 0206), so the other goes back as it was.
function RevenueForm({
  workspaceId,
  setting,
  onClose,
}: {
  workspaceId: string
  setting: 'reportingCurrency' | 'attributionWindowDays'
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
  // isDirty stays once a field changed, even when it is typed back; this follows the values.
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)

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
            <form.AppField name="attributionWindowDays">
              {(field) => (
                <field.NumberField
                  aria-label={t(($) => $.settings.revenue.windowLabel)}
                  description={t(($) => $.settings.revenue.windowDescription)}
                  min={WINDOW_DAYS.min}
                  max={WINDOW_DAYS.max}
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
      {/* A pending Save carries the changes: leaving then loses nothing. */}
      <LeaveDialog dirty={changed && !mutation.isPending} message={t(($) => $.leave.message)} />
    </>
  )
}

function RevenueSettings({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  const workspaceId = workspace.id
  const { data } = useSuspenseQuery(
    getSiteWorkspacesGetRevenueSettingsSuspenseQueryOptions(workspaceId),
  )
  // An Owner or Admin changes them; a Member reads them (the server refuses a Member).
  const canEdit = can(workspace, 'revenue:configure')
  const errorTitle = t(($) => $.settings.revenue.loadError)
  return (
    <DataList>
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
    </DataList>
  )
}

// RevenueSettingsSection holds the Workspace's Reporting currency and Attribution window
// (ADR 0064). Every member sees them.
export function RevenueSettingsSection({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  return (
    <Stack gap="xs">
      <Title order={4}>{t(($) => $.settings.revenue.title)}</Title>
      <QueryBoundary
        fallback={<BlockSkeleton />}
        errorTitle={t(($) => $.settings.revenue.loadError)}
      >
        <RevenueSettings workspace={workspace} />
      </QueryBoundary>
    </Stack>
  )
}
