import { Anchor, Menu } from '@mantine/core'

// MergeTagMenu lists the merge tags a text binds, by name, and inserts the one picked.
export function MergeTagMenu({
  label,
  tags,
  onInsert,
}: {
  label: string
  tags: readonly string[]
  onInsert: (tag: string) => void
}) {
  return (
    <Menu>
      <Menu.Target>
        <Anchor component="button" type="button" size="sm">
          {label}
        </Anchor>
      </Menu.Target>
      <Menu.Dropdown>
        {tags.map((tag) => (
          <Menu.Item key={tag} onClick={() => onInsert(tag)}>
            {tag}
          </Menu.Item>
        ))}
      </Menu.Dropdown>
    </Menu>
  )
}
