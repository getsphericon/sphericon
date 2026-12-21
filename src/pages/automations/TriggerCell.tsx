import { Group, Text, ThemeIcon, Tooltip, VisuallyHidden } from '@mantine/core'
import { IconBolt, IconCalendarEvent, IconUsersGroup } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { EventActionCell } from '../../components/EventActionName.tsx'
import { isBehind } from '../../components/segments/pinnedVersion.ts'
import { SegmentName } from '../../components/segments/SegmentName.tsx'
import type { AutomationTrigger } from '../../generated/site-orval/models.ts'
import { getSiteCustomFieldsListQueryOptions } from '../../generated/site-orval/site-custom-fields/site-custom-fields.ts'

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
    ...getSiteCustomFieldsListQueryOptions(workspaceId),
    enabled: field.kind === 'customField',
  })
  if (field.kind === 'birthday') {
    return t(($) => $.automations.date.birthday)
  }
  return catalogue.data?.items.find((f) => f.key === field.key)?.name ?? field.key
}

// The Segment a Segment entry Trigger observes: its current name and archived mark, the version
// pinned at Publish (none in a draft) and, when the Segment has since saved a newer one, that it has.
function SegmentCell({ trigger }: { trigger: Extract<AutomationTrigger, { kind: 'segment' }> }) {
  const { t } = useTranslation()
  const pinned = trigger.segmentVersion
  return (
    <Group gap="xs" wrap="nowrap">
      <SegmentName segment={trigger.segment} />
      {pinned !== null && (
        <Text span inherit c="dimmed">
          {isBehind(pinned, trigger.segment.version)
            ? t(($) => $.automations.segment.cellNewer, { version: pinned })
            : t(($) => $.automations.segment.cellVersion, { version: pinned })}
        </Text>
      )}
    </Group>
  )
}

// TriggerCell is what enrolls Contacts, after the icon of its kind: an Event as the two-line Event
// cell, a date as the name of its Contact field and a Segment by its current name, the version a live
// version pinned and a mark when the Segment has a newer one.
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
  if (trigger.kind === 'segment') {
    return <SegmentCell trigger={trigger} />
  }
  return (
    <Text span inherit>
      <DateFieldName field={trigger.field} workspaceId={workspaceId} />
    </Text>
  )
}
