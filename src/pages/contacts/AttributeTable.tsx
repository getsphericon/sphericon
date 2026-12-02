import { Group, Table, Text } from '@mantine/core'
import type { ReactNode } from 'react'

interface Attribute {
  label: string
  value: string
  action?: ReactNode
  icon?: ReactNode
}

// A label beside its value, one row per attribute; an attribute the Contact has none of shows a
// dash.
export function AttributeTable({ rows }: { rows: Attribute[] }) {
  return (
    <Table variant="vertical" layout="fixed" withTableBorder>
      <Table.Tbody>
        {rows.map(({ label, value, icon, action }) => (
          <Table.Tr key={label}>
            <Table.Th w={{ base: 80, sm: 160 }}>{label}</Table.Th>
            <Table.Td>
              <Group gap="xs">
                {icon}
                <Text size="sm">{value || '—'}</Text>
                {action}
              </Group>
            </Table.Td>
          </Table.Tr>
        ))}
      </Table.Tbody>
    </Table>
  )
}
