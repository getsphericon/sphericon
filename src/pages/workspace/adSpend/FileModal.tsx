import { Alert, SimpleGrid, Stack, Table, Text } from '@mantine/core'
import { IconFileTypeCsv } from '@tabler/icons-react'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQuery } from '@tanstack/react-query'
import { isEqual } from 'es-toolkit'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { ApiErrorAlert } from '../../../components/ApiErrorAlert.tsx'
import { Icon } from '../../../components/Icon.tsx'
import { RoutedDialog } from '../../../components/RoutedDialog.tsx'
import { chosen } from '../../../forms/chosen.ts'
import { FormActions } from '../../../forms/FormActions.tsx'
import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { useAppForm } from '../../../forms/useAppForm.ts'
import {
  ContactImportDateFormat as zContactImportDateFormat,
  ContactImportDecimalSeparator as zContactImportDecimalSeparator,
} from '../../../generated/site-orval/forms.ts'
import type { SiteAdSpendFile } from '../../../generated/site-orval/models.ts'
import {
  useSiteAdSpendLoadFile,
  useSiteAdSpendPreviewFile,
} from '../../../generated/site-orval/site-ad-spend/site-ad-spend.ts'
import { useFormat } from '../../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { Route as adSpendRoute } from '../../../routes/workspaces/$workspaceId/analytics/ad-spend.tsx'
import { Route as workspaceRoute } from '../../../routes/workspaces/$workspaceId/route.tsx'
import { can } from '../../../utils/permissions.ts'
import { workspaceOptions } from '../../../utils/workspace.ts'
import { SpentElsewhere } from './SpentElsewhere.tsx'

// The body of both requests is the file whole, which the form holds as a field (ADR 0203).
const fileSchema = z.object({
  file: chosen(z.file()),
  dateFormat: zContactImportDateFormat,
  decimalSeparator: zContactImportDecimalSeparator,
})
type FileValues = z.input<typeof fileSchema>

const NO_FILE: FileValues = { file: null, dateFormat: 'yyyy-mm-dd', decimalSeparator: 'point' }

// AdSpendFileModal adds ad spend from a CSV file (ADR 0427), over the list at an address of its own.
// The first submit reads the file and says what it holds; the second keeps its right rows. A change
// of the form after the first asks to read the file again.
export function AdSpendFileModal() {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const { data: workspace } = useSuspenseQuery(workspaceOptions(workspaceId))
  const load = useSiteAdSpendLoadFile()
  return (
    <RoutedDialog
      list={adSpendRoute.to}
      title={t(($) => $.adSpend.file.title)}
      size="lg"
      allowed={can(workspace, 'ad_spend:manage')}
      pending={load.isPending}
    >
      {(close) => (
        <FileForm
          workspaceId={workspaceId}
          load={load}
          onCancel={() => close()}
          onLoaded={() => close({ replace: true })}
        />
      )}
    </RoutedDialog>
  )
}

function FileForm({
  workspaceId,
  load,
  onCancel,
  onLoaded,
}: {
  workspaceId: string
  load: ReturnType<typeof useSiteAdSpendLoadFile>
  onCancel: () => void
  onLoaded: () => void
}) {
  const { t } = useTranslation()
  const feedback = useMutationFeedback()
  const preview = useSiteAdSpendPreviewFile({ mutation: { meta: { invalidates: false } } })
  // What was read, and of which file in which formats.
  const [read, setRead] = useState<{ of: FileValues; holds: SiteAdSpendFile }>()
  const form = useAppForm({
    defaultValues: NO_FILE,
    validators: {
      onDynamic: fileSchema,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, send(value)),
    },
  })
  const values = useSelector(form.store, (state) => state.values)
  const held = read && isEqual(read.of, values) ? read.holds : undefined
  const ready = held !== undefined && held.rightRows > 0
  const pending = preview.isPending || load.isPending
  const failed = ready ? load.error : preview.error

  async function send(value: FileValues) {
    const { file, ...params } = value
    if (file === null) {
      return
    }
    const request = { workspaceId, data: file, params }
    if (!ready) {
      setRead({ of: value, holds: await preview.mutateAsync(request) })
      return
    }
    await load.mutateAsync(request, {
      onSuccess: ({ rightRows }) => {
        feedback.success(t(($) => $.adSpend.file.added, { count: rightRows }))
        onLoaded()
      },
    })
  }

  // A refusal of the file names no field (the body is the file): it shows above the buttons.
  return (
    <SaveForm form={form} pending={pending} saving={load.isPending}>
      <Stack>
        <Text variant="description" size="sm" c="dimmed">
          {t(($) => $.adSpend.file.description)}
        </Text>
        <form.AppField name="file">
          {(field) => (
            <field.FileField
              label={t(($) => $.contactImports.file)}
              description={t(($) => $.contactImports.fileHint)}
              accept=".csv,text/csv"
              leftSection={<Icon icon={IconFileTypeCsv} />}
              clearable
              clearButtonProps={{ 'aria-label': t(($) => $.actions.clear) }}
            />
          )}
        </form.AppField>
        <SimpleGrid cols={{ base: 1, sm: 2 }}>
          <form.AppField name="dateFormat">
            {(field) => (
              <field.SelectField
                label={t(($) => $.contactImports.dateFormat)}
                data={zContactImportDateFormat.options.map((format) => ({
                  value: format,
                  label: format === 'rfc3339' ? t(($) => $.contactImports.dateTime) : format,
                }))}
                allowDeselect={false}
              />
            )}
          </form.AppField>
          <form.AppField name="decimalSeparator">
            {(field) => (
              <field.SelectField
                label={t(($) => $.contactImports.decimalSeparator)}
                data={zContactImportDecimalSeparator.options.map((separator) => ({
                  value: separator,
                  label:
                    separator === 'point'
                      ? t(($) => $.contactImports.point)
                      : t(($) => $.contactImports.comma),
                }))}
                allowDeselect={false}
              />
            )}
          </form.AppField>
        </SimpleGrid>
        {held ? <FileHolds file={held} /> : null}
        {failed ? <ApiErrorAlert error={failed} title={t(($) => $.adSpend.file.error)} /> : null}
        <FormActions
          submitLabel={
            ready
              ? t(($) => $.adSpend.file.addRows, { count: held.rightRows })
              : t(($) => $.adSpend.file.read)
          }
          loading={pending}
          onCancel={onCancel}
        />
      </Stack>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={load.isPending} />
      </form.AppForm>
    </SaveForm>
  )
}

// What a file holds: the rows that can be added with their days and totals, by which a person sees a
// wrong format, and the wrong rows with why.
function FileHolds({ file }: { file: SiteAdSpendFile }) {
  const { t } = useTranslation()
  const { formatDay, formatMoney, formatNumber } = useFormat()
  const untold = file.wrongRows - file.wrong.length
  return (
    <Stack aria-live="polite">
      {file.firstDay !== null && file.lastDay !== null ? (
        <Text size="sm">
          {t(($) => $.adSpend.file.holds, {
            count: file.rightRows,
            firstDay: formatDay(file.firstDay),
            lastDay: formatDay(file.lastDay),
            totals: file.totals
              .map(({ spend, currency }) => formatMoney(spend, currency))
              .join(', '),
          })}
        </Text>
      ) : (
        <Text size="sm">{t(($) => $.adSpend.file.noRightRows)}</Text>
      )}
      {file.ignoredColumns.length > 0 ? (
        <Text size="sm" c="dimmed">
          {t(($) => $.adSpend.file.ignoredColumns, { columns: file.ignoredColumns.join(', ') })}
        </Text>
      ) : null}
      <SpentElsewhere elsewhere={file.elsewhere} />
      {file.wrongRows > 0 ? (
        <Alert color="yellow" title={t(($) => $.adSpend.file.wrongRows, { count: file.wrongRows })}>
          <Table.ScrollContainer minWidth={0} maxHeight={240}>
            <Table>
              <Table.Thead>
                <Table.Tr>
                  <Table.Th>{t(($) => $.adSpend.file.line)}</Table.Th>
                  <Table.Th>{t(($) => $.adSpend.file.reason)}</Table.Th>
                </Table.Tr>
              </Table.Thead>
              <Table.Tbody>
                {file.wrong.map(({ line, reason }) => (
                  <Table.Tr key={line}>
                    <Table.Td>{formatNumber(line)}</Table.Td>
                    <Table.Td>{reason}</Table.Td>
                  </Table.Tr>
                ))}
              </Table.Tbody>
            </Table>
          </Table.ScrollContainer>
          {untold > 0 ? (
            <Text size="sm">{t(($) => $.adSpend.file.moreWrongRows, { count: untold })}</Text>
          ) : null}
        </Alert>
      ) : null}
    </Stack>
  )
}
