import { IconChartBar, IconEye, IconPencil } from '@tabler/icons-react'
import type { NavigateOptions } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { headerControl } from './headerControl.ts'
import { ButtonLink } from './RouterLink.tsx'

// A resource page's Edit, at the right of its title (docs/standards/ui.md, "Page header").
export function EditLink({ target }: { target: NavigateOptions }) {
  const { t } = useTranslation()
  return (
    <ButtonLink {...headerControl} leftSection={<IconPencil size={14} aria-hidden />} {...target}>
      {t(($) => $.actions.edit)}
    </ButtonLink>
  )
}

// An edit page's link to the resource's own page, at the right of its title.
export function ViewLink({ target }: { target: NavigateOptions }) {
  const { t } = useTranslation()
  return (
    <ButtonLink {...headerControl} leftSection={<IconEye size={14} aria-hidden />} {...target}>
      {t(($) => $.actions.view)}
    </ButtonLink>
  )
}

export function ReportLink({ target }: { target: NavigateOptions }) {
  const { t } = useTranslation()
  return (
    <ButtonLink {...headerControl} leftSection={<IconChartBar size={14} aria-hidden />} {...target}>
      {t(($) => $.actions.report)}
    </ButtonLink>
  )
}
