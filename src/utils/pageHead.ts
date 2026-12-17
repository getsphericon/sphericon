import { i18n } from '../i18n.ts'
import type { FileRoutesByTo } from '../routeTree.gen.ts'

// The generated route union makes every new destination choose a human-readable title.
const titles: Readonly<Record<string, string | undefined>> = {
  '/workspaces/$workspaceId/settings/connections': i18n.t(($) => $.settings.connections.title),
  '/workspaces/$workspaceId/settings/sending-providers': i18n.t(
    ($) => $.settings.sendingProviders.title,
  ),
  '/workspaces/$workspaceId/settings/email': i18n.t(($) => $.settings.integrations.channels.email),
  '/workspaces/$workspaceId/settings/sms': i18n.t(($) => $.settings.integrations.channels.sms),
  '/workspaces/$workspaceId/settings/telegram': i18n.t(
    ($) => $.settings.integrations.channels.telegram,
  ),
  '/workspaces/$workspaceId/settings/integrations/$integrationId/credentials': i18n.t(
    ($) => $.settings.integrations.credentials.open,
  ),
  '/workspaces/$workspaceId/contacts/$contactId/events': i18n.t(($) => $.contacts.eventsTitle),
  '/workspaces/$workspaceId/contacts/$contactId/channels': i18n.t(($) => $.contacts.channelsTitle),
  '/login/second-factor': i18n.t(($) => $.login.secondStepTitle),
  '/': i18n.t(($) => $.nav.overview),
  '/account': i18n.t(($) => $.profile.title),
  '/account/security': i18n.t(($) => $.security.title),
  '/confirm': i18n.t(($) => $.confirmSubscription.title),
  '/confirm-email-change': i18n.t(($) => $.pageTitles.confirmEmail),
  '/console': i18n.t(($) => $.console.home.title),
  '/console/account': i18n.t(($) => $.console.account.title),
  '/console/activate': i18n.t(($) => $.console.activation.title),
  '/console/invitations': i18n.t(($) => $.console.invitations.title),
  '/console/instance': i18n.t(($) => $.console.instance.title),
  '/console/jobs': i18n.t(($) => $.console.nav.jobs),
  '/console/login': i18n.t(($) => $.console.login.title),
  '/console/members': i18n.t(($) => $.console.members.title),
  '/console/signup-items': i18n.t(($) => $.console.signupItems.title),
  '/console/signup-items/$itemId': i18n.t(($) => $.pageTitles.signupItem),
  '/console/workspaces': i18n.t(($) => $.console.nav.workspaces),
  '/console/workspaces/$workspaceId': i18n.t(($) => $.pageTitles.workspace),
  '/delete-account': i18n.t(($) => $.pageTitles.deleteAccount),
  '/forgot-password': i18n.t(($) => $.forgotPassword.title),
  '/forgot-password/check-email': i18n.t(($) => $.forgotPassword.successTitle),
  '/invitations/$token': i18n.t(($) => $.acceptInvitation.title),
  '/legal/$key': i18n.t(($) => $.pageTitles.legal),
  '/login': i18n.t(($) => $.login.title),
  '/oauth/consent': i18n.t(($) => $.pageTitles.oauth),
  '/oauth/provider': i18n.t(($) => $.settings.connectionOAuth.title),
  '/reset-password': i18n.t(($) => $.resetPassword.title),
  '/sign-up/check-email': i18n.t(($) => $.signUp.checkEmailTitle),
  '/sign-up': i18n.t(($) => $.signUp.title),
  '/undo-email-change': i18n.t(($) => $.undoEmailChange.title),
  '/signin-not-me': i18n.t(($) => $.pageTitles.unlinkProvider),
  '/signin-pending': i18n.t(($) => $.signinPending.title),
  '/signup-survey': i18n.t(($) => $.pageTitles.signupSurvey),
  '/preferences': i18n.t(($) => $.preferences.title),
  '/verify-email': i18n.t(($) => $.pageTitles.verifyEmail),
  '/workspaces/$workspaceId': i18n.t(($) => $.nav.overview),
  '/workspaces/$workspaceId/live-events': i18n.t(($) => $.liveEvents.title),
  '/workspaces/$workspaceId/analytics/recent-activity': i18n.t(($) => $.recentActivity.title),
  '/workspaces/$workspaceId/attention': i18n.t(($) => $.attention.title),
  '/workspaces/$workspaceId/activity': i18n.t(($) => $.nav.activity),
  '/workspaces/$workspaceId/analytics': i18n.t(($) => $.nav.analytics),
  '/workspaces/$workspaceId/analytics/clicks-by-link': i18n.t(($) => $.analytics.nav.clicksByLink),
  '/workspaces/$workspaceId/analytics/email': i18n.t(($) => $.analytics.report.title, {
    channel: i18n.t(($) => $.analytics.channels.email),
  }),
  '/workspaces/$workspaceId/analytics/email/deliverability': i18n.t(
    ($) => $.analytics.nav.deliverability,
  ),
  '/workspaces/$workspaceId/analytics/email/opens-by-hour': i18n.t(
    ($) => $.analytics.nav.opensByHour,
  ),
  '/workspaces/$workspaceId/analytics/events': i18n.t(($) => $.analytics.nav.events),
  '/workspaces/$workspaceId/analytics/new-people': i18n.t(($) => $.analytics.nav.newPeople),
  '/workspaces/$workspaceId/analytics/sms': i18n.t(($) => $.analytics.report.title, {
    channel: i18n.t(($) => $.analytics.channels.sms),
  }),
  '/workspaces/$workspaceId/analytics/subscribed-people': i18n.t(
    ($) => $.analytics.nav.subscribedPeople,
  ),
  '/workspaces/$workspaceId/analytics/telegram': i18n.t(($) => $.analytics.report.title, {
    channel: i18n.t(($) => $.analytics.channels.telegram),
  }),
  '/workspaces/$workspaceId/automations': i18n.t(($) => $.nav.automations),
  '/workspaces/$workspaceId/automations/$automationId/enrollments/$enrollmentId': i18n.t(
    ($) => $.automations.enrollmentTimeline,
  ),
  '/workspaces/$workspaceId/automations/$automationId/report': i18n.t(
    ($) => $.pageTitles.automationReport,
  ),
  '/workspaces/$workspaceId/automations/$automationId/edit': i18n.t(
    ($) => $.pageTitles.editAutomations,
  ),
  '/workspaces/$workspaceId/automations/$automationId/skipped-entries': i18n.t(
    ($) => $.automations.skippedEntriesTitle,
  ),
  '/workspaces/$workspaceId/brand-kit': i18n.t(($) => $.nav.brandKit),
  '/workspaces/$workspaceId/broadcasts': i18n.t(($) => $.nav.broadcasts),
  '/workspaces/$workspaceId/broadcasts/email/$broadcastId/edit': i18n.t(
    ($) => $.broadcasts.editTitle,
  ),
  '/workspaces/$workspaceId/broadcasts/email/$broadcastId/report': i18n.t(
    ($) => $.pageTitles.broadcastReport,
  ),
  '/workspaces/$workspaceId/broadcasts/sms/$broadcastId/edit': i18n.t(
    ($) => $.broadcasts.editTitle,
  ),
  '/workspaces/$workspaceId/broadcasts/sms/$broadcastId/report': i18n.t(
    ($) => $.pageTitles.broadcastReport,
  ),
  '/workspaces/$workspaceId/broadcasts/telegram/$broadcastId/edit': i18n.t(
    ($) => $.broadcasts.editTitle,
  ),
  '/workspaces/$workspaceId/broadcasts/telegram/$broadcastId/report': i18n.t(
    ($) => $.pageTitles.broadcastReport,
  ),
  '/workspaces/$workspaceId/captured-messages': i18n.t(($) => $.nav.capturedMessages),
  '/workspaces/$workspaceId/captured-messages/$messageId': i18n.t(
    ($) => $.pageTitles.capturedMessage,
  ),
  '/workspaces/$workspaceId/contacts': i18n.t(($) => $.nav.contacts),
  '/workspaces/$workspaceId/contacts/$contactId': i18n.t(($) => $.pageTitles.contact),
  '/workspaces/$workspaceId/contacts/$contactId/edit': i18n.t(($) => $.pageTitles.editContacts),
  '/workspaces/$workspaceId/contacts/import': i18n.t(($) => $.contactImports.title),
  '/workspaces/$workspaceId/contacts/imports/$importId': i18n.t(
    ($) => $.pageTitles.contactImportDetails,
  ),
  '/workspaces/$workspaceId/custom-fields': i18n.t(($) => $.nav.customFields),
  '/workspaces/$workspaceId/rules': i18n.t(($) => $.nav.rules),
  '/workspaces/$workspaceId/rules/$ruleId': i18n.t(($) => $.pageTitles.rule),
  '/workspaces/$workspaceId/rules/$ruleId/edit': i18n.t(($) => $.rules.editTitle),
  '/workspaces/$workspaceId/rules/new': i18n.t(($) => $.rules.createTitle),
  '/workspaces/$workspaceId/segments': i18n.t(($) => $.nav.segments),
  '/workspaces/$workspaceId/segments/$segmentId': i18n.t(($) => $.pageTitles.segment),
  '/workspaces/$workspaceId/segments/$segmentId/edit': i18n.t(($) => $.segments.editTitle),
  '/workspaces/$workspaceId/segments/new': i18n.t(($) => $.segments.createTitle),
  '/workspaces/$workspaceId/settings': i18n.t(($) => $.nav.settings),
  '/workspaces/$workspaceId/settings/ai-agents': i18n.t(($) => $.settings.nav.aiAgents),
  '/workspaces/$workspaceId/settings/api-keys': i18n.t(($) => $.settings.nav.apiKeys),
  '/workspaces/$workspaceId/settings/apps': i18n.t(($) => $.settings.nav.apps),
  '/workspaces/$workspaceId/settings/audit-log': i18n.t(($) => $.settings.nav.auditLog),
  '/workspaces/$workspaceId/settings/data-sources': i18n.t(($) => $.settings.dataSources.title),
  '/workspaces/$workspaceId/settings/data-sources/connect-store/$providerId': i18n.t(
    ($) => $.settings.store.connect,
  ),
  '/workspaces/$workspaceId/settings/data-sources/stores/$connectionId': i18n.t(
    ($) => $.settings.store.overview,
  ),
  '/workspaces/$workspaceId/settings/data-sources/http-api': i18n.t(
    ($) => $.settings.dataSources.httpApi,
  ),
  '/workspaces/$workspaceId/settings/data-sources/platforms/$platform': i18n.t(
    ($) => $.settings.eventSources.pageTitle,
  ),
  '/workspaces/$workspaceId/settings/data-sources/website': i18n.t(
    ($) => $.settings.dataSources.website,
  ),
  '/workspaces/$workspaceId/settings/domains': i18n.t(($) => $.settings.nav.domains),
  '/workspaces/$workspaceId/settings/privacy': i18n.t(($) => $.settings.nav.privacy),
  '/workspaces/$workspaceId/settings/security': i18n.t(($) => $.settings.nav.security),
  '/workspaces/$workspaceId/settings/team': i18n.t(($) => $.settings.nav.team),
  '/workspaces/$workspaceId/settings/tracking': i18n.t(($) => $.settings.nav.trackingInstall),
  '/workspaces/$workspaceId/settings/tracking/identity': i18n.t(
    ($) => $.settings.nav.trackingIdentity,
  ),
  '/workspaces/$workspaceId/settings/tracking/sources': i18n.t(
    ($) => $.settings.nav.trackingSources,
  ),
  '/workspaces/$workspaceId/settings/webhooks/$webhookId': i18n.t(
    ($) => $.settings.webhooks.recentDeliveries,
  ),
  '/workspaces/$workspaceId/settings/webhooks': i18n.t(($) => $.settings.nav.webhooks),
  '/workspaces/$workspaceId/suppressions': i18n.t(($) => $.nav.suppressions),
  '/workspaces/$workspaceId/tags': i18n.t(($) => $.nav.tags),
  '/workspaces/$workspaceId/topics': i18n.t(($) => $.nav.topics),
  '/workspaces/$workspaceId/templates': i18n.t(($) => $.nav.templates),
  '/workspaces/$workspaceId/templates/$templateId/edit': i18n.t(($) => $.templates.editTitle),
  '/workspaces/$workspaceId/templates/new': i18n.t(($) => $.templates.createTitle),
  '/workspaces/$workspaceId/transactional-emails': i18n.t(($) => $.nav.transactionalEmails),
  '/workspaces/new': i18n.t(($) => $.createWorkspace.title),
} satisfies Record<keyof FileRoutesByTo, string>

export function pageTitle(matches: readonly { fullPath: string; _notFound?: boolean }[]) {
  const leaf = matches.at(-1)
  const title =
    leaf && !matches.some(({ _notFound: notFound }) => notFound)
      ? titles[leaf.fullPath.replace(/\/$/, '') || '/']
      : undefined
  return title ?? i18n.t(($) => $.notFound.title)
}

export function pageHead(
  matches: readonly { fullPath: string; _notFound?: boolean }[],
  workspace?: string,
) {
  return {
    meta: [
      {
        title: [pageTitle(matches), workspace, 'sphericon'].filter(Boolean).join(' · '),
      },
    ],
  }
}
