import { Group, Text, ThemeIcon, Tooltip, VisuallyHidden } from '@mantine/core'
import { IconBolt, IconCalendarEvent, IconUsersGroup } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { EventActionCell } from '../../components/EventActionName.tsx'
import { siteCustomFieldsListOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import type { AutomationTrigger } from '../../generated/site/types.gen.ts'

// TriggerKindIcon is the kind of a Trigger as a dimmed icon with its name in a
// tooltip and, hidden, in the text.
function TriggerKindIcon({ kind }: { kind: AutomationTrigger['kind'] }) {
  const { t } = useTranslation()
  const Icon = { event: IconBolt, date: IconCalendarEvent, segment: IconUsersGroup }[kind]
  const name = t(($) => $.automations.triggerKind[kind])
  return (
    <Tooltip label={name}>
      <ThemeIcon variant="transparent" c="dimmed" size="sm">
        <Icon size={16} stroke={1.5} aria-hidden />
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
    ...siteCustomFieldsListOptions({ path: { workspaceId } }),
    enabled: field.kind === 'customField',
  })
  if (field.kind === 'birthday') {
    return t(($) => $.automations.date.birthday)
  }
  return catalogue.data?.items.find((f) => f.key === field.key)?.name ?? field.key
}

// TriggerCell is what enrolls Contacts, after the icon of its kind: an Event as the two-line Event
// cell, a date as the name of its Contact field and a Segment by its reviewed name.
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
      {trigger.kind === 'event' ? (
        <EventActionCell action={trigger.selection.action} />
      ) : (
        <Text span inherit>
          {trigger.kind === 'segment' ? (
            trigger.segmentName
          ) : (
            <DateFieldName field={trigger.field} workspaceId={workspaceId} />
          )}
        </Text>
      )}
    </Group>
  )
}
