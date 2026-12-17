import {
  ActionIcon,
  Avatar,
  Badge,
  Button,
  Card,
  EmptyState,
  Group,
  MultiSelect,
  Pill,
  SimpleGrid,
  Stack,
  Text,
  TextInput,
  Title,
  Tooltip,
} from '@mantine/core'
import {
  IconApi,
  IconBook,
  IconInfoCircle,
  IconMail,
  IconPlug,
  IconWebhook,
} from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { ButtonLink } from '../../../components/RouterLink.tsx'
import type { WorkspacePage } from '../../../components/RouterLink.tsx'
import { TableSkeleton } from '../../../components/Skeletons.tsx'
import { siteConnectionsCatalogOptions } from '../../../generated/site/@tanstack/react-query.gen.ts'
import { client } from '../../../generated/site/client.gen.ts'
import type {
  SiteConnectionsLogoData,
  SiteProviderCatalogEntry,
} from '../../../generated/site/types.gen.ts'
import { Route as apiKeysRoute } from '../../../routes/workspaces/$workspaceId/settings/api-keys.tsx'
import { Route as emailRoute } from '../../../routes/workspaces/$workspaceId/settings/email.tsx'
import { Route as sourcesRoute } from '../../../routes/workspaces/$workspaceId/settings/tracking/sources.tsx'
import { Route as webhooksRoute } from '../../../routes/workspaces/$workspaceId/settings/webhooks.tsx'
import { docsLink } from '../../../utils/docs.ts'
import { usesConnectionSettings } from '../providerSetup.ts'
// Built-in event sources have no executor manifest. Marks from gilbarbara/logos at 875d71c5.
import rudderstackLogo from './rudderstack.svg'
import segmentLogo from './segment.svg'

const providerDocs = new Map([
  ['mailgun', docsLink('integration-mailgun')],
  ['plivo', docsLink('integration-plivo')],
  ['postmark', docsLink('integration-postmark')],
  ['ses', docsLink('integration-ses')],
  ['shopify', docsLink('integration-shopify')],
  ['smtp', docsLink('integration-smtp')],
  ['telegram', docsLink('integration-telegram')],
  ['twilio', docsLink('integration-twilio')],
  ['vonage', docsLink('integration-vonage')],
])

type CardEntry = SiteProviderCatalogEntry & {
  route?: WorkspacePage
  logo?: string
  icon?: typeof IconPlug
}

function ProviderLogo({ entry, workspaceId }: { entry: CardEntry; workspaceId: string }) {
  const src = entry.logoHash
    ? client.buildUrl<SiteConnectionsLogoData>({
        url: '/workspaces/{workspaceId}/provider-catalog/logos/{hash}',
        path: { workspaceId, hash: entry.logoHash },
      })
    : entry.logo
  const Icon = entry.icon ?? (entry.setup === 'smtp' ? IconMail : IconPlug)
  return (
    <Avatar src={src ?? null} alt="" aria-hidden size={32} radius="sm" color="gray">
      <Icon size={20} />
    </Avatar>
  )
}

function toolEntry(
  entry: Pick<
    CardEntry,
    'providerId' | 'displayName' | 'description' | 'categories' | 'route' | 'logo' | 'icon'
  > & {
    documentationUrl?: string
  },
): CardEntry {
  return {
    logoHash: '',
    documentationUrl: '',
    accountSchema: '',
    smsSendSchema: '',
    capabilities: [],
    maturity: '',
    setup: '',
    ...entry,
  }
}

interface ProviderCatalogProps {
  workspaceId: string
  canManage: boolean
  onConnect: (entry: SiteProviderCatalogEntry) => void
}

export function ProviderCatalog(props: ProviderCatalogProps) {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<TableSkeleton />}
      errorTitle={t(($) => $.settings.providerCatalog.loadError)}
    >
      <ProviderCatalogResults {...props} />
    </QueryBoundary>
  )
}

function ProviderCatalogResults({ workspaceId, canManage, onConnect }: ProviderCatalogProps) {
  const { t } = useTranslation()
  const [search, setSearch] = useState('')
  const [selectedCategories, setSelectedCategories] = useState<string[]>([])
  const { data: catalog } = useSuspenseQuery(
    siteConnectionsCatalogOptions({ path: { workspaceId } }),
  )
  const categories: Record<string, string | undefined> = {
    messaging: t(($) => $.settings.providerCatalog.messaging),
    sms: t(($) => $.settings.providerCatalog.sms),
    email: t(($) => $.settings.providerCatalog.email),
    chat: t(($) => $.settings.providerCatalog.chat),
    commerce: t(($) => $.settings.providerCatalog.commerce),
    eventSources: t(($) => $.settings.providerCatalog.eventSources),
    externalTools: t(($) => $.settings.providerCatalog.externalTools),
  }
  const maturity: Record<string, string | undefined> = {
    beta: t(($) => $.settings.providerCatalog.beta),
    experimental: t(($) => $.settings.providerCatalog.experimental),
    deprecated: t(($) => $.settings.providerCatalog.deprecated),
  }
  const capabilities: Record<string, string | undefined> = {
    commerceSync: t(($) => $.settings.connectionOAuth.commerceSync),
    businessEvents: t(($) => $.settings.connectionOAuth.businessEvents),
    telegramBot: t(($) => $.settings.integrations.providers.telegram),
    smsSend: t(($) => $.settings.providerCatalog.smsSend),
    emailSend: t(($) => $.settings.providerCatalog.emailSend),
    deliveryCallbacks: t(($) => $.settings.providerCatalog.deliveryCallbacks),
  }
  const setupStatus: Record<string, string | undefined> = {
    oauthNotConfigured: canManage ? undefined : t(($) => $.settings.connectionOAuth.unconfigured),
    upgradeRequired: t(($) => $.settings.providerCatalog.upgradeRequired),
    authorizationRequired: t(($) => $.settings.providerCatalog.authorizationRequired),
    unsupportedProvider: t(($) => $.settings.providerCatalog.unsupportedProvider),
    unavailable: t(($) => $.settings.providerCatalog.unavailable),
    executorUnavailable: t(($) => $.settings.providerCatalog.executorUnavailable),
    executorUnconfigured: t(($) => $.settings.providerCatalog.executorUnconfigured),
    restricted: t(($) => $.settings.providerCatalog.restricted),
    settingsIncompatible: t(($) => $.settings.providerCatalog.settingsIncompatible),
    retired: t(($) => $.settings.providerCatalog.retired),
  }
  const tools = [
    toolEntry({
      providerId: 'segment',
      logo: segmentLogo,
      displayName: t(($) => $.settings.eventSources.platforms.segment),
      description: t(($) => $.settings.providerCatalog.eventSourceHint),
      categories: ['eventSources'],
      route: sourcesRoute.to,
      documentationUrl: docsLink('integration-segment'),
    }),
    toolEntry({
      providerId: 'rudderstack',
      logo: rudderstackLogo,
      displayName: t(($) => $.settings.eventSources.platforms.rudderstack),
      description: t(($) => $.settings.providerCatalog.eventSourceHint),
      categories: ['eventSources'],
      route: sourcesRoute.to,
      documentationUrl: docsLink('integration-rudderstack'),
    }),
    toolEntry({
      providerId: 'api',
      icon: IconApi,
      displayName: t(($) => $.settings.providerCatalog.api),
      description: t(($) => $.settings.providerCatalog.apiHint),
      categories: ['externalTools'],
      route: apiKeysRoute.to,
      documentationUrl: docsLink('guide-api'),
    }),
    toolEntry({
      providerId: 'webhooks',
      icon: IconWebhook,
      displayName: t(($) => $.settings.providerCatalog.webhooks),
      description: t(($) => $.settings.providerCatalog.webhooksHint),
      categories: ['externalTools'],
      route: webhooksRoute.to,
      documentationUrl: docsLink('guide-webhooks'),
    }),
  ]
  const setupRoutes: Record<string, WorkspacePage> = {
    smtp: emailRoute.to,
  }
  const providers: CardEntry[] = catalog.map((entry) => {
    const route = setupRoutes[entry.setup]
    return {
      ...entry,
      documentationUrl: providerDocs.get(entry.providerId) ?? entry.documentationUrl,
      ...(route && { route }),
    }
  })
  const entries = [...providers, ...tools]
  const found = entries.filter((entry) => {
    const query = search.trim().toLocaleLowerCase()
    const text = [
      entry.displayName,
      entry.providerId,
      entry.description,
      ...entry.categories.map((category) => categories[category]),
      ...entry.capabilities.map((capability) => capabilities[capability]),
    ]
      .join(' ')
      .toLocaleLowerCase()
    return (
      text.includes(query) &&
      (selectedCategories.length === 0 ||
        selectedCategories.some((category) => entry.categories.includes(category)))
    )
  })
  const categoryOptions = [...new Set(entries.flatMap((entry) => entry.categories))].flatMap(
    (category) => {
      const label = categories[category]
      return label ? [{ value: category, label }] : []
    },
  )

  return (
    <Stack>
      <SimpleGrid cols={{ base: 1, sm: 2 }}>
        <TextInput
          aria-label={t(($) => $.settings.providerCatalog.search)}
          placeholder={t(($) => $.table.search)}
          value={search}
          onChange={(event) => setSearch(event.currentTarget.value)}
        />
        <MultiSelect
          aria-label={t(($) => $.settings.providerCatalog.categories)}
          placeholder={
            selectedCategories.length > 0
              ? undefined
              : t(($) => $.settings.providerCatalog.categories)
          }
          data={categoryOptions}
          value={selectedCategories}
          onChange={setSelectedCategories}
          clearable
          clearButtonProps={{ 'aria-label': t(($) => $.table.clearFilters) }}
        />
      </SimpleGrid>
      {found.length === 0 && (
        <EmptyState title={t(($) => $.settings.providerCatalog.empty)}>
          <Button
            variant="default"
            onClick={() => {
              setSearch('')
              setSelectedCategories([])
            }}
          >
            {t(($) => $.table.clearFilters)}
          </Button>
        </EmptyState>
      )}
      <SimpleGrid cols={{ base: 1, sm: 2 }}>
        {found.map((entry) => (
          <Card
            key={(entry.route ? 'tool/' : 'provider/') + entry.providerId}
            withBorder
            padding="md"
          >
            <Stack gap="sm" h="100%">
              <Group gap="xs">
                <ProviderLogo entry={entry} workspaceId={workspaceId} />
                <Title order={4}>{entry.displayName}</Title>
                {entry.documentationUrl && (
                  <Tooltip
                    label={t(($) => $.settings.providerCatalog.documentation)}
                    events={{ hover: true, focus: true, touch: false }}
                  >
                    <ActionIcon
                      component="a"
                      href={entry.documentationUrl}
                      target="_blank"
                      rel="noreferrer"
                      variant="subtle"
                      color="gray"
                      aria-label={t(($) => $.settings.providerCatalog.documentation)}
                    >
                      <IconBook size={18} aria-hidden />
                    </ActionIcon>
                  </Tooltip>
                )}
                {maturity[entry.maturity] && (
                  <Badge
                    variant="light"
                    {...(entry.maturity === 'beta' && { size: 'xs', color: 'gray' })}
                  >
                    {maturity[entry.maturity]}
                  </Badge>
                )}
              </Group>
              {entry.description && <Text size="sm">{entry.description}</Text>}
              <Group gap="xs" mb="xs">
                {entry.capabilities.map((capability) =>
                  capabilities[capability] ? (
                    <Pill key={capability} size="sm">
                      {capabilities[capability]}
                    </Pill>
                  ) : null,
                )}
              </Group>
              {setupStatus[entry.setup] && (
                <Text size="sm" c="dimmed">
                  {setupStatus[entry.setup]}
                </Text>
              )}
              <Group mt="auto" justify="end">
                {entry.route && (
                  <ButtonLink
                    to={entry.route}
                    params={{ workspaceId }}
                    size="compact-sm"
                    variant="default"
                  >
                    {t(($) => $.settings.providerCatalog.configure)}
                  </ButtonLink>
                )}
                {canManage && entry.setup === 'oauthNotConfigured' && (
                  <Group gap="xs">
                    <Tooltip
                      label={t(($) => $.settings.connectionOAuth.unconfigured)}
                      events={{ hover: true, focus: true, touch: true }}
                      multiline
                      w={240}
                    >
                      <ActionIcon
                        variant="subtle"
                        color="gray"
                        aria-label={t(($) => $.settings.connectionOAuth.unconfigured)}
                      >
                        <IconInfoCircle size={16} aria-hidden />
                      </ActionIcon>
                    </Tooltip>
                    <Button disabled size="compact-sm">
                      {t(($) => $.settings.providerCatalog.connect)}
                    </Button>
                  </Group>
                )}
                {canManage && (usesConnectionSettings(entry.setup) || entry.setup === 'oauth') && (
                  <Button onClick={() => onConnect(entry)} size="compact-sm">
                    {t(($) => $.settings.providerCatalog.connect)}
                  </Button>
                )}
              </Group>
            </Stack>
          </Card>
        ))}
      </SimpleGrid>
    </Stack>
  )
}
