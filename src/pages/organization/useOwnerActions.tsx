import { Menu } from '@mantine/core'
import { IconArrowsExchange, IconUserMinus, IconUserShield } from '@tabler/icons-react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { Icon } from '../../components/Icon.tsx'
import { OrganizationRole, SiteMembershipRole } from '../../generated/site-orval/models.ts'
import type { SiteOrganizationPerson } from '../../generated/site-orval/models.ts'
import {
  useSiteOrganizationOwnersAppoint,
  useSiteOrganizationOwnersHandOver,
  useSiteOrganizationOwnersRemove,
} from '../../generated/site-orval/site-organization-owners/site-organization-owners.ts'
import { getSiteUserGetMeQueryOptions } from '../../generated/site-orval/site-user/site-user.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as indexRoute } from '../../routes/index.tsx'

// What an Organization Owner does about who the Organization Owners are (ADR 0411), as the menu
// items of a person's row, the removals of the role apart, for the menu puts them last: none for a
// person the server would refuse. A person is appointed from the members of the live Workspaces, and
// the Organization is handed over to an Owner of one.
export function useOwnerActions(organizationId: string) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const confirm = useConfirmation()
  const actionFeedback = useMutationFeedback()
  const myId = useQuery(getSiteUserGetMeQueryOptions()).data?.id

  // The caller who stops being an Organization Owner can no longer read these pages, so the
  // mutation reads nothing again until they have been left.
  async function leave(message: string) {
    actionFeedback.success(message)
    await navigate({ to: indexRoute.to })
    await queryClient.invalidateQueries()
  }

  const appoint = useSiteOrganizationOwnersAppoint({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.organization.people.appointed)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.organization.people.appointError),
        ),
    },
  })
  const remove = useSiteOrganizationOwnersRemove({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.organization.people.removed)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.organization.people.removeError),
        ),
    },
  })
  const giveUp = useSiteOrganizationOwnersRemove({
    mutation: {
      meta: { invalidates: false },
      onSuccess: async () => leave(t(($) => $.organization.people.gaveUp)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.organization.people.giveUpError),
        ),
    },
  })
  const handOver = useSiteOrganizationOwnersHandOver({
    mutation: {
      meta: { invalidates: false },
      onSuccess: async () => leave(t(($) => $.organization.people.handedOver)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.organization.people.handOverError),
        ),
    },
  })

  return ({ userId, name, email, organizationRole, memberships }: SiteOrganizationPerson) => {
    if (userId === null || myId === undefined) {
      return { changes: [], removals: [] }
    }
    const person = { organizationId, userId }
    const shown = name ?? email
    if (organizationRole === OrganizationRole.owner) {
      const removals =
        userId === myId
          ? [
              <Menu.Item
                key="give-up"
                leftSection={<Icon icon={IconUserMinus} />}
                onClick={() =>
                  confirm({
                    title: t(($) => $.organization.people.giveUpTitle),
                    description: t(($) => $.organization.people.giveUpDescription),
                    confirmLabel: t(($) => $.organization.people.giveUpConfirm),
                    onConfirm: () => giveUp.mutate(person),
                  })
                }
              >
                {t(($) => $.organization.people.giveUp)}
              </Menu.Item>,
            ]
          : [
              <Menu.Item
                key="remove"
                leftSection={<Icon icon={IconUserMinus} />}
                onClick={() =>
                  confirm({
                    title: t(($) => $.organization.people.removeTitle),
                    name: shown,
                    description: t(($) => $.organization.people.removeDescription),
                    confirmLabel: t(($) => $.organization.people.removeConfirm),
                    onConfirm: () => remove.mutate(person),
                  })
                }
              >
                {t(($) => $.organization.people.remove)}
              </Menu.Item>,
            ]
      return { changes: [], removals }
    }
    const live = memberships.filter(
      ({ deactivatedAt, workspace }) => deactivatedAt === null && workspace.deletedAt === null,
    )
    if (live.length === 0) {
      return { changes: [], removals: [] }
    }
    const changes = [
      <Menu.Item
        key="appoint"
        leftSection={<Icon icon={IconUserShield} />}
        onClick={() => appoint.mutate(person)}
      >
        {t(($) => $.organization.people.appoint)}
      </Menu.Item>,
      ...(live.some(({ role }) => role === SiteMembershipRole.owner)
        ? [
            <Menu.Item
              key="hand-over"
              leftSection={<Icon icon={IconArrowsExchange} />}
              onClick={() =>
                confirm({
                  title: t(($) => $.organization.people.handOverTitle),
                  name: shown,
                  description: t(($) => $.organization.people.handOverDescription),
                  confirmLabel: t(($) => $.organization.people.handOverConfirm),
                  onConfirm: () => handOver.mutate(person),
                })
              }
            >
              {t(($) => $.organization.people.handOver)}
            </Menu.Item>,
          ]
        : []),
    ]
    return { changes, removals: [] }
  }
}
