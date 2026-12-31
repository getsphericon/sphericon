import { SimpleGrid, Stack, Text } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQuery } from '@tanstack/react-query'
import { isEqual } from 'es-toolkit'
import { useEffect, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { RoutedDialog } from '../../../components/RoutedDialog.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { chosen } from '../../../forms/chosen.ts'
import { FormActions } from '../../../forms/FormActions.tsx'
import { placeRefusals, submitRefusal } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { useAppForm } from '../../../forms/useAppForm.ts'
import { CURRENCIES } from '../../../generated/currencies.gen.ts'
import { SiteAdSpendEntryInput as zSiteAdSpendEntryInput } from '../../../generated/site-orval/forms.ts'
import type {
  SiteAdSpendElsewhere,
  SiteAdSpendEntryInput,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteAdSpendEntriesGetSuspenseQueryOptions,
  useSiteAdSpendEntriesCreate,
  useSiteAdSpendEntriesPreview,
  useSiteAdSpendEntriesUpdate,
} from '../../../generated/site-orval/site-ad-spend/site-ad-spend.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { Route as adSpendRoute } from '../../../routes/workspaces/$workspaceId/analytics/ad-spend.tsx'
import { Route as entryRoute } from '../../../routes/workspaces/$workspaceId/analytics/ad-spend/entries/$entryId.tsx'
import { Route as workspaceRoute } from '../../../routes/workspaces/$workspaceId/route.tsx'
import { can } from '../../../utils/permissions.ts'
import { workspaceOptions } from '../../../utils/workspace.ts'
import { SpentElsewhere } from './SpentElsewhere.tsx'

// The entry as the form holds it: its days and its currency are null until they are picked.
const { firstDay, lastDay, currency } = zSiteAdSpendEntryInput.shape
const entrySchema = zSiteAdSpendEntryInput.extend({
  firstDay: chosen(firstDay),
  lastDay: chosen(lastDay),
  currency: chosen(currency),
})
type EntryValues = z.input<typeof entrySchema>

const NO_ENTRY: EntryValues = {
  campaignName: '',
  campaignId: '',
  firstDay: null,
  lastDay: null,
  currency: null,
  spend: '',
}

// NewAdSpendModal enters what a campaign spent over a period (ADR 0427), over the list at an address
// of its own (ADR 0348).
export function NewAdSpendModal() {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const { data: workspace } = useSuspenseQuery(workspaceOptions(workspaceId))
  const create = useSiteAdSpendEntriesCreate()
  return (
    <RoutedDialog
      list={adSpendRoute.to}
      title={t(($) => $.adSpend.entry.createTitle)}
      allowed={can(workspace, 'ad_spend:manage')}
      pending={create.isPending}
    >
      {(close) => (
        <EntryForm
          workspaceId={workspaceId}
          entry={NO_ENTRY}
          pending={create.isPending}
          onCancel={() => close()}
          save={async (data) => {
            await create.mutateAsync(
              { workspaceId, data },
              { onSuccess: () => close({ replace: true }) },
            )
          }}
        />
      )}
    </RoutedDialog>
  )
}

// AdSpendEntryModal corrects an entry as it was made: the whole period, whichever of its days the
// person opened.
export function AdSpendEntryModal() {
  const { t } = useTranslation()
  const { workspaceId, entryId } = entryRoute.useParams()
  const { data: workspace } = useSuspenseQuery(workspaceOptions(workspaceId))
  const update = useSiteAdSpendEntriesUpdate()
  return (
    <RoutedDialog
      list={adSpendRoute.to}
      title={t(($) => $.adSpend.entry.editTitle)}
      allowed={can(workspace, 'ad_spend:manage')}
      pending={update.isPending}
    >
      {(close) => (
        <QueryBoundary
          fallback={<BlockSkeleton />}
          errorTitle={t(($) => $.adSpend.entry.loadError)}
        >
          <EntryUpdate
            key={entryId}
            workspaceId={workspaceId}
            entryId={entryId}
            pending={update.isPending}
            onCancel={() => close()}
            save={async (data) => {
              await update.mutateAsync(
                { workspaceId, entryId, data },
                { onSuccess: () => close({ replace: true }) },
              )
            }}
          />
        </QueryBoundary>
      )}
    </RoutedDialog>
  )
}

interface EntryFormProps {
  workspaceId: string
  entry: EntryValues
  pending: boolean
  onCancel: () => void
  save: (data: SiteAdSpendEntryInput) => Promise<void>
}

function EntryUpdate({
  workspaceId,
  entryId,
  ...form
}: Omit<EntryFormProps, 'entry'> & { entryId: string }) {
  const { data } = useSuspenseQuery(
    getSiteAdSpendEntriesGetSuspenseQueryOptions(workspaceId, entryId),
  )
  const { id: _, ...entry } = data
  return <EntryForm workspaceId={workspaceId} entry={entry} {...form} />
}

// The first submit of an entry whose campaign has spend elsewhere on its days says so, and the second
// saves it; a change of the form after the first checks it again.
function EntryForm({ workspaceId, entry, pending: saving, onCancel, save }: EntryFormProps) {
  const { t } = useTranslation()
  const feedback = useMutationFeedback()
  const preview = useSiteAdSpendEntriesPreview({ mutation: { meta: { invalidates: false } } })
  const pending = saving || preview.isPending
  const [warned, setWarned] = useState<{ of: EntryValues; elsewhere: SiteAdSpendElsewhere[] }>()
  // A person who closes the window, or is asked about leaving it, while the preview runs does not
  // get the entry saved: a save begun under that question would be kept whatever the answer.
  // Counted, so that a submit sees what happened since it began.
  const abandoned = useRef(0)
  const abandon = () => {
    abandoned.current += 1
  }
  useEffect(
    () => () => {
      abandoned.current += 1
    },
    [],
  )
  const form = useAppForm({
    defaultValues: entry,
    validators: {
      onDynamic: entrySchema,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> => {
        try {
          const data = zSiteAdSpendEntryInput.parse(value)
          const before = abandoned.current
          if (!warned || !isEqual(warned.of, value)) {
            const { elsewhere } = await preview.mutateAsync({ workspaceId, data })
            if (elsewhere.length > 0) {
              setWarned({ of: value, elsewhere })
              return undefined
            }
          }
          if (abandoned.current !== before) {
            return undefined
          }
          await save(data)
          return undefined
        } catch (error) {
          feedback.error(
            error,
            t(($) => $.adSpend.entry.saveError),
            formApi,
          )
          return submitRefusal(placeRefusals(formApi, error))
        }
      },
    },
  })
  const values = useSelector(form.store, (state) => state.values)
  const told = warned && isEqual(warned.of, values) ? warned.elsewhere : undefined
  return (
    <SaveForm form={form} pending={pending} saving={saving} onAsk={abandon}>
      <Stack>
        <Text variant="description" size="sm" c="dimmed">
          {t(($) => $.adSpend.entry.description)}
        </Text>
        <form.AppField name="campaignName">
          {(field) => (
            <field.TextField
              label={t(($) => $.adSpend.entry.campaignName)}
              description={t(($) => $.adSpend.entry.campaignNameHint)}
              withAsterisk
              data-autofocus
            />
          )}
        </form.AppField>
        <form.AppField name="campaignId">
          {(field) => (
            <field.TextField
              label={t(($) => $.adSpend.entry.campaignId)}
              description={t(($) => $.adSpend.entry.campaignIdHint)}
            />
          )}
        </form.AppField>
        <SimpleGrid cols={{ base: 1, sm: 2 }}>
          <form.AppField name="firstDay">
            {(field) => <field.DateField label={t(($) => $.adSpend.entry.firstDay)} withAsterisk />}
          </form.AppField>
          <form.AppField name="lastDay">
            {(field) => <field.DateField label={t(($) => $.adSpend.entry.lastDay)} withAsterisk />}
          </form.AppField>
          <form.AppField name="spend">
            {(field) => (
              <field.TextField
                label={t(($) => $.adSpend.entry.spend)}
                placeholder="1250.50"
                inputMode="decimal"
                withAsterisk
              />
            )}
          </form.AppField>
          <form.AppField name="currency">
            {(field) => (
              <field.SelectField
                label={t(($) => $.adSpend.entry.currency)}
                data={CURRENCIES}
                searchable
                allowDeselect={false}
                withAsterisk
              />
            )}
          </form.AppField>
        </SimpleGrid>
        <Stack aria-live="polite">{told ? <SpentElsewhere elsewhere={told} /> : null}</Stack>
        <FormActions
          submitLabel={told ? t(($) => $.adSpend.entry.saveAnyway) : t(($) => $.actions.save)}
          loading={pending}
          onCancel={onCancel}
        />
      </Stack>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={saving} onAsk={abandon} />
      </form.AppForm>
    </SaveForm>
  )
}
