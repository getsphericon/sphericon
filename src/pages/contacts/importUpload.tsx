import { Stack, Text } from '@mantine/core'
import { IconFileTypeCsv } from '@tabler/icons-react'
import { useIsMutating, useSuspenseQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { ApiErrorAlert } from '../../components/ApiErrorAlert.tsx'
import { Icon } from '../../components/Icon.tsx'
import { RoutedDialog } from '../../components/RoutedDialog.tsx'
import { chosen } from '../../forms/chosen.ts'
import { FormActions } from '../../forms/FormActions.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  getSiteContactImportsCreateMutationKey,
  useSiteContactImportsCreate,
} from '../../generated/site-orval/site-contact-imports/site-contact-imports.ts'
import { Route as contactsRoute } from '../../routes/workspaces/$workspaceId/contacts.tsx'
import { Route as importRoute } from '../../routes/workspaces/$workspaceId/contacts/imports/new.tsx'
import { Route as importPageRoute } from '../../routes/workspaces/$workspaceId/contacts_/imports/$importId.tsx'
import { can } from '../../utils/permissions.ts'
import { workspaceOptions } from '../../utils/workspace.ts'

// The upload's form (ADR 0203): its body is the file whole, which the form holds as its one field.
const uploadSchema = z.object({ file: chosen(z.file()) })
type UploadValues = z.input<typeof uploadSchema>

// The first step of a CSV import (ADR 0138), over the list of Contacts at an address of its own (ADR
// 0348): the Member picks a file, which is uploaded whole and read by the server; a file it refuses
// says why. The import then opens on a page of its own.
export function NewContactImportModal() {
  const { t } = useTranslation()
  const { workspaceId } = importRoute.useParams()
  const { data: workspace } = useSuspenseQuery(workspaceOptions(workspaceId))
  // Only the upload's answer leads to the import, so the dialog stays until it comes.
  const pending = useIsMutating({ mutationKey: getSiteContactImportsCreateMutationKey() }) > 0
  return (
    <RoutedDialog
      list={contactsRoute.to}
      title={t(($) => $.contactImports.uploadTitle)}
      allowed={can(workspace, 'contacts:import')}
      pending={pending}
    >
      {(close) => <ContactImportUpload workspaceId={workspaceId} onCancel={() => close()} />}
    </RoutedDialog>
  )
}

function ContactImportUpload({
  workspaceId,
  onCancel,
}: {
  workspaceId: string
  onCancel: () => void
}) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const start: UploadValues = { file: null }
  const form = useAppForm({
    defaultValues: start,
    validators: {
      onDynamic: uploadSchema,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, send(value.file)),
    },
  })
  const upload = useSiteContactImportsCreate()
  // Pending until the import's page opens, so the file is not sent twice.
  const pending = upload.isPending || upload.isSuccess
  async function send(file: UploadValues['file']) {
    if (file !== null) {
      await upload.mutateAsync(
        { workspaceId, data: file },
        {
          // A callback of the call, not of the hook: it does not run once the dialog is gone. Past
          // the form's leave guard, the file being sent, and in place of its history entry, so Back
          // does not return to the sent form.
          onSuccess: (imp) =>
            void navigate({
              to: importPageRoute.to,
              params: { workspaceId, importId: imp.id },
              replace: true,
              ignoreBlocker: true,
            }),
        },
      )
    }
  }

  // A refusal of the file names no field (the body is the file): it shows above the buttons.
  return (
    <SaveForm form={form} pending={pending}>
      <Stack>
        <Text c="dimmed">{t(($) => $.contactImports.uploadDescription)}</Text>
        <form.AppField name="file">
          {(f) => (
            <f.FileField
              label={t(($) => $.contactImports.file)}
              description={t(($) => $.contactImports.fileHint)}
              accept=".csv,text/csv"
              leftSection={<Icon icon={IconFileTypeCsv} />}
              clearable
              clearButtonProps={{ 'aria-label': t(($) => $.actions.clear) }}
            />
          )}
        </form.AppField>
        {upload.isError ? (
          <ApiErrorAlert error={upload.error} title={t(($) => $.contactImports.uploadError)} />
        ) : null}
        <FormActions
          submitLabel={t(($) => $.contactImports.upload)}
          loading={pending}
          onCancel={onCancel}
        />
      </Stack>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={pending} />
      </form.AppForm>
    </SaveForm>
  )
}
