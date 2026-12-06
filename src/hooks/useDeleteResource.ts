import type { UseMutationOptions } from '@tanstack/react-query'
import type { ReactNode } from 'react'

import { useConfirmation } from './useConfirmation.tsx'
import { useResourceMutation } from './useResourceMutation.ts'
import type { ResourceMutationOptions } from './useResourceMutation.ts'

interface DeleteVariables {
  path: { workspaceId: string; id: string }
}

interface DeleteResourceOptions<TData, TError, TCtx> extends ResourceMutationOptions<
  TData,
  TError,
  DeleteVariables,
  TCtx
> {
  // The generated delete mutation, called with { path: { workspaceId, id } }.
  mutation: UseMutationOptions<TData, TError, DeleteVariables, TCtx>
  workspaceId: string
  // What the deletion does and what to do first, in the resource's own words: no default.
  consequence: ReactNode
  // The confirmation's title and button, for a removal not worded as a deletion (a revoke, a lift).
  title?: ReactNode
  confirmLabel?: ReactNode
  // A deletion is destructive, so its confirm button is red; a removal that loses nothing (a
  // Suppression's lift, undone by suppressing again) passes false.
  destructive?: boolean
}

// Confirm, delete by id, refresh the list and toast: the delete action every resource list
// repeats. Returns the handler a row's delete button calls; passing the resource's name as the
// second argument asks for the additional (typed) confirmation.
export function useDeleteResource<TData, TError, TCtx>({
  workspaceId,
  consequence,
  title,
  confirmLabel,
  destructive = true,
  ...mutationOptions
}: DeleteResourceOptions<TData, TError, TCtx>) {
  const confirmDelete = useConfirmation()
  const deletion = useResourceMutation(mutationOptions)

  return (id: string, typedName?: string) =>
    confirmDelete({
      title,
      description: consequence,
      confirmLabel,
      destructive,
      typedName,
      onConfirm: () => deletion.mutate({ path: { workspaceId, id } }),
    })
}
