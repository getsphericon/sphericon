import type { UseDataGridOptions } from '@mantine/data-grid'
import { functionalUpdate } from '@tanstack/react-table'
import type { PaginationState } from '@tanstack/react-table'

// serverPage is the grid's pagination over the server's page of the list: the page shown, the
// total, and the move to another page.
export function serverPage(
  { page, pageSize, totalItems }: { page: number; pageSize: number; totalItems: number },
  onPageChange: (page: number) => void,
): Pick<
  UseDataGridOptions<object>,
  'manualPagination' | 'pagination' | 'rowCount' | 'onPaginationChange'
> {
  const pagination: PaginationState = { pageIndex: page - 1, pageSize }
  return {
    manualPagination: true,
    pagination,
    rowCount: totalItems,
    onPaginationChange: (update) =>
      onPageChange(functionalUpdate(update, pagination).pageIndex + 1),
  }
}
