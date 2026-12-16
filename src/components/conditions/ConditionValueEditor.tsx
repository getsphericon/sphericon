import { Autocomplete, Button, Group, Modal, Select, Stack, Text, TextInput } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import type { MantineValueEditorProps } from '@react-querybuilder/mantine'
import { IconFilter } from '@tabler/icons-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import {
  elementFilterDraft,
  elementPropertyField,
  elementValueField,
  leafKindOf,
  listOperator,
  namedOperator,
  orderMeasureOf,
  propertyValue,
  propertyValueOf,
} from './condition.ts'
import { ErrorLine } from './ErrorLine.tsx'
import { EventCountEditor } from './EventCountEditor.tsx'
import { isPresence } from './fieldOperators.ts'
import { OrderCountEditor } from './OrderCountEditor.tsx'
import { OrderLastEditor } from './OrderLastEditor.tsx'
import { OrderRevenueEditor } from './OrderRevenueEditor.tsx'
import { PlainValueEditor } from './PlainValueEditor.tsx'
import { ruleErrors } from './ruleErrors.ts'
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
      editor = <OrderEditor {...props} />
      break
    case 'property':
      editor =
        props.field === elementValueField ? (
          <PlainValueEditor {...props} error={ruleErrors(props.validation).rest} />
        ) : (
          <PropertyEditor {...props} />
        )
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
      editor = <PlainValueEditor {...props} error={ruleErrors(props.validation).rest} />
      break
  }
  return editor
}

// OrderEditor is the editor of an order field, by the measure it edits.
function OrderEditor(props: MantineValueEditorProps) {
  let editor: ReactNode
  switch (orderMeasureOf(props.field)) {
    case 'count':
      editor = <OrderCountEditor {...props} />
      break
    case 'revenue':
      editor = <OrderRevenueEditor {...props} />
      break
    case 'last':
      editor = <OrderLastEditor {...props} />
      break
    case undefined:
      editor = <PlainValueEditor {...props} error={ruleErrors(props.validation).rest} />
      break
  }
  return editor
}

// PropertyEditor edits the key of the Event's property in an input of its own, with the keys the
// builder suggests, then the value its test compares with; a presence test compares with none. A
// blank key stays blank. The key's error shows at its input and any other at the value's, or at the
// key's while there is no value.
function PropertyEditor(props: MantineValueEditorProps) {
  const { t } = useTranslation()
  const context: ValueEditorContext = props.context ?? {}
  const { key, value } = propertyValue(props.value)
  const keyLabel =
    props.field === elementPropertyField
      ? t(($) => $.conditions.elementPropertyName)
      : t(($) => $.segments.propertyKeyLabel)
  const presence = isPresence(props.operator)
  const filterPath = 'test.filter'
  const errors = ruleErrors(props.validation, ['key', filterPath])
  const keyError = errors.at('key') ?? (presence ? errors.rest : undefined)
  const keys = context.propertyKeys ?? []
  let keyEditor: ReactNode
  if (keys.length === 0) {
    keyEditor = (
      <TextInput
        aria-label={keyLabel}
        placeholder={keyLabel}
        value={key}
        error={keyError}
        onChange={(event) =>
          props.handleOnChange(propertyValueOf(event.currentTarget.value, value))
        }
      />
    )
  } else if (context.onlyPropertyKeys === true) {
    keyEditor = (
      <Select
        aria-label={keyLabel}
        placeholder={keyLabel}
        data={[...keys]}
        value={key === '' ? null : key}
        allowDeselect={false}
        error={keyError}
        onChange={(next) => props.handleOnChange(propertyValueOf(next ?? '', value))}
      />
    )
  } else {
    keyEditor = (
      <Autocomplete
        aria-label={keyLabel}
        placeholder={keyLabel}
        data={[...keys]}
        value={key}
        error={keyError}
        onChange={(next) => props.handleOnChange(propertyValueOf(next, value))}
      />
    )
  }
  let valueEditor: ReactNode
  if (props.operator === listOperator) {
    valueEditor = <ElementFilterButton {...props} propertyKey={key} value={value} />
  } else if (!presence) {
    valueEditor = (
      <PropertyValueEditor {...props} propertyKey={key} value={value} error={errors.rest} />
    )
  }
  return (
    <Group gap="xs" wrap="nowrap" align="flex-start">
      {keyEditor}
      {valueEditor}
    </Group>
  )
}

// PropertyValueEditor edits the value a property's test compares with: for a text test of a key the
// builder offers values for (ValueEditorContext), free text with those values as suggestions, else
// the Mantine editor.
function PropertyValueEditor(
  props: MantineValueEditorProps & { propertyKey: string; error: string | undefined },
) {
  const { propertyKey, value, error, ...rest } = props
  const context: ValueEditorContext = rest.context ?? {}
  const offered = context.propertyValues?.[propertyKey]
  const change = (next: unknown) => rest.handleOnChange(propertyValueOf(propertyKey, next))
  if (offered !== undefined && namedOperator(rest.operator)?.kind === 'text') {
    return (
      <Autocomplete
        aria-label={rest.title}
        data={[...offered]}
        value={typeof value === 'string' ? value : ''}
        error={error}
        onChange={change}
      />
    )
  }
  return <PlainValueEditor {...rest} value={value} handleOnChange={change} error={error} />
}

// ElementFilterButton opens the tests that share a single element of this list.
function ElementFilterButton(props: MantineValueEditorProps & { propertyKey: string }) {
  const { t } = useTranslation()
  const [opened, { open, close }] = useDisclosure(false)
  const context: ValueEditorContext = props.context ?? {}
  const { elementFilterEditor: Editor, workspaceId } = context
  if (Editor === undefined || workspaceId === undefined) {
    return null
  }
  const filter = elementFilterDraft(props.value)
  const errors = ruleErrors(props.validation, ['key'])
  const title = t(($) => $.conditions.elementFilterTitle)
  return (
    <Stack gap={0}>
      <Button variant="subtle" leftSection={<IconFilter size={16} />} onClick={open}>
        {filter.entries.length === 0
          ? t(($) => $.conditions.elementFilterButton)
          : t(($) => $.conditions.elementFilterTests, { count: filter.entries.length })}
      </Button>
      {opened ? null : <ErrorLine message={errors.rest} />}
      <Modal opened={opened} onClose={close} size="xl" title={title}>
        <Stack>
          <Text variant="description">{t(($) => $.conditions.elementFilterDescription)}</Text>
          <Editor
            workspaceId={workspaceId}
            label={title}
            value={filter}
            onChange={(draft) => props.handleOnChange(propertyValueOf(props.propertyKey, draft))}
            errors={errors.under('test.filter')}
          />
          <Group justify="flex-end">
            <Button onClick={close}>{t(($) => $.segments.lineFilterDone)}</Button>
          </Group>
        </Stack>
      </Modal>
    </Stack>
  )
}
