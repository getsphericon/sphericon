import type { StaffWorkspacesListParams } from './generated/staffee-orval/models.ts'

// The Staff console's Workspaces, narrowed to one review state.
export const staffWorkspacesListParams = (search: {
  page: number
  search?: string | undefined
  review?: StaffWorkspacesListParams['review'] | undefined
}): StaffWorkspacesListParams => ({
  page: search.page,
  pageSize: 25,
  ...(search.search && { search: search.search }),
  ...(search.review && { review: search.review }),
})
