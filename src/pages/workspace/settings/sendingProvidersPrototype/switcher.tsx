// PROTOTYPE (throwaway): the variant bar of every page of the Sending providers prototype. It keeps
// the page; today's page (current) has no Provider page, so it goes back to the list.
import { useLocation, useNavigate, useSearch } from '@tanstack/react-router'

import { PrototypeSwitcher } from '../../../../components/PrototypeSwitcher.tsx'
import { Route as listRoute } from '../../../../routes/workspaces/$workspaceId/settings/sending-providers.tsx'

export const PROTOTYPE_VARIANTS = [
  { key: 'current', name: 'Today: a table per account' },
  { key: 'A', name: 'Provider rows → Provider page → account page' },
] as const
type Variant = (typeof PROTOTYPE_VARIANTS)[number]['key']

export function PrototypeVariantSwitcher() {
  const search: { variant?: Variant } = useSearch({ strict: false })
  const navigate = useNavigate()
  const { pathname } = useLocation()
  const workspaceId = pathname.split('/')[2] ?? ''
  const onList = pathname.endsWith('/settings/sending-providers')
  return (
    <PrototypeSwitcher
      variants={PROTOTYPE_VARIANTS}
      current={search.variant ?? 'A'}
      onChange={(variant) =>
        void (onList || variant === 'A'
          ? navigate({ to: '.', search: (p: object) => ({ ...p, variant }), replace: true })
          : navigate({ to: listRoute.to, params: { workspaceId }, search: { variant } }))
      }
      note="Prototype: writes are stubs"
    />
  )
}
