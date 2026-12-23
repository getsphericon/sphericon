import { Modal } from '@mantine/core'
import { useQueryClient, useMutation } from '@tanstack/react-query'
import type { QueryExecuteOptions, QueryKey } from '@tanstack/react-query'
import type { ReactNode } from 'react'

import { useMutationFeedback } from './useMutationFeedback.ts'

// A read for the confirmation, made afresh: a read stays fresh for a while (src/queryClient.ts),
// and someone may have written since.
type ReadAfresh = <TData, TError, TKey extends QueryKey>(
  options: QueryExecuteOptions<TData, TError, TData, TData, TKey>,
) => Promise<TData>

// useReviewModal asks a move to be confirmed with the review of what it arms (ADR 0132): a
// Broadcast's Schedule or Send now, an Automation's or a Rule's Publish. `open(request)` reads the
// request's review afresh, with any other read the confirmation shows (`also`, read alongside it),
// and opens the confirmation once they are in, rendered from the read's own result (the mutation's
// data, not a copy in state), with the revision the review was read on: the move
// names it (ADR 0205), so a draft changed since is refused. The read stores nothing
// (`meta.invalidates: false`), `reading` is its pending state for the button that asked,
// and its refusal is the `errorTitle` toast, unless `handleError` takes it first: the review refuses
// what the move would (ADR 0203), so a move whose refusals have a handler of their own hands it here
// too. The
// confirmation (`render`) receives the request, the exact review snapshot and the callback that
// closes it.
// `openAsync` is `open` for a form's submit, which awaits the read and places its refusal itself.
// `modal` is placed once in the page, outside the row of buttons and menus.
export function useReviewModal<
  T,
  TReview extends { revision: number },
  TError,
  TKey extends QueryKey,
>({
  title,
  review,
  also,
  errorTitle,
  handleError,
  render,
}: {
  title: string | ((snapshot: TReview) => string)
  review: (request: T) => QueryExecuteOptions<TReview, TError, TReview, TReview, TKey>
  also?: (request: T, read: ReadAfresh) => Promise<unknown>
  errorTitle: string
  handleError?: ((error: TError) => boolean) | undefined
  render: (request: T, review: TReview, close: () => void) => ReactNode
}) {
  const actionFeedback = useMutationFeedback()

  const queryClient = useQueryClient()
  const readAfresh: ReadAfresh = async (options) =>
    await queryClient.query({ ...options, staleTime: 0 })
  const read = useMutation({
    mutationFn: async (request: T) => {
      const [snapshot] = await Promise.all([
        readAfresh(review(request)),
        also?.(request, readAfresh),
      ])
      return { request, snapshot }
    },
    meta: { invalidates: false },
    onError: (error: TError) => {
      if (!handleError?.(error)) {
        actionFeedback.error(error, errorTitle)
      }
    },
  })
  const opened = read.isSuccess
  const close = read.reset
  const titleFromSnapshot =
    opened && typeof title === 'function' ? title(read.data.snapshot) : undefined
  const modal = (
    <Modal
      opened={opened}
      onClose={close}
      title={typeof title === 'string' ? title : titleFromSnapshot}
    >
      {opened && render(read.data.request, read.data.snapshot, close)}
    </Modal>
  )
  return { open: read.mutate, openAsync: read.mutateAsync, reading: read.isPending, modal }
}
