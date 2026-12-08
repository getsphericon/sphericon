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
  Title,
  UnstyledButton,
} from '@mantine/core'
import { getHotkeyHandler, useDisclosure } from '@mantine/hooks'
import { useSuspenseQuery } from '@tanstack/react-query'
import { startTransition, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { submitForm } from '../forms/submitForm.ts'
import { useAppForm } from '../forms/useAppForm.ts'
import { siteImagesListOptions } from '../generated/site/@tanstack/react-query.gen.ts'
import { Route as workspaceRoute } from '../routes/workspaces/$workspaceId/route.tsx'
import { formatDate } from '../utils/datetime.ts'
import { isPictureAddress, PICTURE_FILES } from '../utils/pictures.ts'
import type { PictureUploads, UploadImage } from '../utils/pictures.ts'
import { QueryBoundary } from './QueryBoundary.tsx'
import { BlockSkeleton } from './Skeletons.tsx'

// How many earlier uploads one page of the dialog shows.
const PAGE_SIZE = 12

// InsertImage is "Insert image" beside the merge tags: a dialog with three ways to put a picture in
// the message. The Workspace's earlier uploads (its image library, newest first) to reuse one, and a
// picture hosted elsewhere by its URL, each handing onInsert the picture's address; and "Upload new",
// the file picker, which hands the file to the upload, or says why there is none. The library has no
// screen of its own (ADR 0078).
export function InsertImage({
  disabled,
  uploads,
  onInsert,
}: {
  disabled: boolean
  // Puts a picked file in the message and the library; it shows the picture while it uploads and
  // reports its own failure.
  uploads: PictureUploads
  onInsert: (src: string) => void
}) {
  const { t } = useTranslation()
  const [opened, { open, close }] = useDisclosure(false)
  const insert = (src: string) => {
    onInsert(src)
    close()
  }

  return (
    <>
      <Button variant="default" size="xs" disabled={disabled} onClick={open}>
        {t(($) => $.insertImage.open)}
      </Button>
      <Modal opened={opened} onClose={close} title={t(($) => $.insertImage.title)}>
        <Stack>
          {'upload' in uploads ? (
            <UploadNew upload={uploads.upload} onPicked={close} />
          ) : (
            <Text size="sm" c="dimmed">
              {uploads.off}
            </Text>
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

// UploadNew opens the file picker and hands the file picked to upload, which shows it in the
// message at once, so the dialog closes. The picker is emptied after each pick, so the same file can
// be picked again after a failed upload.
function UploadNew({ upload, onPicked }: { upload: UploadImage; onPicked: () => void }) {
  const { t } = useTranslation()
  const reset = useRef<() => void>(null)

  return (
    <FileButton
      onChange={(file) => {
        if (file === null) {
          return
        }
        reset.current?.()
        onPicked()
        // A refusal is told to the Member by upload, which takes the picture out.
        upload(file).catch(() => undefined)
      }}
      accept={PICTURE_FILES}
      resetRef={reset}
    >
      {(props) => (
        <Button {...props} variant="default">
          {t(($) => $.insertImage.upload)}
        </Button>
      )}
    </FileButton>
  )
}

// ByUrl inserts a picture hosted elsewhere by its http or https address. It is a form with no
// `<form>` of its own: the dialog belongs to the message's editor, which is inside the page's form,
// and a form inside another is not valid HTML (in the app the dialog is in a portal, which still
// passes a submit on to the page's form). Its button and Enter in its field submit it.
function ByUrl({ onInsert }: { onInsert: (src: string) => void }) {
  const { t } = useTranslation()
  const schema = z.object({
    url: z.string().refine(isPictureAddress, { error: t(($) => $.insertImage.urlInvalid) }),
  })
  const form = useAppForm({
    defaultValues: { url: '' },
    validators: { onChange: schema },
    onSubmit: ({ value }) => onInsert(value.url.trim()),
  })
  const submit = () => void submitForm(form)

  return (
    <Stack gap="xs">
      <form.AppField name="url">
        {(field) => (
          <field.TextField
            label={t(($) => $.insertImage.urlLabel)}
            description={t(($) => $.insertImage.urlHint)}
            onKeyDown={getHotkeyHandler([['Enter', submit]])}
          />
        )}
      </form.AppField>
      <Group justify="flex-end">
        <Button variant="default" onClick={submit}>
          {t(($) => $.insertImage.insert)}
        </Button>
      </Group>
    </Stack>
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
          aria-label={t(($) => $.insertImage.libraryPages)}
          size="sm"
          total={data.totalPages}
          value={page}
          onChange={(next) => startTransition(() => setPage(next))}
        />
      ) : null}
    </Stack>
  )
}
