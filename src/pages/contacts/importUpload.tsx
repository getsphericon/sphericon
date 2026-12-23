import { Button, Stack, Text } from '@mantine/core'
import { IconFileTypeCsv } from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { ApiErrorAlert } from '../../components/ApiErrorAlert.tsx'
import { Icon } from '../../components/Icon.tsx'
import { MissingPermission } from '../../components/MissingPermission.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { chosen } from '../../forms/chosen.ts'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { useSiteContactImportsCreate } from '../../generated/site-orval/site-contact-imports/site-contact-imports.ts'
import { Route as contactsRoute } from '../../routes/workspaces/$workspaceId/contacts.tsx'
import { Route as importPageRoute } from '../../routes/workspaces/$workspaceId/contacts_/imports/$importId.tsx'
import { Route as importRoute } from '../../routes/workspaces/$workspaceId/contacts_/imports/new.tsx'
import { can } from '../../utils/permissions.ts'
import { workspaceOptions } from '../../utils/workspace.ts'

// The upload's form (ADR 0203): its body is the file whole, which the form holds as its one field.
const uploadSchema = z.object({ file: chosen(z.file()) })
type UploadValues = z.input<typeof uploadSchema>

// The first step of a CSV import (ADR 0138): the Member picks a file, which is uploaded whole and
// read by the server; a file it refuses says why.
export function ContactImportUploadPage() {
  const { t } = useTranslation()
  const { workspaceId } = importRoute.useParams()
  const navigate = useNavigate()
  const { data: workspace } = useSuspenseQuery(workspaceOptions(workspaceId))
  const start: UploadValues = { file: null }
  const form = useAppForm({
    defaultValues: start,
    validators: {
      onDynamic: uploadSchema,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, send(value.file)),
    },
  })
  const upload = useSiteContactImportsCreate({
    mutation: {
      // Past the form's leave guard, the file being sent, and in place of its history entry, so
      // Back does not return to the sent form.
      onSuccess: (imp) =>
        void navigate({
          to: importPageRoute.to,
          params: { workspaceId, importId: imp.id },
          replace: true,
          ignoreBlocker: true,
        }),
    },
  })
  async function send(file: UploadValues['file']) {
    if (file !== null) {
      await upload.mutateAsync({ workspaceId, data: file })
    }
  }

  // A refusal of the file names no field (the body is the file): it shows above the button.
  return (
    <Stack maw={640}>
      <PageHeader
        trail={
          <AnchorLink to={contactsRoute.to} params={{ workspaceId }}>
            {t(($) => $.nav.contacts)}
          </AnchorLink>
        }
        title={t(($) => $.contactImports.uploadTitle)}
      />
      {can(workspace, 'contacts:import') ? (
        <SaveForm form={form} pending={upload.isPending}>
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
                />
              )}
            </form.AppField>
            {upload.isError ? (
              <ApiErrorAlert error={upload.error} title={t(($) => $.contactImports.uploadError)} />
            ) : null}
            <Button type="submit" w="fit-content" loading={upload.isPending}>
              {t(($) => $.contactImports.upload)}
            </Button>
          </Stack>
          <form.AppForm>
            <form.LeaveGuard message={t(($) => $.leave.message)} pending={upload.isPending} />
          </form.AppForm>
        </SaveForm>
      ) : (
        <MissingPermission />
      )}
    </Stack>
  )
}
