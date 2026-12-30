import { useTranslation } from 'react-i18next'

import { useAnalyticsChannelNames } from '../hooks/useAnalyticsChannelNames.ts'
import { Route as eventFeedRoute } from '../routes/workspaces/$workspaceId/activity.tsx'
import { Route as eventsReportRoute } from '../routes/workspaces/$workspaceId/analytics/events.tsx'
import { Route as newPeopleRoute } from '../routes/workspaces/$workspaceId/analytics/new-people.tsx'
import { Route as recentActivityRoute } from '../routes/workspaces/$workspaceId/analytics/recent-activity.tsx'
import { Route as subscribedPeopleRoute } from '../routes/workspaces/$workspaceId/analytics/subscribed-people.tsx'
import { Route as capturedMessagesRoute } from '../routes/workspaces/$workspaceId/captured-messages/index.tsx'
import { Route as messagesRoute } from '../routes/workspaces/$workspaceId/messages/index.tsx'
import { analyticsChannels, analyticsReportRoutes } from '../utils/analyticsReports.ts'
import type { WorkspacePage } from './RouterLink.tsx'

interface PageTab {
  route: { to: WorkspacePage }
  label: string
}

// The pages that share one entry of the navigation (ADR 0423): the entry's name, which heads each
// of them and ends their path (ADR 0395), and a tab for each. The entry opens the first.
export interface PageTabSet {
  title: string
  tabs: [PageTab, ...PageTab[]]
}

export function useMessagesTabs(): PageTabSet {
  const { t } = useTranslation()
  return {
    title: t(($) => $.nav.messages),
    tabs: [
      { route: messagesRoute, label: t(($) => $.pageTabs.sent) },
      { route: capturedMessagesRoute, label: t(($) => $.pageTabs.testInbox) },
    ],
  }
}

// The Channels' reports come from their table, in the contract's order, so a Channel the contract
// gains has its tab once it has its report.
export function useChannelReportTabs(): PageTabSet {
  const { t } = useTranslation()
  const channelNames = useAnalyticsChannelNames()
  const tabOf = (channel: (typeof analyticsChannels)[number]) => ({
    route: analyticsReportRoutes[channel],
    label: channelNames[channel],
  })
  const [first = 'email', ...rest] = analyticsChannels
  return {
    title: t(($) => $.analytics.nav.channels),
    tabs: [tabOf(first), ...rest.map((channel) => tabOf(channel))],
  }
}

export function usePeopleReportTabs(): PageTabSet {
  const { t } = useTranslation()
  return {
    title: t(($) => $.nav.people),
    tabs: [
      { route: newPeopleRoute, label: t(($) => $.pageTabs.newPeople) },
      { route: subscribedPeopleRoute, label: t(($) => $.pageTabs.subscribedPeople) },
      { route: recentActivityRoute, label: t(($) => $.pageTabs.recentlyActive) },
    ],
  }
}

export function useEventsTabs(): PageTabSet {
  const { t } = useTranslation()
  return {
    title: t(($) => $.analytics.nav.events),
    tabs: [
      { route: eventsReportRoute, label: t(($) => $.pageTabs.eventsReport) },
      { route: eventFeedRoute, label: t(($) => $.pageTabs.eventsFeed) },
    ],
  }
}
