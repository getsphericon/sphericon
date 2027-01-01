import { siteTagsListQueryPageSizeMax } from '../generated/site-orval/forms.ts'
import type {
  SiteAutomationsListParams,
  SiteBroadcastSeriesListOccurrencesParams,
  SiteBroadcastSeriesListParams,
  SiteBroadcastsListParams,
  SiteConnectionsListBusinessEventDeliveriesParams,
  SiteSegmentContactsListParams,
  SiteSegmentVersionsListParams,
  SiteCapturedMessagesListParams,
  SiteContactEnrollmentsListParams,
  SiteContactsListParams,
  SiteEnrollmentsListParams,
  SiteRuleFiringsListParams,
  SiteRulesListParams,
  SiteSegmentsListParams,
  SiteSendingDomainsListParams,
  SiteSkippedEntriesListParams,
  SiteOrganizationPeopleListParams,
  SiteSuppressionsListParams,
  SiteTagsListParams,
  SiteTemplatesListParams,
  SiteMessagesListParams,
  SiteWebhookAttemptsListParams,
  SiteWebhooksListParams,
  SiteEventsListParams,
  SiteLiveEventsListParams,
  SiteOnsiteFormsListParams,
} from '../generated/site-orval/models.ts'
import { auditQuery } from './auditFilter.ts'
import type { AuditFilter, OrganizationAuditFilter } from './auditFilter.ts'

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

// The Contacts list's search: its text search and its columns' filters, named as the list's query
// names them.
export type ContactsSearch = Filters<
  Pick<
    SiteContactsListParams,
    | 'search'
    | 'tags'
    | 'country'
    | 'channel'
    | 'channelState'
    | 'leftTopic'
    | 'createdAfter'
    | 'updatedAfter'
  >
>

// The query of the search's filters: the list and the CSV export of the filtered list take the
// same parameters, so the file holds the Contacts the list shows.
export const contactsFilterQuery = (search: ContactsSearch) => ({
  ...searched(search),
  ...(search.tags && { tags: search.tags }),
  ...(search.country && { country: search.country }),
  ...(search.channel && { channel: search.channel }),
  ...(search.channelState && { channelState: search.channelState }),
  ...(search.leftTopic && { leftTopic: search.leftTopic }),
  ...(search.createdAfter && { createdAfter: search.createdAfter }),
  ...(search.updatedAfter && { updatedAfter: search.updatedAfter }),
})

export const automationsListParams = (
  search: Archivable &
    Filters<Pick<SiteAutomationsListParams, 'search' | 'state' | 'sort' | 'direction'>>,
): SiteAutomationsListParams => ({
  ...paging(search),
  ...(search.archived && { archived: true }),
  ...searched(search),
  ...(search.state && { state: search.state }),
  ...(search.sort && { sort: search.sort }),
  ...(search.direction && { direction: search.direction }),
})

export const broadcastsListParams = (
  search: Archivable & Filters<Pick<SiteBroadcastsListParams, 'search' | 'channel' | 'sendState'>>,
): SiteBroadcastsListParams => ({
  ...paging(search),
  ...(search.archived && { archived: true }),
  ...searched(search),
  ...(search.channel && { channel: search.channel }),
  ...(search.sendState && { sendState: search.sendState }),
})

export const broadcastSeriesListParams = (
  search: Archivable & Filters<Pick<SiteBroadcastSeriesListParams, 'search' | 'channel'>>,
): SiteBroadcastSeriesListParams => ({
  ...paging(search),
  ...(search.archived && { archived: true }),
  ...searched(search),
  ...(search.channel && { channel: search.channel }),
})

// The occurrences of a Broadcast series (ADR 0135), newest first.
export const broadcastSeriesOccurrencesListParams = (
  search: Paged,
): SiteBroadcastSeriesListOccurrencesParams => paging(search)

// The versions of a Segment (ADR 0316), newest first.
export const segmentVersionsListParams = (page: number): SiteSegmentVersionsListParams =>
  paging({ page })

// A Connection's Business event deliveries, newest first (ADR 0342).
export const businessEventDeliveriesListParams = (
  page: number,
): SiteConnectionsListBusinessEventDeliveriesParams => paging({ page }, 25)

// A Segment's Contacts, ascending by id (ADR 0342), narrowed as the Contacts list is by its text
// search and its Channel states.
export const segmentContactsListParams = (
  search: Paged & Pick<ContactsSearch, 'search' | 'channel' | 'channelState'>,
): SiteSegmentContactsListParams => ({
  ...paging(search, 25),
  ...contactsFilterQuery(search),
})

export const capturedMessagesListParams = (search: TextSearch): SiteCapturedMessagesListParams => ({
  ...paging(search, 20),
  ...searched(search),
})

export const contactsListParams = (
  search: Paged & ContactsSearch & Filters<Pick<SiteContactsListParams, 'sort' | 'direction'>>,
): SiteContactsListParams => ({
  ...paging(search),
  ...contactsFilterQuery(search),
  ...(search.sort && { sort: search.sort }),
  ...(search.direction && { direction: search.direction }),
})

export const enrollmentsListParams = (search: TextSearch): SiteEnrollmentsListParams => ({
  ...paging(search),
  ...searched(search),
})

// The Enrollments an HTTP step failed, with the reason each recorded: a drawer of the Automation's
// editor lists them, and the first page's total is the count on its button.
export const failedEnrollmentsListParams = (search: TextSearch): SiteEnrollmentsListParams => ({
  ...paging(search),
  progressState: 'failed',
  withFailure: true,
  ...searched(search),
})

// How many Enrollments of the Automation are active: the total of a page of one, which the
// confirmation of its Deactivate names (ADR 0212).
export const activeEnrollmentsCountParams = (): SiteEnrollmentsListParams => ({
  page: 1,
  pageSize: 1,
  progressState: 'active',
})

export const ruleFiringsListParams = (
  search: Paged & Filters<Pick<SiteRuleFiringsListParams, 'action' | 'search'>>,
): SiteRuleFiringsListParams => ({
  ...paging(search),
  ...(search.action && { action: search.action }),
  ...searched(search),
})

export const rulesListParams = (
  search: Paged & Filters<Pick<SiteRulesListParams, 'search' | 'state' | 'sort' | 'direction'>>,
): SiteRulesListParams => ({
  ...paging(search),
  ...searched(search),
  ...(search.state && { state: search.state }),
  ...(search.sort && { sort: search.sort }),
  ...(search.direction && { direction: search.direction }),
})

export const segmentsListParams = (
  search: Archivable & TextSearch & Filters<Pick<SiteSegmentsListParams, 'sort' | 'direction'>>,
): SiteSegmentsListParams => ({
  ...paging(search),
  ...searched(search),
  ...(search.archived && { archived: true }),
  ...(search.sort && { sort: search.sort }),
  ...(search.direction && { direction: search.direction }),
})

export const sendingDomainsListParams = (search: TextSearch): SiteSendingDomainsListParams => ({
  ...paging(search),
  ...searched(search),
})

export const skippedEntriesListParams = (search: TextSearch): SiteSkippedEntriesListParams => ({
  ...paging(search),
  ...(search.search && { contactId: search.search }),
})

// The list grows by itself (bounces, complaints), so it pages on the server.
export const suppressionsListParams = (
  search: TextSearch & { lifted?: true | undefined },
): SiteSuppressionsListParams => ({
  ...paging(search, 20),
  ...(search.lifted && { lifted: true }),
  ...searched(search),
})

export const organizationPeopleListParams = (
  search: TextSearch,
): SiteOrganizationPeopleListParams => ({
  ...paging(search, 20),
  ...searched(search),
})

export const tagsListParams = (search: TextSearch): SiteTagsListParams => ({
  ...paging(search),
  ...searched(search),
})

// The Workspace's Tags as the Contact form, the tags filter and the Condition builder offer them:
// the first page of the most the contract holds, one query for all three, so they are read and
// cached once.
export const tagSuggestionsParams = (): SiteTagsListParams => ({
  pageSize: siteTagsListQueryPageSizeMax,
})

export const templatesListParams = (
  search: TextSearch & Filters<Pick<SiteTemplatesListParams, 'purpose'>>,
): SiteTemplatesListParams => ({
  ...paging(search),
  ...searched(search),
  ...(search.purpose && { purpose: search.purpose }),
})

export const messagesListParams = (
  search: Paged &
    Filters<
      Pick<
        SiteMessagesListParams,
        'search' | 'kind' | 'channel' | 'deliveryState' | 'createdAfter' | 'createdBefore'
      >
    >,
): SiteMessagesListParams => ({
  ...paging(search, 20),
  ...searched(search),
  ...(search.kind && { kind: search.kind }),
  ...(search.channel && { channel: search.channel }),
  ...(search.deliveryState && { deliveryState: search.deliveryState }),
  ...(search.createdAfter && { createdAfter: search.createdAfter }),
  ...(search.createdBefore && { createdBefore: search.createdBefore }),
})

// The messages for one Contact, on every Channel, newest first.
export const contactMessagesListParams = (
  contactId: string,
  search: Parameters<typeof messagesListParams>[0],
): SiteMessagesListParams => ({ ...messagesListParams(search), contactId })

// One Contact's Enrollments in every Automation, newest first.
export const contactEnrollmentsListParams = (search: Paged): SiteContactEnrollmentsListParams =>
  paging(search)

// An endpoint's attempts: the page and the outcome picked.
export const webhookAttemptsListParams = (
  search: Paged & Filters<Pick<SiteWebhookAttemptsListParams, 'outcome'>>,
): SiteWebhookAttemptsListParams => ({
  ...paging(search, 25),
  ...(search.outcome && { outcome: search.outcome }),
})

export const webhooksListParams = (search: TextSearch): SiteWebhooksListParams => ({
  ...paging(search),
  ...searched(search),
})

// The activity feed of the Workspace: the action, Broadcast, Automation and period it is filtered
// by, in the route's search. Live mode refetches it (a caller adds `refetchInterval`).
export const eventsListParams = (
  search: Paged &
    Filters<
      Pick<
        SiteEventsListParams,
        'action' | 'broadcastId' | 'automationId' | 'occurredAfter' | 'occurredBefore'
      >
    >,
): SiteEventsListParams => ({
  ...paging(search, 25),
  ...(search.action && { action: search.action }),
  ...(search.broadcastId && { broadcastId: search.broadcastId }),
  ...(search.automationId && { automationId: search.automationId }),
  ...(search.occurredAfter && { occurredAfter: search.occurredAfter }),
  ...(search.occurredBefore && { occurredBefore: search.occurredBefore }),
})

// The events of one Contact, of one action when the filter names it, the machine ones (ADR 0053)
// only when the switch asks for them.
export const contactEventsListParams = (
  contactId: string,
  search: Paged & Filters<Pick<SiteEventsListParams, 'action'>> & { machine: boolean },
): SiteEventsListParams => ({
  ...paging(search),
  contactId,
  ...(search.action && { action: search.action }),
  includeMachine: search.machine,
})

// The tracking attempts of the live events view, in the server's page size.
export const liveEventsListParams = (
  search: Paged &
    Filters<
      Pick<
        SiteLiveEventsListParams,
        'action' | 'identifier' | 'source' | 'inputId' | 'outcome' | 'call'
      >
    >,
): SiteLiveEventsListParams => ({
  page: search.page,
  ...(search.action && { action: search.action }),
  ...(search.identifier && { identifier: search.identifier }),
  ...(search.source && { source: search.source }),
  ...(search.inputId && { inputId: search.inputId }),
  ...(search.outcome && { outcome: search.outcome }),
  ...(search.call && { call: search.call }),
})

export const onsiteFormsListParams = (
  search: Archivable &
    Filters<Pick<SiteOnsiteFormsListParams, 'search' | 'purpose' | 'sort' | 'direction'>>,
): SiteOnsiteFormsListParams => ({
  ...paging(search),
  ...(search.archived && { archived: true }),
  ...searched(search),
  ...(search.purpose && { purpose: search.purpose }),
  ...(search.sort && { sort: search.sort }),
  ...(search.direction && { direction: search.direction }),
})

// The size of a page of an Audit log, of a Workspace's (/ui) or in the Staff console.
const AUDIT_PAGE_SIZE = 25

// The query of one page of a Workspace's Audit log: the filter's, and the page by number.
export const auditListParams = (filter: AuditFilter, page: number, timeZone?: string) => ({
  ...auditQuery(filter, timeZone),
  ...paging({ page }, AUDIT_PAGE_SIZE),
})

// The query of one page of the Organization audit log, paged as a Workspace's is.
export const organizationAuditListParams = (
  filter: OrganizationAuditFilter,
  page: number,
  timeZone?: string,
) => ({
  ...auditQuery(filter, timeZone),
  ...paging({ page }, AUDIT_PAGE_SIZE),
})

// The query of one page of the Instance audit log or of a Workspace's in the Staff console: the page
// by number, and the action the log is narrowed to, left out while there is none.
export const staffAuditParams = (search: Paged & { action?: string | undefined }) => ({
  ...paging(search, AUDIT_PAGE_SIZE),
  ...(search.action && { action: search.action }),
})
