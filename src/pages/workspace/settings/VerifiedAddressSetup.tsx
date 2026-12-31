import { Anchor, Code, List, Stack, Text, Title } from '@mantine/core'
import { Trans, useTranslation } from 'react-i18next'

import { HighlightedCode } from '../../../components/HighlightedCode.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
// A test of the external API sends this very body (contacts_unverified_warning_test.go).
import sample from '../../../examples/verify-address.json' with { type: 'json' }
import type { SiteWorkspaceResource } from '../../../generated/site-orval/models.ts'
import { Route as privacyRoute } from '../../../routes/workspaces/$workspaceId/settings/privacy.tsx'
import { docsLink } from '../../../utils/docs.ts'
import { apiCurlCommand } from './apiSample.ts'

// How a site that verifies addresses itself says so (ADR 0428): register, verify, tell us, with the
// request of the last step. `fromBrowser` is for a source with a public key, whose word is ignored.
export function VerifiedAddressSetup({
  workspace,
  fromBrowser = false,
}: {
  workspace: SiteWorkspaceResource
  fromBrowser?: boolean
}) {
  const { t } = useTranslation()
  const title = t(($) => $.settings.verifiedAddressSetup.title)

  return (
    <Stack component="section" aria-label={title} gap="xs">
      <Title order={2}>{title}</Title>
      <Text>
        <Trans
          t={t}
          i18nKey={($) => $.settings.verifiedAddressSetup.rule}
          components={{
            privacy: <AnchorLink to={privacyRoute.to} params={{ workspaceId: workspace.id }} />,
          }}
        />
      </Text>
      <List type="ordered">
        <List.Item>{t(($) => $.settings.verifiedAddressSetup.register)}</List.Item>
        <List.Item>{t(($) => $.settings.verifiedAddressSetup.verify)}</List.Item>
        <List.Item>
          <Trans
            t={t}
            i18nKey={($) => $.settings.verifiedAddressSetup.tell}
            components={{ code: <Code /> }}
          />
        </List.Item>
      </List>
      {fromBrowser && (
        <Text>
          <Trans
            t={t}
            i18nKey={($) => $.settings.verifiedAddressSetup.browser}
            components={{ code: <Code /> }}
          />
        </Text>
      )}
      <Title order={3}>{t(($) => $.settings.verifiedAddressSetup.sampleTitle)}</Title>
      <Text>
        <Trans
          t={t}
          i18nKey={($) => $.settings.verifiedAddressSetup.sample}
          components={{ code: <Code /> }}
        />
      </Text>
      <HighlightedCode
        code={apiCurlCommand(`${workspace.apiUrl}/contacts/batch`, sample)}
        language="bash"
        copyLabel={t(($) => $.settings.verifiedAddressSetup.copySample)}
      />
      <Anchor href={docsLink('guide-verified-address')} target="_blank" rel="noreferrer">
        {t(($) => $.guides['guide-verified-address'])}
      </Anchor>
    </Stack>
  )
}
