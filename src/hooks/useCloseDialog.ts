import { useNavigate } from '@tanstack/react-router'
import { omit } from 'es-toolkit'

import type { FileRouteTypes } from '#edition/routeTree.gen.ts'

// Closes a dialog with an address of its own (ADR 0348): it goes to the path of the list under it,
// its search and page kept, past the form's leave guard, as closing a dialog drops what was typed
// without asking. A dialog closed by its own write passes `replace`, so Back does not return to the
// sent form. `ownSearch` is the search params of the dialog itself, which the list's address does not
// keep. The page under the dialog stays where it was scrolled.
export function useCloseDialog(list: FileRouteTypes['to'], ownSearch: string[] = []) {
  const navigate = useNavigate()
  return ({ replace = false }: { replace?: boolean } = {}) =>
    void navigate({
      to: list,
      params: true,
      search: (current: Record<string, unknown>) => omit(current, ownSearch),
      replace,
      ignoreBlocker: true,
      resetScroll: false,
    })
}
