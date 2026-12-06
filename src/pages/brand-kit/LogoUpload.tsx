import { Button, FileButton } from '@mantine/core'
import { IconUpload } from '@tabler/icons-react'
import { useRef } from 'react'
import { useTranslation } from 'react-i18next'

import { siteImagesUploadMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'

// The types the image library takes; the server reads the type from the bytes and refuses others.
const PICTURES = 'image/png,image/jpeg,image/gif'

// LogoUpload puts a picture from the Member's computer into the Workspace's image library (ADR
// 0078) and hands its public address to the logo's field, which stays an address. A refused file
// says why in a toast and hands nothing over.
export function LogoUpload({
  workspaceId,
  onUploaded,
}: {
  workspaceId: string
  onUploaded: (url: string) => void
}) {
  const { t } = useTranslation()
  // The picker forgets the file once it is sent, so the same file can be picked again.
  const resetRef = useRef<() => void>(null)
  const upload = useResourceMutation({
    mutation: siteImagesUploadMutation(),
    errorTitle: t(($) => $.brandKit.logoUploadErrorTitle),
    onDone: (image) => onUploaded(image.url),
  })

  return (
    <FileButton
      resetRef={resetRef}
      accept={PICTURES}
      onChange={(file) => {
        if (file !== null) {
          upload.mutate({ path: { workspaceId }, body: file })
          resetRef.current?.()
        }
      }}
    >
      {(props) => (
        <Button
          {...props}
          variant="default"
          leftSection={<IconUpload size={16} />}
          loading={upload.isPending}
        >
          {t(($) => $.brandKit.logoUpload)}
        </Button>
      )}
    </FileButton>
  )
}
