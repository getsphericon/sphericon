import { Button, Fieldset, Group, Stack, Title } from '@mantine/core'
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
  siteWorkspacesGetRevenueSettingsOptions,
  siteWorkspacesUpdateRevenueSettingsMutation,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteWorkspaceResource } from '../../../generated/site/types.gen.ts'
import {
  zAttributionWindowDays,
  zSiteUpdateRevenueSettingsInput,
} from '../../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../../hooks/useResourceMutation.ts'
import { boundsOf } from '../../../utils/bounds.ts'
import { can } from '../../../utils/permissions.ts'

// The bounds the contract declares, read off its generated schema.
const WINDOW_DAYS = boundsOf(zAttributionWindowDays)
const CURRENCIES = Intl.supportedValuesOf('currency')

// The settings as the form holds them: the update's input, which the read is (ADR 0206). A
// Reporting currency not chosen yet is null, which the update keeps as it is.
type RevenueValues = z.input<typeof zSiteUpdateRevenueSettingsInput>

function RevenueSettings({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  const path = { workspaceId: workspace.id }
  const { data } = useSuspenseQuery(siteWorkspacesGetRevenueSettingsOptions({ path }))
  const values: RevenueValues = data
  const form = useAppForm({
    defaultValues: values,
    validators: { onChange: zSiteUpdateRevenueSettingsInput },
    onSubmit: ({ value }) => save(value),
  })
  const mutation = useResourceMutation({
    mutation: siteWorkspacesUpdateRevenueSettingsMutation(),
    successMessage: t(($) => $.settings.saved),
    errorTitle: t(($) => $.settings.revenue.errorTitle),
    form: { showFieldErrors: (error) => showFieldErrors(form, error) },
    onDone: (saved) => form.reset(saved),
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  function save(value: RevenueValues) {
    mutation.mutate({ path, body: value })
  }
  // isDirty stays once a field changed, even when it is typed back; this follows the values.
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)
  // An Owner or Admin edits them; a Member sees them read-only (the server refuses a Member).
  const canEdit = can(workspace, 'revenue:configure')

  return (
    <>
      <SaveForm form={form} pending={mutation.isPending}>
        <Fieldset variant="unstyled" disabled={!canEdit}>
          <Stack maw={420}>
            <form.AppField name="reportingCurrency">
              {(field) => (
                <field.SelectField
                  label={t(($) => $.settings.revenue.currencyLabel)}
                  description={t(($) => $.settings.revenue.currencyDescription)}
                  placeholder={t(($) => $.settings.revenue.currencyPlaceholder)}
                  data={CURRENCIES}
                  searchable
                  allowDeselect={false}
                />
              )}
            </form.AppField>
            <form.AppField name="attributionWindowDays">
              {(field) => (
                <field.NumberField
                  label={t(($) => $.settings.revenue.windowLabel)}
                  description={t(($) => $.settings.revenue.windowDescription)}
                  min={WINDOW_DAYS.min}
                  max={WINDOW_DAYS.max}
                  allowDecimal={false}
                  allowNegative={false}
                  clampBehavior="strict"
                />
              )}
            </form.AppField>
            {canEdit && (
              <Group justify="flex-end">
                <Button type="submit" loading={mutation.isPending}>
                  {t(($) => $.actions.save)}
                </Button>
              </Group>
            )}
          </Stack>
        </Fieldset>
      </SaveForm>
      {/* A pending Save carries the changes: leaving then loses nothing. */}
      <LeaveDialog dirty={changed && !mutation.isPending} message={t(($) => $.leave.message)} />
    </>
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
