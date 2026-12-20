import { Badge, Button, DataList, Group } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { SiteIntegrationResource } from '../../../generated/site/types.gen.ts'
import { ProviderLimitForm } from '../ProviderLimitModal.tsx'
import { ProviderLimitStatus } from '../ProviderLimitStatus.tsx'
import { useSenderActions } from '../useSenderActions.ts'
import { Setting } from './Setting.tsx'

// What a sender's modal sets besides its form: whether it is the default of its Channel, and its
// Provider limit, which a pencil opens (docs/standards/ui.md, "Settings").
export function SenderModalSettings({
  workspaceId,
  sender,
  canManage,
}: {
  workspaceId: string
  sender: SiteIntegrationResource
  canManage: boolean
}) {
  const { t } = useTranslation()
  const { makeDefault, isPending } = useSenderActions(workspaceId)
  return (
    <>
      <Group>
        {sender.isDefault && <Badge>{t(($) => $.settings.integrations.default)}</Badge>}
        {!sender.isDefault && canManage && (
          <Button variant="default" loading={isPending} onClick={() => makeDefault(sender.id)}>
            {t(($) => $.settings.integrations.makeDefault)}
          </Button>
        )}
      </Group>
      <DataList>
        <Setting
          label={t(($) => $.settings.integrations.providerLimit.title)}
          value={<ProviderLimitStatus status={sender.providerLimit} />}
          editLabel={canManage ? t(($) => $.settings.integrations.providerLimit.edit) : undefined}
          errorTitle={t(($) => $.settings.integrations.loadError)}
          renderForm={(close) => (
            <ProviderLimitForm workspaceId={workspaceId} id={sender.id} onClose={close} />
          )}
        />
      </DataList>
    </>
  )
}
