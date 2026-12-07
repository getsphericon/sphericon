import {
  siteAutomationsListOptions,
  siteBroadcastsListOptions,
  siteCapturedMessagesListOptions,
  siteContactsListOptions,
  siteEnrollmentsListOptions,
  siteRuleFiringsListOptions,
  siteRulesListOptions,
  siteSegmentsListOptions,
  siteSkippedEntriesListOptions,
  siteTagsListOptions,
  siteTemplatesListOptions,
  siteTransactionalEmailsListOptions,
} from '../generated/site/@tanstack/react-query.gen.ts'
import type {
  ChannelState,
  SendingSourceKind,
  SiteAutomationsListData,
  SiteBroadcastsListData,
  SiteContactsFilterInput,
  SiteContactsListData,
  SiteTransactionalEmailsListData,
} from '../generated/site/types.gen.ts'
import { staffWorkspacesListOptions } from '../generated/staffee/@tanstack/react-query.gen.ts'
import type { StaffWorkspacesListData } from '../generated/staffee/types.gen.ts'

// The list queries of the paged lists, each built from its route's search: the route's loader
// loads it (`loaderDeps` is the search), and the page reads the same query with useSuspenseQuery,
// so the router keeps the page on screen until the list of a new search is in.

type Query<TData extends { query?: object }> = NonNullable<TData['query']>

// The search's filters, each absent or undefined when it is not picked.
type Filters<T> = { [K in keyof T]?: T[K] | undefined }

interface Paged {
  page: number
}

interface TextSearch extends Paged {
  search?: string | undefined
}

interface Archivable extends Paged {
  archived: boolean
}

const paging = (search: Paged, pageSize = 10) => ({ page: search.page, pageSize })

export const automationsListQuery = (
  workspaceId: string,
  search: Archivable &
    Filters<Pick<Query<SiteAutomationsListData>, 'name' | 'state' | 'sort' | 'direction'>>,
) =>
  siteAutomationsListOptions({
    path: { workspaceId },
    query: {
      ...paging(search),
      archived: search.archived,
      ...(search.name && { name: search.name }),
      ...(search.state && { state: search.state }),
      ...(search.sort && { sort: search.sort }),
      ...(search.direction && { direction: search.direction }),
    },
  })

export const broadcastsListQuery = (
  workspaceId: string,
  search: Archivable &
    Filters<Pick<Query<SiteBroadcastsListData>, 'name' | 'channel'>> & {
      status?: NonNullable<Query<SiteBroadcastsListData>['status']>[number] | undefined
    },
) =>
  siteBroadcastsListOptions({
    path: { workspaceId },
    query: {
      ...paging(search),
      archived: search.archived,
      ...(search.name && { name: search.name }),
      ...(search.channel && { channel: search.channel }),
      ...(search.status && { status: [search.status] }),
    },
  })

export const capturedMessagesListQuery = (workspaceId: string, search: TextSearch) =>
  siteCapturedMessagesListOptions({
    path: { workspaceId },
    query: { ...paging(search, 20), ...(search.search && { search: search.search }) },
  })

// The Contacts list's search: its text, Tag and country filters, the Channel states per Channel
// (any of them) and the Sending source an email address opted out of with its Automation.
type ContactsSearch = Filters<Pick<Query<SiteContactsListData>, 'email' | 'tag' | 'country'>> & {
  emailState?: ChannelState[] | undefined
  smsState?: ChannelState[] | undefined
  telegramState?: ChannelState[] | undefined
  emailOptedOutOf?: SendingSourceKind | undefined
  emailOptedOutOfAutomationId?: string | undefined
}

export const contactsListQuery = (workspaceId: string, search: Paged & ContactsSearch) =>
  siteContactsListOptions({
    path: { workspaceId },
    query: {
      ...paging(search),
      ...(search.email && { email: search.email }),
      ...(search.tag && { tag: search.tag }),
      ...(search.country && { country: search.country }),
      ...(search.emailState && { emailState: search.emailState }),
      ...(search.smsState && { smsState: search.smsState }),
      ...(search.telegramState && { telegramState: search.telegramState }),
      ...(search.emailOptedOutOf && { emailOptedOutOf: search.emailOptedOutOf }),
      ...(search.emailOptedOutOfAutomationId && {
        emailOptedOutOfAutomationId: search.emailOptedOutOfAutomationId,
      }),
    },
  })

// The Contacts list's filter as the CSV export of the filtered list carries it: the same Contacts
// as the list query of the search.
export const contactsExportFilter = (search: ContactsSearch): SiteContactsFilterInput => ({
  ...(search.email && { email: search.email }),
  ...(search.tag && { tag: search.tag }),
  ...(search.country && { country: search.country }),
  ...(search.emailState && { emailState: search.emailState }),
  ...(search.smsState && { smsState: search.smsState }),
  ...(search.telegramState && { telegramState: search.telegramState }),
  ...(search.emailOptedOutOf && {
    emailOptedOutOf: {
      kind: search.emailOptedOutOf,
      ...(search.emailOptedOutOfAutomationId && {
        automationId: search.emailOptedOutOfAutomationId,
      }),
    },
  }),
})

export const enrollmentsListQuery = (workspaceId: string, automationId: string, search: Paged) =>
  siteEnrollmentsListOptions({ path: { workspaceId, automationId }, query: paging(search) })

export const ruleFiringsListQuery = (workspaceId: string, ruleId: string, search: Paged) =>
  siteRuleFiringsListOptions({ path: { workspaceId, ruleId }, query: paging(search) })

export const rulesListQuery = (workspaceId: string, search: TextSearch) =>
  siteRulesListOptions({
    path: { workspaceId },
    query: { ...paging(search), ...(search.search && { search: search.search }) },
  })

export const segmentsListQuery = (workspaceId: string, search: Archivable & TextSearch) =>
  siteSegmentsListOptions({
    path: { workspaceId },
    query: {
      ...paging(search),
      ...(search.search && { search: search.search }),
      archived: search.archived,
    },
  })

export const skippedEntriesListQuery = (
  workspaceId: string,
  automationId: string,
  search: Paged & { contactId?: string | undefined },
) =>
  siteSkippedEntriesListOptions({
    path: { workspaceId, automationId },
    query: { ...paging(search), ...(search.contactId && { contactId: search.contactId }) },
  })

export const tagsListQuery = (workspaceId: string, search: TextSearch) =>
  siteTagsListOptions({
    path: { workspaceId },
    query: { ...paging(search), ...(search.search && { search: search.search }) },
  })

export const templatesListQuery = (workspaceId: string, search: TextSearch) =>
  siteTemplatesListOptions({
    path: { workspaceId },
    query: { ...paging(search), ...(search.search && { search: search.search }) },
  })

export const transactionalEmailsListQuery = (
  workspaceId: string,
  search: Paged & Filters<Pick<Query<SiteTransactionalEmailsListData>, 'destination' | 'status'>>,
) =>
  siteTransactionalEmailsListOptions({
    path: { workspaceId },
    query: {
      ...paging(search, 20),
      ...(search.destination && { destination: search.destination }),
      ...(search.status && { status: search.status }),
    },
  })

export const staffWorkspacesListQuery = (
  search: TextSearch & Filters<Pick<Query<StaffWorkspacesListData>, 'review'>>,
) =>
  staffWorkspacesListOptions({
    query: {
      ...paging(search, 25),
      ...(search.search && { search: search.search }),
      ...(search.review && { review: search.review }),
    },
  })
