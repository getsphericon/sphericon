import {
  Anchor,
  Box,
  Code,
  Group,
  SegmentedControl,
  Stack,
  Switch,
  Text,
  Title,
} from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { Trans, useTranslation } from 'react-i18next'

import { HighlightedCode } from '../../../components/HighlightedCode.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { RelativeTime } from '../../../components/RelativeTime.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { StatusIndicator } from '../../../components/StatusIndicator.tsx'
import type { SiteWorkspaceResource } from '../../../generated/site-orval/models.ts'
import {
  getSiteWorkspacesGetTrackerConsentSuspenseQueryOptions,
  useSiteWorkspacesSetTrackerConsent,
} from '../../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { useWebsiteActivity } from '../../../hooks/useWebsiteActivity.ts'
import { Route as liveEventsRoute } from '../../../routes/workspaces/$workspaceId/live-events.tsx'
import { Route as domainsRoute } from '../../../routes/workspaces/$workspaceId/settings/domains.tsx'
import { docsLink } from '../../../utils/docs.ts'
import { can } from '../../../utils/permissions.ts'
import { collectEventCommand, useTrackerUrl } from './trackerUrl.ts'

function WebsiteActivity({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const statusQuery = useWebsiteActivity(workspaceId)
  const lastEvent = statusQuery.data?.items[0]
  if (statusQuery.isPending) {
    return <Text size="sm">{t(($) => $.settings.installStatusChecking)}</Text>
  }
  if (statusQuery.isError) {
    return <Text size="sm">{t(($) => $.settings.installStatusUnavailable)}</Text>
  }
  if (!lastEvent) {
    return <Text size="sm">{t(($) => $.settings.installStatusWaiting)}</Text>
  }

  return (
    <Group gap="sm">
      <StatusIndicator type="success">{t(($) => $.settings.installStatusReceived)}</StatusIndicator>
      <Text size="sm">
        {t(($) => $.settings.dataSources.lastActivity)}{' '}
        <RelativeTime value={lastEvent.receivedAt} />
      </Text>
    </Group>
  )
}

function TestEvent({ collectKey, trackerUrl }: { collectKey: string; trackerUrl: string }) {
  const { t } = useTranslation()
  const command = collectEventCommand(trackerUrl, collectKey, 'test.event')

  return (
    <Box>
      <Title order={4} mb="xs">
        {t(($) => $.settings.testEventTitle)}
      </Title>
      <Text variant="description" c="dimmed" size="sm" mb="sm">
        {t(($) => $.settings.testEventDescription)}
      </Text>
      <HighlightedCode code={command} language="bash" />
    </Box>
  )
}

function TrackingSection({
  collectKey,
  formUrl,
  trackerUrl,
}: {
  collectKey: string
  formUrl: string
  trackerUrl: string
}) {
  const { t } = useTranslation()
  const [method, setMethod] = useState<'direct' | 'tagManager'>('direct')
  // The stub creates the command queue the tracker drains once t.js has loaded, so
  // `_omq.push(['track', …])` works from the first line while t.js loads asynchronously.
  const snippet = `<script>
  window._omq = window._omq || [];
  _omq.push(['init', { collectKey: ${JSON.stringify(collectKey)}, baseUrl: ${JSON.stringify(trackerUrl)} }]);
  (function () {
    var s = document.createElement('script');
    s.async = true;
    s.src = ${JSON.stringify(`${formUrl}/t.js`)};
    document.head.appendChild(s);
  })();
</script>`

  return (
    <Box>
      <Title order={4} mb="xs">
        {t(($) => $.settings.trackingTitle)}
      </Title>
      <SegmentedControl
        role="radiogroup"
        aria-label={t(($) => $.settings.dataSources.webMethod)}
        mb="sm"
        data={[
          { value: 'direct', label: t(($) => $.settings.dataSources.webDirect) },
          { value: 'tagManager', label: t(($) => $.settings.dataSources.webTagManager) },
        ]}
        value={method}
        onChange={setMethod}
      />
      <Text variant="description" c="dimmed" size="sm" mb="sm">
        {method === 'direct'
          ? t(($) => $.settings.trackingDescription)
          : t(($) => $.settings.dataSources.webTagManagerInstructions)}
      </Text>
      <HighlightedCode
        code={snippet}
        language="html"
        copyLabel={t(($) => $.settings.dataSources.copySnippet)}
      />
    </Box>
  )
}

export function TrackerConsentSetting({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<BlockSkeleton />}
      errorTitle={t(($) => $.settings.trackerConsent.error)}
    >
      <TrackerConsent workspace={workspace} />
    </QueryBoundary>
  )
}

function TrackerConsent({ workspace }: { workspace: SiteWorkspaceResource }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { data: consent } = useSuspenseQuery(
    getSiteWorkspacesGetTrackerConsentSuspenseQueryOptions(workspace.id),
  )
  const mutation = useSiteWorkspacesSetTrackerConsent({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.trackerConsent.error),
        ),
    },
  })
  return (
    <Stack gap="xs">
      {can(workspace, 'workspace:update') ? (
        <Switch
          checked={consent.requireTrackerConsent}
          disabled={mutation.isPending}
          label={t(($) => $.settings.trackerConsent.label)}
          description={t(($) => $.settings.trackerConsent.description)}
          onChange={(event) =>
            mutation.mutate({
              workspaceId: workspace.id,
              data: {
                requireTrackerConsent: event.currentTarget.checked,
                revision: consent.revision,
              },
            })
          }
        />
      ) : (
        <Text size="sm">
          {consent.requireTrackerConsent
            ? t(($) => $.settings.trackerConsent.required)
            : t(($) => $.settings.trackerConsent.notRequired)}
        </Text>
      )}
      <Anchor href={docsLink('guide-tracker-consent')} target="_blank" rel="noreferrer" size="sm">
        {t(($) => $.settings.trackerConsent.guide)}
      </Anchor>
    </Stack>
  )
}

export function TrackerSetup({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  const trackerUrl = useTrackerUrl(workspace)

  return (
    <Stack gap="xl">
      <Stack gap="xl">
        <TrackingSection
          collectKey={workspace.collectKey}
          formUrl={workspace.formUrl}
          trackerUrl={trackerUrl}
        />
        <Stack gap="xs">
          <Title order={4}>{t(($) => $.settings.installStatusTitle)}</Title>
          <Text size="sm">
            <Trans
              t={t}
              i18nKey={($) => $.settings.dataSources.webVerify}
              components={{ code: <Code /> }}
            />
          </Text>
          <WebsiteActivity workspaceId={workspace.id} />
          <AnchorLink
            to={liveEventsRoute.to}
            params={{ workspaceId: workspace.id }}
            search={{ source: 'browser', page: 1 }}
            size="sm"
          >
            {t(($) => $.settings.viewActivity)}
          </AnchorLink>
        </Stack>
        <TestEvent collectKey={workspace.collectKey} trackerUrl={trackerUrl} />
      </Stack>
      {workspace.trackingTarget ? (
        <Text size="sm" c="dimmed">
          <Trans
            t={t}
            i18nKey={($) => $.settings.trackingDomainNote}
            components={{
              domains: (
                <AnchorLink to={domainsRoute.to} params={{ workspaceId: workspace.id }} size="sm" />
              ),
            }}
          />
        </Text>
      ) : null}
      <Anchor href={docsLink('guide-tracking')} target="_blank" rel="noreferrer" size="sm">
        {t(($) => $.settings.sendEventsGuideLink)}
      </Anchor>
      <Anchor href={docsLink('sdk-analytics')} target="_blank" rel="noreferrer" size="sm">
        {t(($) => $.settings.browserSdkLink)}
      </Anchor>
    </Stack>
  )
}
