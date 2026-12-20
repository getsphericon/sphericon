import {
  siteAutomationsListOptions,
  siteBroadcastsListOptions,
  siteCapturedMessagesListOptions,
  siteContactsListOptions,
  siteEnrollmentsListOptions,
  siteEventsListOptions,
  siteLiveEventsListOptions,
  siteOnsiteFormsListOptions,
  siteRuleFiringsListOptions,
  siteRulesListOptions,
  siteSegmentVersionsListOptions,
  siteSegmentsListOptions,
  siteSendingDomainsListOptions,
  siteSkippedEntriesListOptions,
  siteSuppressionsListOptions,
  siteTagsListOptions,
  siteTemplatesListOptions,
  siteTopicsListOptions,
  siteTransactionalEmailsListOptions,
  siteWebhooksListOptions,
} from '../generated/site/@tanstack/react-query.gen.ts'
import type {
  SiteAutomationsListData,
  SiteBroadcastsListData,
  SiteContactsListData,
  SiteEventsListData,
  SiteLiveEventsListData,
  SiteRuleFiringsListData,
  SiteRulesListData,
  SiteTemplatesListData,
  SiteTransactionalEmailsListData,
} from '../generated/site/types.gen.ts'
import { zSiteTagsListQuery } from '../generated/site/zod.gen.ts'
import { staffWorkspacesListOptions } from '../generated/staffee/@tanstack/react-query.gen.ts'
import type { StaffWorkspacesListData } from '../generated/staffee/types.gen.ts'
import { maxPageSize } from './bounds.ts'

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
  archived?: true | undefined
}

const paging = (search: Paged, pageSize = 10) => ({ page: search.page, pageSize })

// The search text of a list, left out of its query while there is none.
const searched = (search: Pick<TextSearch, 'search'>) =>
  search.search ? { search: search.search } : {}

export const automationsListQuery = (
  workspaceId: string,
  search: Archivable &
    Filters<Pick<Query<SiteAutomationsListData>, 'search' | 'state' | 'sort' | 'direction'>>,
) =>
  siteAutomationsListOptions({
    path: { workspaceId },
    query: {
      ...paging(search),
      ...(search.archived && { archived: true }),
      ...searched(search),
      ...(search.state && { state: search.state }),
      ...(search.sort && { sort: search.sort }),
      ...(search.direction && { direction: search.direction }),
    },
  })

export const broadcastsListQuery = (
  workspaceId: string,
  search: Archivable &
    Filters<Pick<Query<SiteBroadcastsListData>, 'search' | 'channel' | 'sendState'>>,
) =>
  siteBroadcastsListOptions({
    path: { workspaceId },
    query: {
      ...paging(search),
      ...(search.archived && { archived: true }),
      ...searched(search),
      ...(search.channel && { channel: search.channel }),
      ...(search.sendState && { sendState: search.sendState }),
    },
  })

// The versions of a Segment (ADR 0316), newest first.
export const segmentVersionsListQuery = (workspaceId: string, segmentId: string, page: number) =>
  siteSegmentVersionsListOptions({
    path: { workspaceId, segmentId },
    query: paging({ page }),
  })

export const capturedMessagesListQuery = (workspaceId: string, search: TextSearch) =>
  siteCapturedMessagesListOptions({
    path: { workspaceId },
    query: { ...paging(search, 20), ...searched(search) },
  })

// The Contacts list's search: its text search and its columns' filters, named as the list's query
// names them.
export type ContactsSearch = Filters<
  Pick<
    Query<SiteContactsListData>,
    'search' | 'tags' | 'country' | 'emailState' | 'smsState' | 'telegramState' | 'leftTopic'
  >
>

// The query of the search's filters: the list and the CSV export of the filtered list take the
// same parameters, so the file holds the Contacts the list shows.
export const contactsFilterQuery = (search: ContactsSearch) => ({
  ...searched(search),
  ...(search.tags && { tags: search.tags }),
  ...(search.country && { country: search.country }),
  ...(search.emailState && { emailState: search.emailState }),
  ...(search.smsState && { smsState: search.smsState }),
  ...(search.telegramState && { telegramState: search.telegramState }),
  ...(search.leftTopic && { leftTopic: search.leftTopic }),
})

export const contactsListQuery = (workspaceId: string, search: Paged & ContactsSearch) =>
  siteContactsListOptions({
    path: { workspaceId },
    query: { ...paging(search), ...contactsFilterQuery(search) },
  })

export const enrollmentsListQuery = (
  workspaceId: string,
  automationId: string,
  search: TextSearch,
) =>
  siteEnrollmentsListOptions({
    path: { workspaceId, automationId },
    query: { ...paging(search), ...searched(search) },
  })

// The Enrollments an HTTP step failed, with the reason each recorded: a drawer of the Automation's
// editor lists them, and the first page's total is the count on its button.
export const failedEnrollmentsListQuery = (
  workspaceId: string,
  automationId: string,
  search: TextSearch,
) =>
  siteEnrollmentsListOptions({
    path: { workspaceId, automationId },
    query: {
      ...paging(search),
      progressState: 'failed',
      withFailure: true,
      ...searched(search),
    },
  })

// How many Enrollments of the Automation are active: the total of a page of one, which the
// confirmation of its Deactivate names (ADR 0212).
export const activeEnrollmentsCountQuery = (workspaceId: string, automationId: string) =>
  siteEnrollmentsListOptions({
    path: { workspaceId, automationId },
    query: { page: 1, pageSize: 1, progressState: 'active' },
  })

export const ruleFiringsListQuery = (
  workspaceId: string,
  ruleId: string,
  search: Paged & Filters<Pick<Query<SiteRuleFiringsListData>, 'action' | 'search'>>,
) =>
  siteRuleFiringsListOptions({
    path: { workspaceId, ruleId },
    query: {
      ...paging(search),
      ...(search.action && { action: search.action }),
      ...searched(search),
    },
  })

export const rulesListQuery = (
  workspaceId: string,
  search: Paged &
    Filters<Pick<Query<SiteRulesListData>, 'search' | 'state' | 'sort' | 'direction'>>,
) =>
  siteRulesListOptions({
    path: { workspaceId },
    query: {
      ...paging(search),
      ...searched(search),
      ...(search.state && { state: search.state }),
      ...(search.sort && { sort: search.sort }),
      ...(search.direction && { direction: search.direction }),
    },
  })

export const segmentsListQuery = (workspaceId: string, search: Archivable & TextSearch) =>
  siteSegmentsListOptions({
    path: { workspaceId },
    query: {
      ...paging(search),
      ...searched(search),
      ...(search.archived && { archived: true }),
    },
  })

export const topicsListQuery = (workspaceId: string, search: Archivable & TextSearch) =>
  siteTopicsListOptions({
    path: { workspaceId },
    query: {
      ...paging(search),
      ...searched(search),
      ...(search.archived && { archived: true }),
    },
  })

export const sendingDomainsListQuery = (workspaceId: string, search: TextSearch) =>
  siteSendingDomainsListOptions({
    path: { workspaceId },
    query: { ...paging(search), ...searched(search) },
  })

export const skippedEntriesListQuery = (
  workspaceId: string,
  automationId: string,
  search: Paged & { search?: string | undefined },
) =>
  siteSkippedEntriesListOptions({
    path: { workspaceId, automationId },
    // The grid's text search is the id of the one contact the list keeps.
    query: { ...paging(search), ...(search.search && { contactId: search.search }) },
  })

// The list grows by itself (bounces, complaints), so it pages on the server.
export const suppressionsListQuery = (
  workspaceId: string,
  search: TextSearch & { lifted?: true | undefined },
) =>
  siteSuppressionsListOptions({
    path: { workspaceId },
    query: {
      ...paging(search, 20),
      ...(search.lifted && { lifted: true }),
      ...searched(search),
    },
  })

export const tagsListQuery = (workspaceId: string, search: TextSearch) =>
  siteTagsListOptions({
    path: { workspaceId },
    query: { ...paging(search), ...searched(search) },
  })

// The Workspace's Tags as the Contact form, the tags filter and the Condition builder offer them:
// the first page of the most the contract holds, one query for all three, so they are read and
// cached once.
export const tagSuggestionsQuery = (workspaceId: string) =>
  siteTagsListOptions({
    path: { workspaceId },
    query: { pageSize: maxPageSize(zSiteTagsListQuery) },
  })

export const templatesListQuery = (
  workspaceId: string,
  search: TextSearch & Filters<Pick<Query<SiteTemplatesListData>, 'purpose'>>,
) =>
  siteTemplatesListOptions({
    path: { workspaceId },
    query: {
      ...paging(search),
      ...searched(search),
      ...(search.purpose && { purpose: search.purpose }),
    },
  })

export const transactionalEmailsListQuery = (
  workspaceId: string,
  search: Paged & Filters<Pick<Query<SiteTransactionalEmailsListData>, 'search' | 'deliveryState'>>,
) =>
  siteTransactionalEmailsListOptions({
    path: { workspaceId },
    query: {
      ...paging(search, 20),
      ...searched(search),
      ...(search.deliveryState && { deliveryState: search.deliveryState }),
    },
  })

export const webhooksListQuery = (workspaceId: string, search: TextSearch) =>
  siteWebhooksListOptions({
    path: { workspaceId },
    query: { ...paging(search), ...searched(search) },
  })

export const staffWorkspacesListQuery = (
  search: TextSearch & Filters<Pick<Query<StaffWorkspacesListData>, 'review'>>,
) =>
  staffWorkspacesListOptions({
    query: {
      ...paging(search, 25),
      ...searched(search),
      ...(search.review && { review: search.review }),
    },
  })

// The activity feed of the Workspace: the action, Broadcast and Automation it is filtered by, in the
// route's search. Live mode refetches it (a caller adds `refetchInterval`).
export const eventsListQuery = (
  workspaceId: string,
  search: Paged &
    Filters<Pick<Query<SiteEventsListData>, 'action' | 'broadcastId' | 'automationId'>>,
) =>
  siteEventsListOptions({
    path: { workspaceId },
    query: {
      ...paging(search, 25),
      ...(search.action && { action: search.action }),
      ...(search.broadcastId && { broadcastId: search.broadcastId }),
      ...(search.automationId && { automationId: search.automationId }),
    },
  })

// The events of one Contact, the machine ones (ADR 0053) only when the switch asks for them.
export const contactEventsListQuery = (
  workspaceId: string,
  contactId: string,
  search: Paged & { machine: boolean },
) =>
  siteEventsListOptions({
    path: { workspaceId },
    query: { ...paging(search), contactId, includeMachine: search.machine },
  })

// The tracking attempts of the live events view, in the server's page size.
export const liveEventsListQuery = (
  workspaceId: string,
  search: Paged &
    Filters<
      Pick<
        Query<SiteLiveEventsListData>,
        'action' | 'identifier' | 'source' | 'inputId' | 'outcome' | 'call'
      >
    >,
) =>
  siteLiveEventsListOptions({
    path: { workspaceId },
    query: {
      page: search.page,
      ...(search.action && { action: search.action }),
      ...(search.identifier && { identifier: search.identifier }),
      ...(search.source && { source: search.source }),
      ...(search.inputId && { inputId: search.inputId }),
      ...(search.outcome && { outcome: search.outcome }),
      ...(search.call && { call: search.call }),
    },
  })

export const onsiteFormsListQuery = (workspaceId: string, search: Archivable & TextSearch) =>
  siteOnsiteFormsListOptions({
    path: { workspaceId },
    query: {
      ...paging(search),
      ...(search.archived && { archived: true }),
      ...searched(search),
    },
  })
