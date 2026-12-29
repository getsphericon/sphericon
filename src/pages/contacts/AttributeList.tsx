import { DataList, Group } from '@mantine/core'
import type { ReactNode } from 'react'

export interface Attribute {
  label: string
  value: string
  icon?: ReactNode
}

// The attributes of a Contact as a Mantine DataList, a label beside its value; an attribute the
// Contact has none of shows a hyphen (docs/standards/ui.md, "Empty states"). The labels are wider
// than the default, for the key of a Custom field.
export function AttributeList({ rows }: { rows: Attribute[] }) {
  return (
    <DataList labelWidth={160}>
      {rows.map(({ label, value, icon }) => (
        <DataList.Item key={label}>
          <DataList.ItemLabel>{label}</DataList.ItemLabel>
          <DataList.ItemValue>
            {icon ? (
              <Group gap="xs">
                {icon}
                {value}
              </Group>
            ) : (
              value || '-'
            )}
          </DataList.ItemValue>
        </DataList.Item>
      ))}
    </DataList>
  )
}
