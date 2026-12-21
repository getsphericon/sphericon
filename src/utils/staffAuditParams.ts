// The size of a page of an Audit log in the Staff console.
const PAGE_SIZE = 25

interface AuditSearch {
  page: number
  action?: string | undefined
}

// The query of one page of the Instance audit log or of a Workspace's: the page by number, and the
// action the log is narrowed to, left out while there is none.
export const staffAuditParams = (search: AuditSearch) => ({
  page: search.page,
  pageSize: PAGE_SIZE,
  ...(search.action && { action: search.action }),
})
