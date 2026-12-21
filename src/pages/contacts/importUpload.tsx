import { Button, Stack, Text } from '@mantine/core'
import { IconFileTypeCsv } from '@tabler/icons-react'
import { useMutation } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { ApiErrorAlert } from '../../components/ApiErrorAlert.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { chosen } from '../../forms/chosen.ts'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { siteContactImportsUploadMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import { zSiteContactImportsUploadBody } from '../../generated/site/zod.gen.ts'
import { Route as importPageRoute } from '../../routes/workspaces/$workspaceId/contacts/imports/$importId.tsx'
import { Route as importRoute } from '../../routes/workspaces/$workspaceId/contacts/imports/new.tsx'

// The upload's form (ADR 0203): its body is the file whole, which the form holds as its one field.
const uploadSchema = z.object({ file: chosen(zSiteContactImportsUploadBody) })
type UploadValues = z.input<typeof uploadSchema>

// The first step of a CSV import (ADR 0138): the Member picks a file, which is uploaded whole and
// read by the server; a file it refuses says why.
export function ContactImportUploadPage() {
  const { t } = useTranslation()
  const { workspaceId } = importRoute.useParams()
  const navigate = useNavigate()
  return (
    <Stack maw={640}>
      <PageHeader title={t(($) => $.contactImports.uploadTitle)} />
      <ContactImportUpload
        workspaceId={workspaceId}
        onUploaded={(importId) =>
          void navigate({ to: importPageRoute.to, params: { workspaceId, importId } })
        }
      />
    </Stack>
  )
}

export function ContactImportUpload({
  workspaceId,
  onUploaded,
}: {
  workspaceId: string
  onUploaded: (importId: string) => void
}) {
  const { t } = useTranslation()
  const start: UploadValues = { file: null }
  const form = useAppForm({
    defaultValues: start,
    validators: {
      onDynamic: uploadSchema,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, send(value.file)),
    },
  })
  const upload = useMutation({
    ...siteContactImportsUploadMutation(),
    onSuccess: (imp) => onUploaded(imp.id),
  })
  async function send(file: UploadValues['file']) {
    if (file !== null) {
      await upload.mutateAsync({ path: { workspaceId }, body: file })
    }
  }

  // A refusal of the file names no field (the body is the file): it shows above the button.
  return (
    <SaveForm form={form} pending={upload.isPending}>
      <Stack>
        <Text c="dimmed">{t(($) => $.contactImports.uploadDescription)}</Text>
        <form.AppField name="file">
          {(f) => (
            <f.FileField
              label={t(($) => $.contactImports.file)}
              description={t(($) => $.contactImports.fileHint)}
              accept=".csv,text/csv"
              leftSection={<IconFileTypeCsv size={16} />}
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
    </SaveForm>
  )
}
