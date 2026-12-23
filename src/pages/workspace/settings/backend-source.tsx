import { Anchor, Stack, Tabs, Text, Title } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { HighlightedCode } from '../../../components/HighlightedCode.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import { Route as dataSourcesRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources.tsx'
import { Route as backendRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/backend.tsx'
import { docsLink } from '../../../utils/docs.ts'
import { ApiEventAuthentication } from './ApiEventAuthentication.tsx'
import { BACKEND_SDKS } from './backendSdks.ts'
import type { BackendSdk } from './backendSdks.ts'
import { OwnSourceLogo } from './DataSourceLogo.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

export function BackendSourcePage() {
  const { workspaceId } = backendRoute.useParams()
  const { t } = useTranslation()
  const apiUrl = new URL('/api', window.location.origin).href

  return (
    <SettingsFrame
      workspaceId={workspaceId}
      trail={
        <AnchorLink to={dataSourcesRoute.to} params={{ workspaceId }}>
          {t(($) => $.settings.dataSources.title)}
        </AnchorLink>
      }
      logo={<OwnSourceLogo source="backend" />}
      title={t(($) => $.settings.dataSources.backend)}
    >
      {() => (
        <Stack gap="xl">
          <Text variant="description">{t(($) => $.settings.dataSources.backendDescription)}</Text>
          <ApiEventAuthentication workspaceId={workspaceId} />
          <Tabs defaultValue="node" keepMounted={false}>
            <Tabs.List aria-label={t(($) => $.settings.dataSources.backendSdks)}>
              {BACKEND_SDKS.map((sdk) => (
                <Tabs.Tab key={sdk.id} value={sdk.id}>
                  {sdk.label}
                </Tabs.Tab>
              ))}
            </Tabs.List>
            {BACKEND_SDKS.map((sdk) => (
              <Tabs.Panel key={sdk.id} value={sdk.id} pt="md">
                <SdkGuide sdk={sdk} apiUrl={apiUrl} />
              </Tabs.Panel>
            ))}
          </Tabs>
        </Stack>
      )}
    </SettingsFrame>
  )
}

function SdkGuide({ sdk, apiUrl }: { sdk: BackendSdk; apiUrl: string }) {
  const { t } = useTranslation()

  return (
    <Stack gap="lg">
      <Stack gap="xs">
        <Title order={2}>{t(($) => $.settings.dataSources.sdkInstall)}</Title>
        <Text>{t(($) => $.settings.dataSources.sdkInstallInstructions)}</Text>
        <Anchor href={docsLink(sdk.docs)} target="_blank" rel="noreferrer">
          {t(($) => $.settings.dataSources.sdkDocs, { language: sdk.label })}
        </Anchor>
      </Stack>
      <Stack gap="xs">
        <Title order={2}>{t(($) => $.settings.dataSources.sdkSendEvent)}</Title>
        <Text>{t(($) => $.settings.dataSources.sdkSendEventInstructions)}</Text>
        <HighlightedCode
          code={sdk.sample(apiUrl)}
          language={sdk.language}
          copyLabel={t(($) => $.settings.dataSources.copySampleCode)}
        />
        <Text>{t(($) => $.settings.dataSources.apiSampleVerification)}</Text>
      </Stack>
    </Stack>
  )
}
