import { Button, Group, Modal } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useTranslation } from 'react-i18next'

import { parseSchema } from '../../../../forms/schemaForm.ts'
import { ProviderSetup } from '../../../../generated/site-orval/models.ts'
import type {
  ConnectionDetails,
  SiteProviderCatalogEntry,
} from '../../../../generated/site-orval/models.ts'
import { ConnectionActions } from './ConnectionActions.tsx'
import { OAuthConnectionForm } from './OAuthConnectionForm.tsx'
import { useStartAuthorization } from './useStartAuthorization.ts'

// What can be done with a Connection, in the header of its page: authorizing it again, and the menu of
// its account's actions. `entry` is undefined for a Provider the catalog does not list.
export function ConnectionAccountSettings({
  workspaceId,
  connection,
  entry,
  canManage,
  onDelete,
}: {
  workspaceId: string
  connection: ConnectionDetails
  entry: Pick<SiteProviderCatalogEntry, 'setup' | 'accountSchema'> | undefined
  canManage: boolean
  onDelete: () => void
}) {
  const { t } = useTranslation()
  const oauthSchema = entry?.setup === ProviderSetup.oauth ? entry.accountSchema : undefined
  const authorization = useStartAuthorization({ workspaceId })
  const [editingOAuth, oauthEditor] = useDisclosure()
  // With more settings than the account itself, they are asked for before leaving.
  const reauthorize = (schema: string) => {
    if (Object.keys(parseSchema(schema).properties ?? {}).length > 1) {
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
    <>
      <Group gap="xs">
        {canManage && oauthSchema !== undefined && connection.canChangeAuthorization && (
          <Button
            variant="default"
            loading={authorization.isPending}
            onClick={() => reauthorize(oauthSchema)}
          >
            {t(($) => $.settings.connectionOAuth.reauthorize)}
          </Button>
        )}
        <ConnectionActions
          workspaceId={workspaceId}
          connection={connection}
          canManage={canManage}
          canCheck={connection.canCheck}
          menuLabel={t(($) => $.settings.sendingProviders.account.actions)}
          {...(oauthSchema !== undefined && { onReauthorize: () => reauthorize(oauthSchema) })}
          onDelete={onDelete}
        />
      </Group>
      {oauthSchema !== undefined && (
        <Modal
          opened={editingOAuth}
          onClose={oauthEditor.close}
          title={t(($) => $.settings.connectionOAuth.reauthorize)}
        >
          <OAuthConnectionForm
            workspaceId={workspaceId}
            providerId={connection.providerId}
            accountSchema={oauthSchema}
            connectionId={connection.id}
            keepSettings={connection.oauthMetadata?.hasAuthorization === true}
            draft={{ name: connection.name, account: connection.oauthMetadata?.account ?? '' }}
            onCancel={oauthEditor.close}
          />
        </Modal>
      )}
    </>
  )
}
