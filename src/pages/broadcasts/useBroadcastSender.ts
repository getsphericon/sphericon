import type { ComboboxItem } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import { compact } from 'es-toolkit'
import { useTranslation } from 'react-i18next'

import { editorSendersOptions } from '../../components/sending-setup/senderSetup.ts'
import type {
  BroadcastChannel,
  SiteIntegrationResource,
} from '../../generated/site-orval/models.ts'
import { getSiteConnectionsListQueryOptions } from '../../generated/site-orval/site-connections/site-connections.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { formatMailbox } from '../../utils/emailAddress.ts'

// An actual integration ID pins the route. The default option is stored as null.
export const DEFAULT_SENDER = 'workspace-default'

function senderIdentity({ config }: SiteIntegrationResource) {
  return formatMailbox(config.values.fromName, config.address)
}

export function useBroadcastSender(channel: BroadcastChannel, integrationId: string | null) {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const query = useQuery(editorSendersOptions(workspaceId))
  const integrations = (query.data ?? []).filter((integration) => integration.channel === channel)
  const accounts = useQuery({
    ...getSiteConnectionsListQueryOptions(workspaceId),
    enabled: integrations.some(({ config }) => 'connectionId' in config),
  }).data
  const defaultSender = integrations.find((integration) => integration.isDefault)
  const selected =
    integrationId === null
      ? defaultSender
      : integrations.find((integration) => integration.id === integrationId)

  const routeOption = (integration: SiteIntegrationResource): ComboboxItem => {
    const { config, id, name } = integration
    const account =
      'connectionId' in config
        ? accounts?.find((record) => record.id === config.connectionId)
        : undefined
    const label = compact([senderIdentity(integration), name, account?.name]).join(' · ')
    const disabled = !integration.enabled || (account?.paused ?? false)
    return {
      value: id,
      label: disabled ? t(($) => $.broadcasts.senderUnavailable, { sender: label }) : label,
      disabled,
    }
  }
  const selectedOption = selected && routeOption(selected)
  const defaultLabel = defaultSender
    ? t(($) => $.broadcasts.senderDefault, { sender: routeOption(defaultSender).label })
    : t(($) => $.broadcasts.integrationDefault)
  const unavailable = t(($) => $.broadcasts.selectedSenderUnavailable)
  const summary =
    integrationId === null
      ? defaultLabel
      : (selectedOption?.label ??
        (query.isSuccess ? unavailable : t(($) => $.broadcasts.integrationLabel)))

  const options: ComboboxItem[] = [
    { value: DEFAULT_SENDER, label: defaultLabel },
    ...integrations.map((integration) => routeOption(integration)),
  ]
  if (integrationId !== null && !selected) {
    options.push({ value: integrationId, label: summary, disabled: true })
  }
  return {
    selected,
    resolved: query.isSuccess,
    summary,
    options,
    done: selected !== undefined || (integrationId !== null && query.isSuccess),
    warn: selectedOption?.disabled ?? (query.isSuccess && integrationId !== null),
  }
}
