import { Alert, Button, Group, Stack, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { compact, uniq } from 'es-toolkit'
import { useTranslation } from 'react-i18next'

import type {
  ProviderSetupStep,
  SiteIntegrationResource,
  SiteSetupSender,
  SiteWorkspaceResource,
} from '../../generated/site-orval/models.ts'
import { useSiteIntegrationsTestSend } from '../../generated/site-orval/site-integrations/site-integrations.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { useNotify } from '../../hooks/useNotify.ts'
import { can } from '../../utils/permissions.ts'
import { headerControl } from '../headerControl.ts'
import { QueryBoundary } from '../QueryBoundary.tsx'
import { BlockSkeleton } from '../Skeletons.tsx'
import { BusinessDetailsSetup } from './BusinessDetailsSetup.tsx'
import { DeliveryNoticesSetup } from './DeliveryNoticesSetup.tsx'
import { senderDomain } from './senderDomain.ts'
import { deliveryFeedback, senderSetupOptions, takesDeliveryNotices } from './senderSetup.ts'
import { SendingDomainSetup } from './SendingDomainSetup.tsx'
import { SetupSection } from './SetupSection.tsx'

// SenderSetupSections is everything left to do for a set of senders, each part a section that is
// done, or to do and open, in any order: the Sending domain of each distinct domain with its DNS
// records, the delivery notifications of each sender that takes them, the business details of
// marketing email, and the readiness for marketing and Transactional email with a test send. A part
// that does not apply to the senders' Channel or Provider is not shown: the Provider's catalog entry
// lists the steps it takes (`setupSteps`, from its Channels, Capabilities and Inbound adapters, never
// from its id). Nothing is stored: each part reads the checks the app already makes.
export function SenderSetupSections({
  workspace,
  senders,
  steps,
}: {
  workspace: SiteWorkspaceResource
  senders: SiteIntegrationResource[]
  steps: readonly ProviderSetupStep[]
}) {
  const { t } = useTranslation()
  const { data: setup } = useSuspenseQuery(senderSetupOptions(workspace.id))
  const canManage = can(workspace, 'integrations:manage')
  const email = senders.filter(({ channel }) => channel === 'email')
  const readiness = email.flatMap(({ id }) => setup.senders.find((entry) => entry.id === id) ?? [])
  const domains = uniq(compact(senders.map((sender) => senderDomain(sender))))
  const section = (key: string, children: React.ReactNode) => (
    <QueryBoundary
      key={key}
      fallback={<BlockSkeleton />}
      errorTitle={t(($) => $.settings.sendingDomains.loadError)}
    >
      {children}
    </QueryBoundary>
  )
  return (
    <Stack gap="lg">
      {email.length > 0 &&
        section(
          'readiness',
          <ReadinessSection workspace={workspace} senders={email} readiness={readiness} />,
        )}
      {steps.includes('sendingDomain') &&
        domains.map((domain) =>
          section(`domain-${domain}`, <SendingDomainSetup workspace={workspace} domain={domain} />),
        )}
      {steps.includes('deliveryNotifications') &&
        senders
          .filter((sender) => takesDeliveryNotices(sender))
          .map((sender) =>
            section(
              `notices-${sender.id}`,
              <DeliveryNoticesSetup
                workspaceId={workspace.id}
                sender={sender}
                canManage={canManage}
              />,
            ),
          )}
      {steps.includes('businessDetails') &&
        readiness.length > 0 &&
        section(
          'business',
          <BusinessDetailsSetup
            workspace={workspace}
            needsPostalAddress={readiness.some(({ needsPostalAddress }) => needsPostalAddress)}
            needsConsent={readiness.some(({ needsConsent }) => needsConsent)}
          />,
        )}
    </Stack>
  )
}

// Marketing and Transactional email, each on a line, and a test send through every ready sender in
// the section's header, its outcome a toast.
function ReadinessSection({
  workspace,
  senders,
  readiness,
}: {
  workspace: SiteWorkspaceResource
  senders: SiteIntegrationResource[]
  readiness: SiteSetupSender[]
}) {
  const { t } = useTranslation()
  const marketing = readiness.some(({ status }) => status === 'ready')
  const transactional = readiness.some(({ transactionalReady }) => transactionalReady)
  const canTest = can(workspace, 'integrations:manage')
  const ready = readiness.flatMap((entry) =>
    entry.status === 'ready' || entry.transactionalReady
      ? (senders.find(({ id }) => id === entry.id) ?? [])
      : [],
  )
  return (
    <SetupSection
      title={t(($) => $.settings.sendingProviders.setup.readinessTitle)}
      actions={
        canTest && ready.length > 0 ? (
          <Group gap="xs">
            {ready.map((sender) => (
              <TestSend key={sender.id} workspaceId={workspace.id} sender={sender} />
            ))}
          </Group>
        ) : undefined
      }
    >
      <Stack gap="xs">
        <Text size="sm" c={marketing ? 'teal' : 'dimmed'}>
          {marketing
            ? t(($) => $.settings.sendingProviders.emailSetupDetails.marketingReady)
            : t(($) => $.settings.sendingProviders.setup.marketingNotReady)}
        </Text>
        <Text size="sm" c={transactional ? 'teal' : 'dimmed'}>
          {transactional
            ? t(($) => $.settings.sendingProviders.emailSetupDetails.transactionalReady)
            : t(($) => $.settings.sendingProviders.setup.transactionalNotReady)}
        </Text>
      </Stack>
      {readiness
        .filter(({ routeReady }) => !routeReady)
        .map(({ id, name, routeHold }) => (
          <Alert key={id} color="red" title={name}>
            {routeHold
              ? t(($) => $.holdReasons[routeHold])
              : t(($) => $.settings.sendingProviders.emailSetupDetails.routeUnavailable)}
          </Alert>
        ))}
      {!transactional && readiness.some(({ routeReady }) => routeReady) && (
        <Alert color="yellow">
          {t(($) => $.settings.sendingProviders.emailSetupDetails.transactionalDefaultRequired)}
        </Alert>
      )}
      {/* A sender whose Provider offers no way to set up delivery notifications has no section for
          them, and still says that bounces and complaints do not come back. */}
      {senders
        .filter((sender) => deliveryFeedback(sender)?.warning === 'noAdapter')
        .map((sender) => (
          <Alert key={sender.id} color="yellow" title={sender.name}>
            {t(($) => $.settings.integrations.feedback.missing)}
          </Alert>
        ))}
    </SetupSection>
  )
}

function TestSend({
  workspaceId,
  sender,
}: {
  workspaceId: string
  sender: SiteIntegrationResource
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const notify = useNotify()
  const test = useSiteIntegrationsTestSend({
    mutation: {
      meta: { invalidates: false },
      onSuccess: ({ from, sender: sentBy }) => {
        notify({
          outcome: sentBy === 'system' ? 'warning' : 'success',
          title: t(($) => $.settings.sendingProviders.emailSetupDetails.testSender),
          message:
            sentBy === 'system'
              ? t(($) => $.settings.sendingProviders.emailSetupDetails.testSentSystem, { from })
              : t(($) => $.settings.sendingProviders.emailSetupDetails.testSent, { from }),
        })
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.sendingProviders.emailSetupDetails.testError),
        ),
    },
  })
  return (
    <Button
      {...headerControl}
      loading={test.isPending}
      onClick={() => test.mutate({ workspaceId, integrationId: sender.id })}
    >
      {t(($) => $.settings.sendingProviders.setup.sendTestFrom, { name: sender.name })}
    </Button>
  )
}
