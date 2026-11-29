import { Modal } from '@mantine/core'
import { useQueryClient } from '@tanstack/react-query'
import type { QueryKey } from '@tanstack/react-query'
import { useState } from 'react'
import type { ReactNode } from 'react'

// useReviewModal asks a move to be confirmed with the review of what it arms (ADR 0132): a
// Broadcast's Schedule or Send now, an Automation's or a Rule's Publish. `open(request)` first drops
// what an earlier confirmation read (`reads`: the review, and any other read it shows), so every
// confirmation reads it afresh: a suspense read keeps its data fresh for a while, and someone may
// have written since. The content is
// rendered for the request only while the modal is open, and gets the callback that closes it.
// `modal` is placed once in the page, outside the row of buttons and menus.
export function useReviewModal<T>(
  title: string,
  reads: (request: T) => QueryKey[],
  content: (request: T, close: () => void) => ReactNode,
) {
  const queryClient = useQueryClient()
  const [pending, setPending] = useState<{ request: T } | null>(null)
  const close = () => setPending(null)
  const open = (request: T) => {
    for (const queryKey of reads(request)) {
      queryClient.removeQueries({ queryKey })
    }
    setPending({ request })
  }
  const modal = (
    <Modal opened={pending !== null} onClose={close} title={title}>
      {pending !== null && content(pending.request, close)}
    </Modal>
  )
  return { open, modal }
}
