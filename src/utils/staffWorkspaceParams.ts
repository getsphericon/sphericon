import type { StaffWorkspacesListParams } from '../generated/staffee-orval/models.ts'

export function staffWorkspaceParams(search: {
  page: number
  search?: string | undefined
  review?: StaffWorkspacesListParams['review']
}) {
  return {
    page: search.page,
    pageSize: 25,
    ...(search.search && { search: search.search }),
    ...(search.review && { review: search.review }),
  }
}
