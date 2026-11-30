import { Button, Group, Menu } from '@mantine/core'
import type { ButtonProps } from '@mantine/core'
import { IconChevronDown, IconRefresh } from '@tabler/icons-react'
import { useIsFetching, useQueryClient } from '@tanstack/react-query'
import type { QueryKey } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

export function TableActions({
  queryKey,
  children,
  size = 'xs',
}: {
  queryKey: QueryKey
  children?: ReactNode
  size?: ButtonProps['size']
}) {
  const { t } = useTranslation()
  const client = useQueryClient()
  const filter = { queryKey, exact: true }
  const fetching = useIsFetching(filter)
  return (
    <Group justify="flex-end" ml="auto">
      <Menu position="bottom-end" withArrow keepMounted>
        <Menu.Target>
          <Button variant="default" size={size} rightSection={<IconChevronDown size={14} />}>
            {t(($) => $.table.actions)}
          </Button>
        </Menu.Target>
        <Menu.Dropdown>
          <Menu.Item
            leftSection={<IconRefresh size={16} />}
            disabled={fetching > 0}
            onClick={() => void client.refetchQueries(filter)}
          >
            {t(($) => $.table.refresh)}
          </Menu.Item>
          {children}
        </Menu.Dropdown>
      </Menu>
    </Group>
  )
}
