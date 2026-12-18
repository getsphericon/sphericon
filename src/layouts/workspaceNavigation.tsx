import {
  IconActivity,
  IconChartBar,
  IconHash,
  IconLayoutDashboard,
  IconMail,
  IconMailbox,
  IconMailFast,
  IconMailOff,
  IconPalette,
  IconTag,
  IconUsers,
} from '@tabler/icons-react'
import { useMatch } from '@tanstack/react-router'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { useAnalyticsChannelNames } from '../hooks/useAnalyticsChannelNames.ts'
import { Route as clicksByLinkRoute } from '../routes/workspaces/$workspaceId/analytics/clicks-by-link.tsx'
import { Route as eventsRoute } from '../routes/workspaces/$workspaceId/analytics/events.tsx'
import { Route as newPeopleRoute } from '../routes/workspaces/$workspaceId/analytics/new-people.tsx'
import { Route as recentActivityRoute } from '../routes/workspaces/$workspaceId/analytics/recent-activity.tsx'
import { Route as analyticsRoute } from '../routes/workspaces/$workspaceId/analytics/route.tsx'
import { Route as subscribedPeopleRoute } from '../routes/workspaces/$workspaceId/analytics/subscribed-people.tsx'
import { Route as automationsRoute } from '../routes/workspaces/$workspaceId/automations/index.tsx'
import { Route as brandKitRoute } from '../routes/workspaces/$workspaceId/brand-kit.tsx'
import { Route as broadcastsRoute } from '../routes/workspaces/$workspaceId/broadcasts/index.tsx'
import { Route as capturedMessagesRoute } from '../routes/workspaces/$workspaceId/captured-messages/index.tsx'
import { Route as contactsRoute } from '../routes/workspaces/$workspaceId/contacts/index.tsx'
import { Route as customFieldsRoute } from '../routes/workspaces/$workspaceId/custom-fields/index.tsx'
import { Route as overviewRoute } from '../routes/workspaces/$workspaceId/index.tsx'
import { Route as liveEventsRoute } from '../routes/workspaces/$workspaceId/live-events.tsx'
import { Route as onsiteFormsRoute } from '../routes/workspaces/$workspaceId/onsite-forms/index.tsx'
import { Route as rulesRoute } from '../routes/workspaces/$workspaceId/rules/index.tsx'
import { Route as segmentsRoute } from '../routes/workspaces/$workspaceId/segments/index.tsx'
import { Route as suppressionsRoute } from '../routes/workspaces/$workspaceId/suppressions/index.tsx'
import { Route as tagsRoute } from '../routes/workspaces/$workspaceId/tags/index.tsx'
import { Route as templatesRoute } from '../routes/workspaces/$workspaceId/templates/index.tsx'
import { Route as topicsRoute } from '../routes/workspaces/$workspaceId/topics/index.tsx'
import { Route as transactionalEmailsRoute } from '../routes/workspaces/$workspaceId/transactional-emails/index.tsx'
import { analyticsChannels, analyticsReportRoutes } from '../utils/analyticsReports.ts'
import { resourceIcons } from '../utils/resourceIcons.ts'
import type { WorkspaceNavPage, WorkspaceNavSearch } from './WorkspaceNavLink.tsx'

// A group of the Workspace's navigation; `search` rides along on every page of it.
export interface WorkspaceNavGroup {
  label: string
  icon: ReactNode
  pages: WorkspaceNavPage[]
  search?: WorkspaceNavSearch
}

// An entry of the Workspace's navigation, in its order: a page of its own or a group of pages.
export type WorkspaceNavEntry = { page: WorkspaceNavPage } | { group: WorkspaceNavGroup }

// useWorkspaceNavigation is the Workspace's pages in the order of its sidebar, which renders them,
// and of the header's search, which goes to them: one list, so a page added to the one is found by
// the other.
export function useWorkspaceNavigation(): WorkspaceNavEntry[] {
  const { t } = useTranslation()
  const channelNames = useAnalyticsChannelNames()
  // The analytics window rides along from one report to the next; outside analytics, the overview
  // included, it is the default.
  const range = useMatch({
    from: analyticsRoute.id,
    shouldThrow: false,
    select: (match) => match.search.range,
  })

  // Everything that describes or selects the people a workspace talks to.
  const people = [
    {
      route: contactsRoute,
      label: t(($) => $.nav.contacts),
      icon: <resourceIcons.contact size={18} />,
    },
    {
      route: segmentsRoute,
      label: t(($) => $.nav.segments),
      icon: <resourceIcons.segment size={18} />,
    },
    { route: topicsRoute, label: t(($) => $.nav.topics), icon: <IconHash size={18} /> },
    { route: tagsRoute, label: t(($) => $.nav.tags), icon: <IconTag size={18} /> },
    {
      route: customFieldsRoute,
      label: t(($) => $.nav.customFields),
      icon: <resourceIcons.onsiteForm size={18} />,
    },
    {
      route: suppressionsRoute,
      label: t(($) => $.nav.suppressions),
      icon: <IconMailOff size={18} />,
    },
  ]

  const emails = [
    {
      route: templatesRoute,
      label: t(($) => $.nav.templates),
      icon: <resourceIcons.template size={18} />,
    },
    {
      route: transactionalEmailsRoute,
      label: t(($) => $.nav.transactionalEmails),
      icon: <IconMailFast size={18} />,
    },
    { route: brandKitRoute, label: t(($) => $.nav.brandKit), icon: <IconPalette size={18} /> },
    {
      route: capturedMessagesRoute,
      label: t(($) => $.nav.capturedMessages),
      icon: <resourceIcons.capturedMessage size={18} />,
    },
  ]

  // The reports, grouped by what they measure; every link carries the chosen window. A Channel's
  // report is current on its pages too (email's Opens by hour and Deliverability), which it links.
  // The Channels' reports come from their table, in the contract's order, so a Channel the contract
  // gains has its entry once it has its report.
  const reports = [
    { route: newPeopleRoute, label: t(($) => $.analytics.nav.newPeople) },
    { route: subscribedPeopleRoute, label: t(($) => $.analytics.nav.subscribedPeople) },
    ...analyticsChannels.map((channel) => ({
      route: analyticsReportRoutes[channel],
      label: channelNames[channel],
    })),
    { route: clicksByLinkRoute, label: t(($) => $.analytics.nav.clicksByLink) },
    { route: recentActivityRoute, label: t(($) => $.recentActivity.title) },
    { route: eventsRoute, label: t(($) => $.analytics.nav.events) },
  ]

  return [
    {
      page: {
        route: overviewRoute,
        label: t(($) => $.nav.overview),
        icon: <IconLayoutDashboard size={18} />,
        exact: true,
      },
    },
    // What a workspace sends and does on its own sits on top, a click away: Broadcasts go out once,
    // Automations walk a contact through steps, Rules react to a single Event. The groups follow.
    {
      page: {
        route: broadcastsRoute,
        label: t(($) => $.nav.broadcasts),
        icon: <IconMailbox size={18} />,
      },
    },
    {
      page: {
        route: automationsRoute,
        label: t(($) => $.nav.automations),
        icon: <resourceIcons.automation size={18} />,
      },
    },
    {
      page: {
        route: rulesRoute,
        label: t(($) => $.nav.rules),
        icon: <resourceIcons.rule size={18} />,
      },
    },
    {
      page: {
        route: onsiteFormsRoute,
        label: t(($) => $.nav.onsiteForms),
        icon: <resourceIcons.onsiteForm size={18} />,
      },
    },
    { group: { label: t(($) => $.nav.people), icon: <IconUsers size={18} />, pages: people } },
    { group: { label: t(($) => $.nav.emails), icon: <IconMail size={18} />, pages: emails } },
    {
      group: {
        label: t(($) => $.nav.analytics),
        icon: <IconChartBar size={18} />,
        pages: reports,
        search: { range },
      },
    },
    {
      page: {
        route: liveEventsRoute,
        label: t(($) => $.liveEvents.title),
        icon: <IconActivity size={18} />,
      },
    },
  ]
}
