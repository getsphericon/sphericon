import { Button, Group, Menu } from '@mantine/core'
import type { ButtonProps } from '@mantine/core'
import { IconBraces } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import { Icon } from './Icon.tsx'
import { PropertyTagInsert } from './PropertyTagInsert.tsx'

// MergeTagMenu offers the merge tags a text binds and inserts the one picked: those it binds by
// name in a menu, and a property of an Event or a response it binds by the property's name
// (PropertyTagInsert, shown only when it binds one). Both are buttons of one look, disabled while
// there is nothing to insert into yet, and of the size of the row they sit in (compact in a message
// editor's row of actions, as email's).
export function MergeTagMenu({
  tags,
  sources,
  disabled = false,
  size = 'sm',
  onInsert,
}: {
  tags: readonly string[]
  sources: readonly string[]
  disabled?: boolean
  size?: ButtonProps['size']
  onInsert: (tag: string) => void
}) {
  const { t } = useTranslation()
  return (
    <Group gap="xs">
      <Menu>
        <Menu.Target>
          <Button
            variant="default"
            size={size}
            leftSection={<Icon icon={IconBraces} />}
            disabled={disabled}
          >
            {t(($) => $.mergeTagMenu.insert)}
          </Button>
        </Menu.Target>
        <Menu.Dropdown>
          {tags.map((tag) => (
            <Menu.Item key={tag} onClick={() => onInsert(tag)}>
              {tag}
            </Menu.Item>
          ))}
        </Menu.Dropdown>
      </Menu>
      <PropertyTagInsert sources={sources} disabled={disabled} size={size} onInsert={onInsert} />
    </Group>
  )
}
