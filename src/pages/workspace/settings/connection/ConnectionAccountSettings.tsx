import { Button, Group, Modal, Stack, Title } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useTranslation } from 'react-i18next'

import { parseSchema } from '../../../../forms/schemaForm.ts'
import { ProviderSetup } from '../../../../generated/site-orval/models.ts'
import type {
  ConnectionDetails,
  SiteProviderCatalogEntry,
} from '../../../../generated/site-orval/models.ts'
import type { AccountPage } from '../../../../utils/storeOAuth.ts'
import { ConnectionActions } from './ConnectionActions.tsx'
import { OAuthConnectionForm } from './OAuthConnectionForm.tsx'
import { useStartAuthorization } from './useStartAuthorization.ts'

// What can be done with a Connection on its page: the actions of its account, and authorizing it
// again.
export function ConnectionAccountSettings({
  workspaceId,
  connection,
  entry,
  canManage,
  page,
  onDelete,
}: {
  workspaceId: string
  connection: ConnectionDetails
  entry: Pick<SiteProviderCatalogEntry, 'setup' | 'accountSchema'>
  canManage: boolean
  // Where a renewed authorization returns to.
  page?: AccountPage
  onDelete: () => void
}) {
  const { t } = useTranslation()
  const oauth = entry.setup === ProviderSetup.oauth
  const authorization = useStartAuthorization({ workspaceId, page })
  const [editingOAuth, oauthEditor] = useDisclosure()
  // With more settings than the account itself, they are asked for before leaving.
  const reauthorize = () => {
    if (Object.keys(parseSchema(entry.accountSchema).properties ?? {}).length > 1) {
      oauthEditor.open()
      return
    }
    authorization.start({
      connectionId: connection.id,
      providerId: connection.providerId,
      name: '',
    })
  }
  return (
    <Stack>
      <Title order={2}>{t(($) => $.settings.store.settings)}</Title>
      <Group>
        <ConnectionActions
          workspaceId={workspaceId}
          connection={connection}
          canManage={canManage}
          canCheck={connection.canCheck}
          {...(oauth && { onReauthorize: reauthorize })}
          onDelete={onDelete}
        />
        {canManage && oauth && connection.canChangeAuthorization && (
          <Button variant="default" loading={authorization.isPending} onClick={reauthorize}>
            {t(($) => $.settings.connectionOAuth.reauthorize)}
          </Button>
        )}
      </Group>
      <Modal
        opened={editingOAuth}
        onClose={oauthEditor.close}
        title={t(($) => $.settings.connectionOAuth.reauthorize)}
      >
        <OAuthConnectionForm
          workspaceId={workspaceId}
          providerId={connection.providerId}
          accountSchema={entry.accountSchema}
          connectionId={connection.id}
          page={page}
          keepSettings={connection.oauthMetadata?.hasAuthorization === true}
          draft={{ name: connection.name, account: connection.oauthMetadata?.account ?? '' }}
          onCancel={oauthEditor.close}
        />
      </Modal>
    </Stack>
  )
}
