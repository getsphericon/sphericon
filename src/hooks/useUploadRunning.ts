import { useIsMutating } from '@tanstack/react-query'

// useUploadRunning is whether a picture put into a message is still uploading. BlockNote holds the
// picture's block with no address until the upload answers, so a message written meanwhile would
// store an empty picture: the page of a message editor disables its Save and Send (and the dialog
// that holds one, its Done) while this is true. It reads the mutations in flight by their meta
// (useUploadImage sets it), so another page's writes are never held.
export function useUploadRunning(): boolean {
  return useIsMutating({ predicate: (mutation) => mutation.meta?.messagePicture === true }) > 0
}
