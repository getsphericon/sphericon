import { Badge, Tooltip } from '@mantine/core'
import type { MantineColor } from '@mantine/core'
import { Fragment } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { useEventActionLabel } from '../hooks/useEventActionLabel.ts'
import { ActionCell, ActionName, ActionOption, ActionTitle } from './ActionName.tsx'

// EventActionName shows an Event action by its words; a system action keeps its code on hover, the
// name the API, segments and webhooks know it by.
export function EventActionName({ action }: { action: string }) {
  return <ActionName action={action} label={useEventActionLabel()(action)} />
}

// EventActionCell shows an Event action in a table's cell (ActionCell): a System event by its words
// with its code under them, a customer's own action by its code with "Custom event" under it.
// `children` replaces the first line, an EventActionTitle in a link.
export function EventActionCell({ action, children }: { action: string; children?: ReactNode }) {
  const { t } = useTranslation()
  return (
    <ActionCell
      action={action}
      label={useEventActionLabel()(action)}
      caption={t(($) => $.activity.customEvent)}
    >
      {children}
    </ActionCell>
  )
}

// EventActionTitle is the first line of an EventActionCell, for a cell that wraps it in a link.
export function EventActionTitle({ action }: { action: string }) {
  return <ActionTitle label={useEventActionLabel()(action)} />
}

// EventActionNames shows several actions in a row, separated by commas.
export function EventActionNames({ actions }: { actions: string[] }) {
  return actions.map((action, index) => (
    <Fragment key={action}>
      {index > 0 ? ', ' : null}
      <EventActionName action={action} />
    </Fragment>
  ))
}

// EventActionBadge is an action as a badge, the code on hover as EventActionName's.
export function EventActionBadge({ action, color }: { action: string; color: MantineColor }) {
  const label = useEventActionLabel()(action)
  const badge = (
    <Badge variant="outline" color={color}>
      {label}
    </Badge>
  )
  return label === action ? badge : <Tooltip label={action}>{badge}</Tooltip>
}

// EventActionOption is a dropdown option of an action field whose value is the code itself (an
// Autocomplete, a TagsInput): the words, then the code it puts in the field.
export function EventActionOption({ action }: { action: string }) {
  return <ActionOption action={action} label={useEventActionLabel()(action)} />
}
