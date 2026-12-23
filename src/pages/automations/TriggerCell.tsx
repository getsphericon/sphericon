import { Group, Text, ThemeIcon, Tooltip, VisuallyHidden } from '@mantine/core'
import { IconBolt, IconCalendarEvent } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { EventActionCell } from '../../components/EventActionName.tsx'
import { Icon } from '../../components/Icon.tsx'
import type { AutomationTrigger } from '../../generated/site-orval/models.ts'
import { getSiteCustomFieldsListQueryOptions } from '../../generated/site-orval/site-custom-fields/site-custom-fields.ts'

// TriggerKindIcon is the kind of a Trigger as a dimmed icon with its name in a
// tooltip and, hidden, in the text.
function TriggerKindIcon({ kind }: { kind: AutomationTrigger['kind'] }) {
  const { t } = useTranslation()
  const Glyph = { event: IconBolt, date: IconCalendarEvent }[kind]
  const name = t(($) => $.automations.triggerKind[kind])
  return (
    <Tooltip label={name}>
      <ThemeIcon variant="transparent" c="dimmed" size="sm">
        <Icon icon={Glyph} />
        <VisuallyHidden>{name}</VisuallyHidden>
      </ThemeIcon>
    </Tooltip>
  )
}

// The Contact field a date Trigger waits for: the birthday, or a Custom field by its name in the
// catalogue (its key until the catalogue is read or when it no longer holds the field).
function DateFieldName({
  field,
  workspaceId,
}: {
  field: Extract<AutomationTrigger, { kind: 'date' }>['field']
  workspaceId: string
}) {
  const { t } = useTranslation()
  const catalogue = useQuery({
    ...getSiteCustomFieldsListQueryOptions(workspaceId),
    enabled: field.kind === 'customField',
  })
  if (field.kind === 'birthday') {
    return t(($) => $.automations.date.birthday)
  }
  return catalogue.data?.items.find((f) => f.key === field.key)?.name ?? field.key
}

// TriggerCell is what enrolls Contacts, after the icon of its kind: an Event as the two-line Event
// cell, a date as the name of its Contact field.
export function TriggerCell({
  trigger,
  workspaceId,
}: {
  trigger: AutomationTrigger
  workspaceId: string
}) {
  return (
    <Group gap="xs" wrap="nowrap">
      <TriggerKindIcon kind={trigger.kind} />
      <TriggerDetail trigger={trigger} workspaceId={workspaceId} />
    </Group>
  )
}

// What the Trigger names, by its kind.
function TriggerDetail({
  trigger,
  workspaceId,
}: {
  trigger: AutomationTrigger
  workspaceId: string
}) {
  if (trigger.kind === 'event') {
    return <EventActionCell action={trigger.selection.action} />
  }
  return (
    <Text span inherit>
      <DateFieldName field={trigger.field} workspaceId={workspaceId} />
    </Text>
  )
}
