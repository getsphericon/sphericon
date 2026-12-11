import { Autocomplete, Group, TextInput } from '@mantine/core'
import { MantineValueEditor } from '@react-querybuilder/mantine'
import type { MantineValueEditorProps } from '@react-querybuilder/mantine'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import {
  leafKindOf,
  namedOperator,
  orderFields,
  propertyValue,
  propertyValueOf,
} from './condition.ts'
import { EventCountEditor } from './EventCountEditor.tsx'
import { isPresence } from './fieldOperators.ts'
import { OrderCountEditor } from './OrderCountEditor.tsx'
import { OrderRevenueEditor } from './OrderRevenueEditor.tsx'
import type { ValueEditorContext } from './valueEditorContext.ts'

// ConditionValueEditor is the builder's value editor, by the kind of leaf its field edits: an event
// test edits its count and window, a property test (of the triggering Event, an awaited one or an
// HTTP step's response) its key and the value its test compares with, and every other leaf keeps
// the Mantine editor.
export function ConditionValueEditor(props: MantineValueEditorProps) {
  let editor: ReactNode
  switch (leafKindOf(props.field)) {
    case 'event':
      editor = <EventCountEditor {...props} />
      break
    case 'order':
      // The last Order's value is a moment, edited as a birthday's is.
      if (props.field === orderFields.count) {
        editor = <OrderCountEditor {...props} />
      } else if (props.field === orderFields.revenue) {
        editor = <OrderRevenueEditor {...props} />
      } else {
        editor = <MantineValueEditor {...props} />
      }
      break
    case 'property':
      editor = <PropertyEditor {...props} />
      break
    case 'attribute':
    case 'birthday':
    case 'channelState':
    case 'customField':
    case 'engagementTracking':
    case 'sentBy':
    case 'stepMessage':
    case 'tag':
    case undefined:
      editor = <MantineValueEditor {...props} />
      break
  }
  return editor
}

// PropertyEditor edits the key of the Event's property in an input of its own, with the keys the
// builder suggests, then the value its test compares with; a presence test compares with none. A
// blank key stays blank and is marked required.
function PropertyEditor(props: MantineValueEditorProps) {
  const { t } = useTranslation()
  const context: ValueEditorContext = props.context ?? {}
  const { key, value } = propertyValue(props.value)
  return (
    <Group gap="xs" wrap="nowrap" align="flex-start">
      {context.propertyKeys === undefined || context.propertyKeys.length === 0 ? (
        <TextInput
          aria-label={t(($) => $.segments.propertyKeyLabel)}
          placeholder={t(($) => $.segments.propertyKeyLabel)}
          value={key}
          error={key === '' ? t(($) => $.validation.required) : undefined}
          onChange={(event) =>
            props.handleOnChange(propertyValueOf(event.currentTarget.value, value))
          }
        />
      ) : (
        <Autocomplete
          aria-label={t(($) => $.segments.propertyKeyLabel)}
          placeholder={t(($) => $.segments.propertyKeyLabel)}
          data={[...context.propertyKeys]}
          value={key}
          error={key === '' ? t(($) => $.validation.required) : undefined}
          onChange={(next) => props.handleOnChange(propertyValueOf(next, value))}
        />
      )}
      {isPresence(props.operator) ? null : (
        <PropertyValueEditor {...props} propertyKey={key} value={value} />
      )}
    </Group>
  )
}

// PropertyValueEditor edits the value a property's test compares with: for a text test of a key the
// builder offers values for (ValueEditorContext), free text with those values as suggestions, else
// the Mantine editor.
function PropertyValueEditor(props: MantineValueEditorProps & { propertyKey: string }) {
  const { propertyKey, value, ...rest } = props
  const context: ValueEditorContext = rest.context ?? {}
  const offered = context.propertyValues?.[propertyKey]
  const change = (next: unknown) => rest.handleOnChange(propertyValueOf(propertyKey, next))
  if (offered !== undefined && namedOperator(rest.operator)?.kind === 'text') {
    return (
      <Autocomplete
        aria-label={rest.title}
        data={[...offered]}
        value={typeof value === 'string' ? value : ''}
        onChange={change}
      />
    )
  }
  return <MantineValueEditor {...rest} value={value} handleOnChange={change} />
}
