import type { StaffWorkspacesListParams } from '../generated/staffee-orval/models.ts'
import { getStaffWorkspacesListQueryOptions } from '../generated/staffee-orval/staffmember-workspaces/staffmember-workspaces.ts'

export function staffWorkspacesListQuery(search: {
  page: number
  search?: string | undefined
  review?: StaffWorkspacesListParams['review']
}) {
  return getStaffWorkspacesListQueryOptions({
    page: search.page,
    pageSize: 25,
    ...(search.search && { search: search.search }),
    ...(search.review && { review: search.review }),
  })
}
