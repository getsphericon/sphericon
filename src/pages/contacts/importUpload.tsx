import { Button, FileInput, Stack, Text } from '@mantine/core'
import { IconFileTypeCsv } from '@tabler/icons-react'
import { useMutation } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { ApiErrorAlert } from '../../components/ApiErrorAlert.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { siteContactImportsUploadMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import { Route as importRoute } from '../../routes/workspaces/$workspaceId/contacts/import.tsx'
import { Route as importPageRoute } from '../../routes/workspaces/$workspaceId/contacts/imports/$importId.tsx'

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
  // The file picked is the file input's own state, not a form's: it is uploaded whole as the body.
  const [file, setFile] = useState<File | null>(null)
  const upload = useMutation({
    ...siteContactImportsUploadMutation(),
  })

  return (
    <Stack>
      <Text c="dimmed">{t(($) => $.contactImports.uploadDescription)}</Text>
      <FileInput
        label={t(($) => $.contactImports.file)}
        description={t(($) => $.contactImports.fileHint)}
        accept=".csv,text/csv"
        leftSection={<IconFileTypeCsv size={16} />}
        value={file}
        onChange={setFile}
        clearable
      />
      {upload.isError ? (
        <ApiErrorAlert error={upload.error} title={t(($) => $.contactImports.uploadError)} />
      ) : null}
      <Button
        w="fit-content"
        disabled={file === null}
        loading={upload.isPending}
        onClick={() => {
          if (file !== null) {
            upload.mutate(
              { path: { workspaceId }, body: file },
              { onSuccess: (imp) => onUploaded(imp.id) },
            )
          }
        }}
      >
        {t(($) => $.contactImports.upload)}
      </Button>
    </Stack>
  )
}
