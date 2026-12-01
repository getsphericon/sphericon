import { Button, Group, Menu } from '@mantine/core'

import { PropertyTagInsert } from './PropertyTagInsert.tsx'

// MergeTagMenu offers the merge tags a text binds and inserts the one picked: those it binds by
// name in a menu, and a property of an Event or a response it binds by the property's name
// (PropertyTagInsert, shown only when it binds one). Both are buttons of one look, disabled while
// there is nothing to insert into yet.
export function MergeTagMenu({
  label,
  tags,
  sources,
  disabled = false,
  onInsert,
}: {
  label: string
  tags: readonly string[]
  sources: readonly string[]
  disabled?: boolean
  onInsert: (tag: string) => void
}) {
  return (
    <Group gap="xs">
      <Menu>
        <Menu.Target>
          <Button variant="default" size="xs" disabled={disabled}>
            {label}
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
      <PropertyTagInsert sources={sources} disabled={disabled} onInsert={onInsert} />
    </Group>
  )
}
