import {
  Button,
  EmptyState,
  FileButton,
  Group,
  Image,
  Modal,
  Pagination,
  Paper,
  SimpleGrid,
  Stack,
  Text,
  TextInput,
  Title,
  UnstyledButton,
} from '@mantine/core'
import { getHotkeyHandler, useDisclosure } from '@mantine/hooks'
import { useSuspenseQuery } from '@tanstack/react-query'
import { startTransition, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { siteImagesListOptions } from '../generated/site/@tanstack/react-query.gen.ts'
import { Route as workspaceRoute } from '../routes/workspaces/$workspaceId/route.tsx'
import { formatDate } from '../utils/datetime.ts'
import { QueryBoundary } from './QueryBoundary.tsx'
import { BlockSkeleton } from './Skeletons.tsx'

// Stores a picture in the Workspace's image library and answers its public address (VisualEditor's
// UploadImage, written out here so that the two modules do not import each other).
type Upload = (file: File) => Promise<{ url: string }>

// How many earlier uploads one page of the dialog shows.
const PAGE_SIZE = 12

// The schemes a picture's address may have: those the server render accepts for an image.
const PICTURE_SCHEMES = new Set(['http:', 'https:'])

// InsertImage is "Insert image" beside the merge tags: a dialog with three ways to put a picture in
// the message, each handing onInsert the picture's address. The Workspace's earlier uploads (its
// image library, newest first) to reuse one; "Upload new", the file picker, only with upload; and a
// picture hosted elsewhere by its URL. The library has no screen of its own (ADR 0078).
export function InsertImage({
  disabled,
  upload,
  uploadOff,
  onInsert,
}: {
  disabled: boolean
  // Stores a picked file in the library and answers its address; it reports its own failure.
  // Without it the dialog offers no upload.
  upload?: Upload | undefined
  // Why the dialog offers no upload, said where "Upload new" would be.
  uploadOff?: string | undefined
  onInsert: (src: string) => void
}) {
  const { t } = useTranslation()
  const [opened, { open, close }] = useDisclosure(false)
  // A picture still uploading is in no message yet, so no Save would wait for it: the dialog stays
  // open until it is in.
  const [uploading, setUploading] = useState(false)
  const insert = (src: string) => {
    onInsert(src)
    close()
  }

  return (
    <>
      <Button variant="default" size="xs" disabled={disabled} onClick={open}>
        {t(($) => $.insertImage.open)}
      </Button>
      <Modal
        opened={opened}
        onClose={close}
        title={t(($) => $.insertImage.title)}
        withCloseButton={!uploading}
        closeOnEscape={!uploading}
        closeOnClickOutside={!uploading}
      >
        <Stack>
          {upload === undefined ? (
            uploadOff !== undefined && (
              <Text size="sm" c="dimmed">
                {uploadOff}
              </Text>
            )
          ) : (
            <UploadNew
              upload={upload}
              uploading={uploading}
              setUploading={setUploading}
              onInsert={insert}
            />
          )}
          <ByUrl onInsert={insert} />
          <Stack gap="xs">
            <Title order={3} size="h5">
              {t(($) => $.insertImage.libraryTitle)}
            </Title>
            <QueryBoundary
              fallback={<BlockSkeleton />}
              errorTitle={t(($) => $.insertImage.libraryFailed)}
            >
              <Library onInsert={insert} />
            </QueryBoundary>
          </Stack>
        </Stack>
      </Modal>
    </>
  )
}

// UploadNew opens the file picker and inserts the picture once the library holds it. A failed
// upload is reported by upload itself, and the dialog stays open for another try, of the same file
// too: the picker is emptied after each pick.
function UploadNew({
  upload,
  uploading,
  setUploading,
  onInsert,
}: {
  upload: Upload
  uploading: boolean
  setUploading: (uploading: boolean) => void
  onInsert: (src: string) => void
}) {
  const { t } = useTranslation()
  const reset = useRef<() => void>(null)
  const pick = async (file: File | null) => {
    if (file === null) {
      return
    }
    reset.current?.()
    setUploading(true)
    // A refusal answers null: upload told the Member why.
    const url = await upload(file).then(
      (picture) => picture.url,
      () => null,
    )
    setUploading(false)
    if (url !== null) {
      onInsert(url)
    }
  }

  return (
    <FileButton
      onChange={(file) => void pick(file)}
      accept="image/png,image/jpeg,image/gif"
      resetRef={reset}
    >
      {(props) => (
        <Button {...props} variant="default" loading={uploading}>
          {t(($) => $.insertImage.upload)}
        </Button>
      )}
    </FileButton>
  )
}

// ByUrl inserts a picture hosted elsewhere by its http or https address.
function ByUrl({ onInsert }: { onInsert: (src: string) => void }) {
  const { t } = useTranslation()
  const [url, setUrl] = useState('')
  const [invalid, setInvalid] = useState(false)
  const insert = () => {
    const address = url.trim()
    if (!URL.canParse(address) || !PICTURE_SCHEMES.has(new URL(address).protocol)) {
      setInvalid(true)
      return
    }
    onInsert(address)
  }

  return (
    <Group gap="xs" align="flex-end">
      <TextInput
        flex={1}
        label={t(($) => $.insertImage.urlLabel)}
        description={t(($) => $.insertImage.urlHint)}
        placeholder="https://"
        value={url}
        error={invalid ? t(($) => $.insertImage.urlInvalid) : undefined}
        onChange={(event) => {
          setUrl(event.currentTarget.value)
          setInvalid(false)
        }}
        onKeyDown={(event) => getHotkeyHandler([['Enter', insert]])(event)}
      />
      <Button variant="default" onClick={insert}>
        {t(($) => $.insertImage.insert)}
      </Button>
    </Group>
  )
}

// Library is a page of the Workspace's earlier uploads, newest first, each a button that inserts it.
function Library({ onInsert }: { onInsert: (src: string) => void }) {
  const { t, i18n } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const [page, setPage] = useState(1)
  const { data } = useSuspenseQuery(
    siteImagesListOptions({ path: { workspaceId }, query: { page, pageSize: PAGE_SIZE } }),
  )

  if (data.totalItems === 0) {
    return (
      <EmptyState
        title={t(($) => $.insertImage.libraryEmpty)}
        description={t(($) => $.insertImage.libraryEmptyHint)}
      />
    )
  }
  return (
    <Stack gap="xs">
      <SimpleGrid cols={{ base: 2, xs: 4 }} spacing="xs">
        {data.items.map((image) => (
          <UnstyledButton
            key={image.id}
            aria-label={t(($) => $.insertImage.uploaded, {
              type: image.type.toUpperCase(),
              date: formatDate(image.createdAt, i18n.language),
            })}
            onClick={() => onInsert(image.url)}
          >
            <Paper withBorder p={4}>
              <Image src={image.url} alt="" h={96} fit="contain" />
            </Paper>
          </UnstyledButton>
        ))}
      </SimpleGrid>
      {data.totalPages > 1 ? (
        <Pagination
          size="sm"
          total={data.totalPages}
          value={page}
          onChange={(next) => startTransition(() => setPage(next))}
        />
      ) : null}
    </Stack>
  )
}
