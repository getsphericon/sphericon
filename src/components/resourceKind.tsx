import type { Icon } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import { resourceIcons } from '../utils/resourceIcons.ts'
import type { PageKind } from './PageHeader.tsx'

// What a resource is, as PageHeader's `kind` says it after the resource's name
// (docs/standards/ui.md, "Page header"): its type's icon at the size of the text beside it.
export function pageKind(TypeIcon: Icon, label: string): PageKind {
  return { icon: <TypeIcon size={14} aria-hidden />, label }
}

// A sign-up item is said by its own kind ("Notice"), as a Broadcast is by its Channel.
type ResourceKind = Exclude<keyof typeof resourceIcons, 'signupItem'>

// The kind of a resource whose type has one name ("Segment").
export function useResourceKind(kind: ResourceKind): PageKind {
  const { t } = useTranslation()
  return pageKind(
    resourceIcons[kind],
    t(($) => $.kinds[kind]),
  )
}
