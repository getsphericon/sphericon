import { Anchor, Box, Badge, Group, Stack, Switch, Text, Title } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import { Trans, useTranslation } from 'react-i18next'

import { HighlightedCode } from '../../../components/HighlightedCode.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import {
  siteEventsListOptions,
  siteTrackingDomainsListOptions,
  siteWorkspacesSetTrackerConsentMutation,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteWorkspaceResource } from '../../../generated/site/types.gen.ts'
import { useFormat } from '../../../hooks/useFormat.ts'
import { useResourceMutation } from '../../../hooks/useResourceMutation.ts'
import { Route as liveEventsRoute } from '../../../routes/workspaces/$workspaceId/live-events.tsx'
import { Route as domainsRoute } from '../../../routes/workspaces/$workspaceId/settings/domains.tsx'
import { Route as trackingRoute } from '../../../routes/workspaces/$workspaceId/settings/tracking/index.tsx'
import { docsLink } from '../../../utils/docs.ts'
import { can } from '../../../utils/permissions.ts'
import { SettingsFrame } from './SettingsFrame.tsx'

// InstallStatus polls the events feed and tells the user whether their tracker
// is connected yet. Accurate only because the dashboard no longer self-tracks
// into the workspace (see App.tsx) — every event here comes from their own site.
function InstallStatus({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const { formatNumber } = useFormat()
  const statusQuery = useQuery({
    ...siteEventsListOptions({
      path: { workspaceId },
      query: { page: 1, pageSize: 1 },
    }),
    refetchInterval: 5000,
  })

  const totalItems = statusQuery.data?.totalItems ?? 0
  const received = totalItems > 0

  return (
    <Group mt="md" gap="sm">
      <Text fw={600}>{t(($) => $.settings.installStatusTitle)}:</Text>
      {received ? (
        <Badge color="teal" variant="light">
          {t(($) => $.settings.installStatusReceived)} ({formatNumber(totalItems)})
        </Badge>
      ) : (
        <Badge color="gray" variant="light">
          {t(($) => $.settings.installStatusWaiting)}
        </Badge>
      )}
      <AnchorLink to={liveEventsRoute.to} params={{ workspaceId }} size="sm">
        {t(($) => $.settings.viewActivity)}
      </AnchorLink>
    </Group>
  )
}

// TestEvent shows a copy-paste curl command that posts a real event through the
// /collect pipeline (RudderStack-style): the user runs it, then watches it land
// in the activity feed. No in-app injection, so test traffic stays explicit.
function TestEvent({ collectKey, trackerUrl }: { collectKey: string; trackerUrl: string }) {
  const { t } = useTranslation()
  const command = [
    `curl -X POST "${trackerUrl}/collect/events" \\`,
    `  -H "content-type: application/json" \\`,
    `  -H "x-collect-key: ${collectKey}" \\`,
    `  -d '{"events":[{"visitorId":"test","action":"test.event"}]}'`,
  ].join('\n')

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
  workspaceId,
}: {
  collectKey: string
  formUrl: string
  trackerUrl: string
  workspaceId: string
}) {
  const { t } = useTranslation()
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
      <Text variant="description" c="dimmed" size="sm" mb="sm">
        {t(($) => $.settings.trackingDescription)}
      </Text>
      <HighlightedCode code={snippet} language="html" />
      <InstallStatus workspaceId={workspaceId} />
    </Box>
  )
}

function TrackerConsentSetting({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  const mutation = useResourceMutation({
    mutation: siteWorkspacesSetTrackerConsentMutation(),
    errorTitle: t(($) => $.settings.trackerConsent.error),
  })
  return (
    <Stack gap="xs">
      {can(workspace, 'workspace:update') ? (
        <Switch
          checked={workspace.requireTrackerConsent}
          disabled={mutation.isPending}
          label={t(($) => $.settings.trackerConsent.label)}
          description={t(($) => $.settings.trackerConsent.description)}
          onChange={(event) =>
            mutation.mutate({
              path: { workspaceId: workspace.id },
              body: {
                requireTrackerConsent: event.currentTarget.checked,
                revision: workspace.revision,
              },
            })
          }
        />
      ) : (
        <Text size="sm">
          {workspace.requireTrackerConsent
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

// The current serving Tracking domain receives events. The Instance's tracker origin handles
// events otherwise, including while the domain list loads or fails.
function TrackerSetup({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  const domainsQuery = useQuery({
    ...siteTrackingDomainsListOptions({ path: { workspaceId: workspace.id } }),
    enabled: Boolean(workspace.trackingTarget),
  })
  const current = domainsQuery.data?.find((domain) => domain.rotationState === 'current')
  const trackerUrl =
    current?.servingState === 'serving' ? `https://${current.host}` : workspace.trackerUrl

  return (
    <Stack gap="xl">
      <TrackerConsentSetting workspace={workspace} />
      <TrackingSection
        collectKey={workspace.collectKey}
        formUrl={workspace.formUrl}
        trackerUrl={trackerUrl}
        workspaceId={workspace.id}
      />
      <TestEvent collectKey={workspace.collectKey} trackerUrl={trackerUrl} />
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
    </Stack>
  )
}

export function TrackingPage() {
  const { t } = useTranslation()
  const { workspaceId } = trackingRoute.useParams()

  return (
    <SettingsFrame workspaceId={workspaceId} title={t(($) => $.settings.nav.trackingInstall)}>
      {(workspace) => <TrackerSetup workspace={workspace} />}
    </SettingsFrame>
  )
}
