import type { UseMutationOptions } from '@tanstack/react-query'
import type { ReactNode } from 'react'

import { useConfirmation } from './useConfirmation.tsx'
import { useResourceMutation } from './useResourceMutation.ts'
import type { ResourceMutationOptions } from './useResourceMutation.ts'

interface DeleteVariables<TPath> {
  path: TPath
}

interface DeleteResourceOptions<TPath, TData, TError, TCtx> extends ResourceMutationOptions<
  TData,
  TError,
  DeleteVariables<TPath>,
  TCtx
> {
  // The generated delete mutation, called with { path: pathOf(id) }.
  mutation: UseMutationOptions<TData, TError, DeleteVariables<TPath>, TCtx>
  // The path of the resource with the id: the id sits in it under the resource's own name
  // (`tagId`, `webhookId`).
  pathOf: (id: string) => TPath
  // What the deletion does and what to do first, in the resource's own words: no default.
  consequence: ReactNode
  // The confirmation's title and button, for a removal not worded as a deletion (a revoke, a lift).
  title?: ReactNode
  confirmLabel?: ReactNode
}

// Confirm, delete by id, refresh the list and toast: the delete action every resource list
// repeats. Returns the handler a row's delete button calls; passing the resource's name as the
// second argument asks for the additional (typed) confirmation.
export function useDeleteResource<TPath, TData, TError, TCtx>({
  pathOf,
  consequence,
  title,
  confirmLabel,
  ...mutationOptions
}: DeleteResourceOptions<TPath, TData, TError, TCtx>) {
  const confirmDelete = useConfirmation()
  const deletion = useResourceMutation(mutationOptions)

  return (id: string, typedName?: string) =>
    confirmDelete({
      title,
      description: consequence,
      confirmLabel,
      typedName,
      onConfirm: () => deletion.mutate({ path: pathOf(id) }),
    })
}
