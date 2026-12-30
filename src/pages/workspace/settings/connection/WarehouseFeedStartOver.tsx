import { Menu } from '@mantine/core'
import { IconRefresh } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import { Icon } from '../../../../components/Icon.tsx'
import { useSiteWarehouseFeedsStartOver } from '../../../../generated/site-orval/site-warehouse-feeds/site-warehouse-feeds.ts'
import { useConfirmation } from '../../../../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../../../../hooks/useMutationFeedback.ts'

// The action that has a Warehouse feed load everything again, for example after somebody dropped a table. It asks first:
// nothing takes the load back, and the customer's database needs room for a second copy meanwhile.
export function WarehouseFeedStartOver({
  workspaceId,
  connectionId,
  paused,
}: {
  workspaceId: string
  connectionId: string
  paused: boolean
}) {
  const { t } = useTranslation()
  const confirm = useConfirmation()
  const feedback = useMutationFeedback()
  const startOver = useSiteWarehouseFeedsStartOver({
    mutation: {
      onSuccess: () => feedback.success(t(($) => $.settings.warehouseFeed.startOver.loading)),
      onError: (error) =>
        feedback.error(
          error,
          t(($) => $.settings.warehouseFeed.startOver.error),
        ),
    },
  })
  return (
    <Menu.Item
      leftSection={<Icon icon={IconRefresh} />}
      disabled={paused || startOver.isPending}
      onClick={() =>
        confirm({
          title: t(($) => $.settings.warehouseFeed.startOver.title),
          description: t(($) => $.settings.warehouseFeed.startOver.description),
          confirmLabel: t(($) => $.settings.warehouseFeed.startOver.action),
          onConfirm: () => startOver.mutate({ workspaceId, connectionId }),
        })
      }
    >
      {t(($) => $.settings.warehouseFeed.startOver.action)}
    </Menu.Item>
  )
}
