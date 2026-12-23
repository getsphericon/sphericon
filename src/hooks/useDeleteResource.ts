import type { ReactNode } from 'react'

import { useConfirmation } from './useConfirmation.tsx'

interface DeleteResourceOptions {
  remove: (id: string) => void
  title: ReactNode
  consequence: ReactNode
  confirmLabel?: ReactNode
}

// Confirm the resource removal. The dialog names the resource; passing `typedName` asks to type it
// too, the additional confirmation, which shows the name itself.
export function useDeleteResource({
  remove,
  title,
  consequence,
  confirmLabel,
}: DeleteResourceOptions) {
  const confirmDelete = useConfirmation()

  return (id: string, record: { name: ReactNode } | { typedName: string }) =>
    confirmDelete({
      title,
      description: consequence,
      confirmLabel,
      ...record,
      onConfirm: () => remove(id),
    })
}
