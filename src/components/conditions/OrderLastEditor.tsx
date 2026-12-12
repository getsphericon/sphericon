import { Group } from '@mantine/core'
import { MantineValueEditor } from '@react-querybuilder/mantine'
import type { MantineValueEditorProps } from '@react-querybuilder/mantine'

import type { ConditionDraft } from './condition.ts'
import { orderLast, orderLastOf } from './condition.ts'
import { LineFilterButton } from './LineFilterButton.tsx'
import type { ValueEditorContext } from './valueEditorContext.ts'

// OrderLastEditor is the value editor of the last Order's placement (ADR 0162): the moment or the
// days its operator tests, edited as a birthday's is, and the filter of the lines of the Orders
// it reads. The rule's value holds both; the Mantine editor sees only the moment.
export function OrderLastEditor(props: MantineValueEditorProps) {
  const context: ValueEditorContext = props.context ?? {}
  const last = orderLast(props.value)
  return (
    <Group gap="xs" wrap="nowrap">
      <MantineValueEditor
        {...props}
        value={last.when}
        handleOnChange={(when: unknown) => props.handleOnChange(orderLastOf(when, last.filter))}
      />
      <LineFilterButton
        context={context}
        filter={last.filter}
        onChange={(filter: ConditionDraft) => props.handleOnChange(orderLastOf(last.when, filter))}
      />
    </Group>
  )
}
