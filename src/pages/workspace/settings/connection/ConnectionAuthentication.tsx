import { Code, List, Stack, Text, Title } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { ProviderSetup } from '../../../../generated/site-orval/models.ts'
import type {
  ConnectionDetails,
  SiteProviderCatalogEntry,
} from '../../../../generated/site-orval/models.ts'

// How the Connection holds its account. `oauthMethod` says who authorizes it, in the words of the
// page it is on.
export function ConnectionAuthentication({
  connection,
  entry,
  oauthMethod,
}: {
  connection: ConnectionDetails
  // `dataSource` is left out where the account's data is no part of the page.
  entry: Pick<SiteProviderCatalogEntry, 'displayName' | 'setup' | 'dataSource'>
  oauthMethod?: string
}) {
  const { t } = useTranslation()
  const metadata = connection.oauthMetadata
  const oauth = entry.setup === ProviderSetup.oauth || Boolean(metadata)
  // An account no Member authorizes and whose settings the Workspace does not hold has nothing to say.
  if (!oauth && !connection.canChangeAuthorization) {
    return null
  }
  return (
    <Stack gap="xs">
      <Title order={2}>{t(($) => $.settings.dataSources.authentication)}</Title>
      {oauth ? (
        <>
          <Text>{oauthMethod ?? t(($) => $.settings.store.oauthMethod)}</Text>
          {metadata && (
            <Text>{t(($) => $.settings.store.oauthAccount, { account: metadata.account })}</Text>
          )}
          {metadata?.hasAuthorization ? (
            <>
              <Text>{t(($) => $.settings.store.oauthSaved)}</Text>
              {metadata.grantedScopes.length > 0 ? (
                <>
                  <Title order={3}>{t(($) => $.settings.store.grantedPermissions)}</Title>
                  <List size="sm">
                    {metadata.grantedScopes.map((scope) => (
                      <List.Item key={scope}>
                        <Code>{scope}</Code>
                      </List.Item>
                    ))}
                  </List>
                </>
              ) : (
                <Text>{t(($) => $.settings.store.noPermissionsReported)}</Text>
              )}
            </>
          ) : (
            <Text>{t(($) => $.settings.store.oauthRequired)}</Text>
          )}
        </>
      ) : (
        <Text>{t(($) => $.settings.store.accountCredentials)}</Text>
      )}
      {(entry.dataSource?.subscriptionTopics.length ?? 0) > 0 && (
        <Text>
          {t(($) => $.settings.store.topicCallbackVerification, { provider: entry.displayName })}
        </Text>
      )}
    </Stack>
  )
}
