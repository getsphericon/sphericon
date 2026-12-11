import { Modal } from '@mantine/core'
import type { AnyFormApi } from '@tanstack/react-form'
import { useQueryClient } from '@tanstack/react-query'
import type { QueryExecuteOptions, QueryKey } from '@tanstack/react-query'
import type { ReactNode } from 'react'

import { useResourceMutation } from './useResourceMutation.ts'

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
// (useResourceMutation's `invalidate`), `reading` is its pending state for the button that asked,
// and its refusal is the `errorTitle` toast, or lands on the fields of `form` it names. The
// confirmation (`render`) is rendered for the request only while the modal is open, and gets the
// callback that closes it.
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
  form,
  render,
}: {
  title: string
  review: (request: T) => QueryExecuteOptions<TReview, TError, TReview, TReview, TKey>
  also?: (request: T, read: ReadAfresh) => Promise<unknown>
  errorTitle: string
  form?: AnyFormApi
  render: (request: T, revision: number, close: () => void) => ReactNode
}) {
  const queryClient = useQueryClient()
  const readAfresh: ReadAfresh = async (options) =>
    await queryClient.query({ ...options, staleTime: 0 })
  const read = useResourceMutation({
    mutation: {
      mutationFn: async (request: T) => {
        const [{ revision }] = await Promise.all([
          readAfresh(review(request)),
          also?.(request, readAfresh),
        ])
        return { request, revision }
      },
    },
    invalidate: false,
    errorTitle,
    ...(form && { form }),
  })
  const opened = read.isSuccess
  const close = read.reset
  const modal = (
    <Modal opened={opened} onClose={close} title={title}>
      {opened && render(read.data.request, read.data.revision, close)}
    </Modal>
  )
  return { open: read.mutate, reading: read.isPending, modal }
}
