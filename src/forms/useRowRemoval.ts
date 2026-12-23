import { useRef } from 'react'
import type { RefCallback, RefObject } from 'react'

// What a list's rows are removed through: its TanStack Form array field (`mode="array"`).
interface RowList {
  state: { value: readonly unknown[] }
  removeValue: (row: number) => void
}

interface RowRemoval {
  // The list's Add button, which takes the focus once no row is left.
  addRef: RefObject<HTMLButtonElement | null>
  // The props of the Remove button of a row.
  removeProps: (
    list: RowList,
    row: number,
  ) => { ref: RefCallback<HTMLButtonElement>; onClick: () => void }
}

// The removal of a row of a form's list, which keeps the focus in the list (WCAG 2.4.3, Focus Order;
// docs/standards/ui.md, "Forms and validation"). Rows are keyed by their place, so removing one takes
// the last row's buttons off the page: when the pressed Remove is that row's, the focus would fall to
// the page's body and a keyboard user would start again from the top. The focus moves first, to the
// Remove of the row that is then last, or to Add when none is left. Any other Remove stays on the page
// and keeps the focus itself.
export function useRowRemoval(): RowRemoval {
  const addRef = useRef<HTMLButtonElement>(null)
  const removes = useRef(new Map<number, HTMLButtonElement>())
  return {
    addRef,
    removeProps: (list, row) => ({
      ref: (button) => {
        if (button === null) {
          removes.current.delete(row)
        } else {
          removes.current.set(row, button)
        }
      },
      onClick: () => {
        if (row === list.state.value.length - 1) {
          const next = removes.current.get(row - 1) ?? addRef.current
          next?.focus()
        }
        list.removeValue(row)
      },
    }),
  }
}
