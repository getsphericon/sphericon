import { useTranslation } from 'react-i18next'

import { StatusIndicator } from '../../../../components/StatusIndicator.tsx'
import type { StatusType } from '../../../../components/StatusIndicator.tsx'
import type {
  ConnectionResource,
  ConnectionStandingWarning,
  ConnectionStatus,
  ConnectionTrouble,
  HoldReason,
} from '../../../../generated/site-orval/models.ts'

// The one status of a Connection, as the server decides it (ADR 0327): the same words and looks
// wherever it shows, with why in its details (docs/standards/ui.md, "Status and its details").
export function ConnectionStatusIndicator({
  connection: { status, standing, troubles },
}: {
  connection: Pick<ConnectionResource, 'status' | 'standing' | 'troubles'>
}) {
  const { t } = useTranslation()
  // What the provider says that needs a look; that of one use of the Connection is in `troubles`.
  const warnings: Record<ConnectionStandingWarning, string | undefined> = {
    providerQuotaUnavailable: undefined,
    providerStopped: undefined,
    providerProbation: t(($) => $.settings.connections.statusDetails.probation),
    providerSandbox: t(($) => $.settings.connections.statusDetails.sandbox),
    providerSilent: t(($) => $.settings.connections.statusDetails.silent),
  }
  const reasons = standing.warnings.map((warning) => warnings[warning]).filter(Boolean)
  const troubleWords: Record<ConnectionTrouble, string> = {
    unauthorized: t(($) => $.settings.connections.statusDetails.unauthorized),
    unsettledDelivery: t(($) => $.settings.connections.statusDetails.unsettledDelivery),
    unconfirmedTopic: t(($) => $.settings.connections.statusDetails.unconfirmedTopic),
    notOffered: t(($) => $.settings.connections.statusDetails.notOffered),
    warehouseFeed: t(($) => $.settings.connections.statusDetails.warehouseFeed),
    adSpend: t(($) => $.settings.connections.statusDetails.adSpend),
  }
  const statuses: Record<
    ConnectionStatus,
    { type: StatusType; label: string; details: (string | undefined)[] }
  > = {
    paused: {
      type: 'stopped',
      label: t(($) => $.settings.connections.status.paused),
      details: [t(($) => $.settings.connections.statusDetails.paused)],
    },
    settings_unusable: {
      type: 'error',
      label: t(($) => $.settings.connections.status.settingsUnusable),
      details: [t(($) => $.settings.connections.statusDetails.settingsUnusable)],
    },
    provider_stopped: {
      type: 'error',
      label: t(($) => $.settings.connections.status.providerStopped),
      details: [t(($) => $.settings.connections.statusDetails.providerStopped)],
    },
    provider_refused: {
      type: 'error',
      label: t(($) => $.settings.connections.status.providerRefused),
      details: [t(($) => $.settings.connections.statusDetails.providerRefused)],
    },
    needs_setup: {
      type: 'notStarted',
      label: t(($) => $.settings.connections.status.needsSetup),
      details: [t(($) => $.settings.connections.statusDetails.needsSetup)],
    },
    needs_attention: {
      type: 'warning',
      label: t(($) => $.settings.connections.status.needsAttention),
      details: reasons,
    },
    working: {
      type: 'success',
      label: t(($) => $.settings.connections.status.working),
      details: [],
    },
  }
  const { type, label, details } = statuses[status]
  // A pause comes before a hold in the status, so its details name the hold of the Connection that
  // waits under it; the other reasons are not a Connection's.
  const holds: Record<HoldReason, string | undefined> = {
    settings_unusable: statuses.settings_unusable.label,
    provider_stopped: statuses.provider_stopped.label,
    provider_refused: statuses.provider_refused.label,
    workspace_suspended: undefined,
    workspace_pending_deletion: undefined,
    staff_hold: undefined,
    no_integration: undefined,
    no_connection: undefined,
    unverified_domain: undefined,
    template_unavailable: undefined,
    high_bounces: undefined,
    content_refused: undefined,
  }
  const held = standing.hold === null ? undefined : holds[standing.hold]
  return (
    <StatusIndicator
      type={type}
      details={[
        ...details,
        ...troubles.map((trouble) => troubleWords[trouble]),
        status === 'paused' && held !== undefined
          ? t(($) => $.settings.connections.statusDetails.alsoHeld, { reason: held })
          : undefined,
      ].filter(Boolean)}
    >
      {label}
    </StatusIndicator>
  )
}
