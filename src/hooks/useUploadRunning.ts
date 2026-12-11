import { useIsMutating } from '@tanstack/react-query'
import { useLocation } from '@tanstack/react-router'

// An editor is the page it is written on, so the page's path is its key: the upload of a picture
// carries it in its meta (useUploadMeta), and the page asks for the uploads that carry its own.
function useEditorKey(): string {
  return useLocation({ select: (location) => location.pathname })
}

// useUploadMeta is the meta of the upload of a picture put into the message this page edits
// (useUploadImage), which useUploadRunning reads.
export function useUploadMeta(): { messagePicture: string } {
  return { messagePicture: useEditorKey() }
}

// useUploadRunning is whether a picture put into the message this page edits is still uploading.
// BlockNote holds the picture's block with no address until the upload answers, so a message
// written meanwhile would store an empty picture: the page of a message editor disables its Save
// and Send (and the dialog that holds one, its Done) while this is true. It reads the mutations in
// flight by their meta, so the writes of another page, and the upload another editor left running,
// never hold it.
export function useUploadRunning(): boolean {
  const editor = useEditorKey()
  return useIsMutating({ predicate: (mutation) => mutation.meta?.messagePicture === editor }) > 0
}
