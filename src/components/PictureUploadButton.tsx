import { Button, FileButton } from '@mantine/core'
import { IconUpload } from '@tabler/icons-react'
import { useRef } from 'react'

import { siteImagesUploadMutation } from '../generated/site/@tanstack/react-query.gen.ts'
import { useResourceMutation } from '../hooks/useResourceMutation.ts'
import { PICTURE_FILES } from '../utils/pictures.ts'

interface Props {
  workspaceId: string
  label: string
  // The toast's title when the library refuses the file.
  errorTitle: string
  onUploaded: (url: string) => void
}

// PictureUploadButton puts a picture from the Member's computer into the Workspace's image library
// (ADR 0078) and hands its public address to the field it fills, which stays an address: the
// Brand kit's logo. A refused file says why in a toast and hands nothing over. (A message's picture
// goes in through its editor, useUploadImage.)
export function PictureUploadButton({ workspaceId, label, errorTitle, onUploaded }: Props) {
  // The picker forgets the file once it is sent, so the same file can be picked again.
  const resetRef = useRef<() => void>(null)
  const upload = useResourceMutation({
    mutation: siteImagesUploadMutation(),
    errorTitle,
    onDone: (image) => onUploaded(image.url),
  })

  return (
    <FileButton
      resetRef={resetRef}
      accept={PICTURE_FILES}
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
          {label}
        </Button>
      )}
    </FileButton>
  )
}
