import { createFileRoute, redirect } from '@tanstack/react-router'

import { hasErrorStatus } from '../../../utils/apiErrors.ts'
import { Route as consoleLoginRoute } from '../login.tsx'

export const Route = createFileRoute('/console/_authed')({
  staticData: { providesMain: true },
  // Guarded by the Staff member session: anything but a signed-in Staff member (no cookie, an
  // expired one, or an Instance without the Staff sign-in, where the whole surface answers 404)
  // goes to the login. The console's Enterprise sections show only when the server serves them:
  // without the license their routes answer 404 (ADR 0063), read once per sign-in.
  beforeLoad: async ({ context }) => {
    const { staffMeGetOptions } =
      await import('../../../generated/staff/@tanstack/react-query.gen.ts')
    const staff = await context.queryClient
      .query({ ...staffMeGetOptions(), retry: false })
      .catch((error: unknown) => {
        if (hasErrorStatus(error, [401, 404])) {
          context.queryClient.clear()
        }
        throw redirect({ to: consoleLoginRoute.to })
      })
    const enterprise = await context.queryClient.query({
      staleTime: 'static',
      queryKey: ['console', 'enterpriseSections'],
      queryFn: async () => {
        const { staffWorkspacesList } = await import('../../../generated/staffee/sdk.gen.ts')
        const { response } = await staffWorkspacesList({ query: { pageSize: 1 } })
        // A licensed route also answers 403 to a session without the viewing grant.
        return response?.status === 200 || response?.status === 403
      },
    })
    return { staff, enterprise }
  },
})
