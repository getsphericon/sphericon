import { Group, Menu, Modal, Stack, Text } from '@mantine/core'
import { DataGrid } from '@mantine/data-grid'
import {
  IconBan,
  IconCreditCardOff,
  IconSend,
  IconUserCheck,
  IconUserMinus,
} from '@tabler/icons-react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { Outlet } from '@tanstack/react-router'
import { groupBy } from 'es-toolkit'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { Icon } from '../../components/Icon.tsx'
import { OneTimeSecret } from '../../components/OneTimeSecret.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { AddSplitButton } from '../../components/PageHeader.tsx'
import { MenuItemLink } from '../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { StatusIndicator } from '../../components/StatusIndicator.tsx'
import { OrganizationRole } from '../../generated/site-orval/models.ts'
import type {
  SiteIssuedOrganizationInvitation,
  SiteOrganizationPerson,
  SiteOrganizationPersonPlace,
} from '../../generated/site-orval/models.ts'
import { useSiteOrganizationBillingMembersDelete } from '../../generated/site-orval/site-organization-billing-members/site-organization-billing-members.ts'
import {
  useSiteOrganizationInvitationsDelete,
  useSiteOrganizationInvitationsResend,
} from '../../generated/site-orval/site-organization-invitations/site-organization-invitations.ts'
import {
  getSiteOrganizationPeopleListQueryOptions,
  getSiteOrganizationPeoplePreviewDeactivationQueryOptions,
  useSiteOrganizationPeopleDeactivateEverywhere,
  useSiteOrganizationPeopleReactivate,
} from '../../generated/site-orval/site-organization-people/site-organization-people.ts'
import { getSiteUserGetMeQueryOptions } from '../../generated/site-orval/site-user/site-user.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useDeleteResource } from '../../hooks/useDeleteResource.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { useRoleLabels } from '../../hooks/useRoleLabels.ts'
import { Route as peopleRoute } from '../../routes/organizations/$organizationId/people.tsx'
import { Route as billingMemberRoute } from '../../routes/organizations/$organizationId/people/billing-member.tsx'
import { Route as inviteRoute } from '../../routes/organizations/$organizationId/people/new.tsx'
import { withPage } from '../../searchSchemas.ts'
import { organizationPeopleListParams } from '../../utils/listParams.ts'
import { useOwnerActions } from './useOwnerActions.tsx'

// One Workspace of a person: its name, the Role there and what marks it (ADR 0411).
function Place({
  workspace,
  role,
  deactivated = false,
  invited = false,
}: {
  workspace: SiteOrganizationPersonPlace
  role: string
  deactivated?: boolean
  invited?: boolean
}) {
  const { t } = useTranslation()
  return (
    <Group gap="xs">
      <Text size="sm">{workspace.name}</Text>
      <Text size="sm" c="dimmed">
        {role}
      </Text>
      {deactivated ? (
        <StatusIndicator type="stopped">
          {t(($) => $.organization.people.deactivated)}
        </StatusIndicator>
      ) : null}
      {invited ? (
        <StatusIndicator type="pending">{t(($) => $.organization.people.invited)}</StatusIndicator>
      ) : null}
      {workspace.deletedAt === null ? null : (
        <StatusIndicator type="stopped">
          {t(($) => $.organization.people.workspaceDeleted)}
        </StatusIndicator>
      )}
    </Group>
  )
}

// The Deactivated Memberships a Reactivation can reach: a deleted Workspace has no team.
const reactivatable = ({ memberships }: SiteOrganizationPerson) =>
  memberships.filter(
    ({ deactivatedAt, workspace }) => deactivatedAt !== null && workspace.deletedAt === null,
  )

// Who a Deactivation everywhere is offered for: a User with access to some Workspace, or a Billing
// member, who is no Organization Owner, who loses that role first (ADR 0411).
const deactivatableUser = ({ userId, organizationRole, memberships }: SiteOrganizationPerson) =>
  organizationRole !== OrganizationRole.owner &&
  (organizationRole === OrganizationRole.billing_member ||
    memberships.some(({ deactivatedAt }) => deactivatedAt === null))
    ? userId
    : null

const names = (places: SiteOrganizationPersonPlace[]) => places.map(({ name }) => name).join(', ')

// A person's pending Invitations, each with the names of what it admits to, Workspaces or Billing:
// one is resent and revoked as a whole (ADR 0411).
const invitationsOf = (
  { invitations, billingInvitationId }: SiteOrganizationPerson,
  billing: string,
) => [
  ...Object.entries(groupBy(invitations, ({ id }) => id)).map(([id, places]) => ({
    id,
    workspaces: places.map(({ workspace }) => workspace.name).join(', '),
  })),
  ...(billingInvitationId === null ? [] : [{ id: billingInvitationId, workspaces: billing }]),
]

// OrganizationPeoplePage answers who has access to what: everyone in any Workspace of the
// Organization, a row a person.
export function OrganizationPeoplePage() {
  const { t } = useTranslation()
  const { organizationId } = peopleRoute.useParams()
  const me = useQuery(getSiteUserGetMeQueryOptions()).data
  // Without a Billing page a Billing member would open nothing, so none is invited.
  const hasBilling = me?.organizations.find(({ id }) => id === organizationId)?.accountLinkAvailable
  const search = peopleRoute.useSearch()
  const navigate = peopleRoute.useNavigate()
  const roleLabels = useRoleLabels()
  const organizationRoles: Record<OrganizationRole, string> = {
    [OrganizationRole.owner]: t(($) => $.organization.people.owner),
    [OrganizationRole.billing_member]: t(($) => $.organization.people.billingMember),
  }
  const actionFeedback = useMutationFeedback()
  const ownerActions = useOwnerActions(organizationId)
  const [resent, setResent] = useState<SiteIssuedOrganizationInvitation | null>(null)
  const resend = useSiteOrganizationInvitationsResend({
    mutation: {
      onSuccess: setResent,
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.organization.people.resendError),
        ),
    },
  })
  const revoke = useSiteOrganizationInvitationsDelete({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.organization.people.revoked)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.organization.people.revokeError),
        ),
    },
  })
  const onRevoke = useDeleteResource({
    title: t(($) => $.organization.people.revokeConfirmTitle),
    consequence: t(($) => $.organization.people.revokeConfirmDescription),
    confirmLabel: t(($) => $.organization.people.revokeAction),
    remove: (invitationId) => revoke.mutate({ organizationId, invitationId }),
  })
  const reactivate = useSiteOrganizationPeopleReactivate({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.organization.people.reactivated)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.organization.people.reactivateError),
        ),
    },
  })

  const confirm = useConfirmation()
  const queryClient = useQueryClient()
  const deactivate = useSiteOrganizationPeopleDeactivateEverywhere({
    mutation: {
      onSuccess: () =>
        actionFeedback.success(t(($) => $.organization.people.deactivatedEverywhere)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.organization.people.deactivateEverywhereError),
        ),
    },
  })
  const removeBillingMember = useSiteOrganizationBillingMembersDelete({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.organization.people.billingRemoved)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.organization.people.billingRemoveError),
        ),
    },
  })
  const onRemoveBillingMember = useDeleteResource({
    title: t(($) => $.organization.people.removeBillingConfirmTitle),
    consequence: t(($) => $.organization.people.removeBillingConfirmDescription),
    confirmLabel: t(($) => $.organization.people.removeBilling),
    remove: (userId) => removeBillingMember.mutate({ organizationId, userId }),
  })

  // The confirmation names what the person loses, as the server says it is now.
  const onDeactivate = async (person: SiteOrganizationPerson, userId: string) => {
    let preview
    try {
      preview = await queryClient.query({
        ...getSiteOrganizationPeoplePreviewDeactivationQueryOptions(organizationId, userId),
        staleTime: 0,
      })
    } catch (error) {
      actionFeedback.error(
        error,
        t(($) => $.organization.people.deactivateEverywhereError),
      )
      return
    }
    confirm({
      title: t(($) => $.organization.people.deactivateEverywhere),
      name: person.name ?? person.email,
      description: (
        <>
          {preview.loses.length === 0 ? null : (
            <Text span display="block">
              {t(($) => $.organization.people.deactivateLoses, {
                workspaces: names(preview.loses),
              })}
            </Text>
          )}
          {preview.endsBillingRole ? (
            <Text span display="block">
              {t(($) => $.organization.people.deactivateEndsBilling)}
            </Text>
          ) : null}
          {preview.becomesOwnerOf.length === 0 ? null : (
            <Text span display="block">
              {t(($) => $.organization.people.deactivateBecomesOwner, {
                workspaces: names(preview.becomesOwnerOf),
              })}
            </Text>
          )}
          <Text span display="block">
            {t(($) => $.organization.people.deactivateEverywhereDescription)}
          </Text>
        </>
      ),
      confirmLabel: t(($) => $.organization.people.deactivateEverywhere),
      onConfirm: () => deactivate.mutate({ organizationId, userId }),
    })
  }

  return (
    <Stack flex={1}>
      <Modal
        opened={resent !== null}
        onClose={() => setResent(null)}
        title={t(($) => $.organization.people.resendTitle)}
      >
        {resent && (
          <Stack>
            <Text>{t(($) => $.organization.people.resendSent, { email: resent.email })}</Text>
            <OneTimeSecret
              title={t(($) => $.settings.members.inviteUrlNotice)}
              value={resent.inviteUrl}
            />
          </Stack>
        )}
      </Modal>
      <PagedTable
        onPageChange={(next) => void navigate({ search: withPage(next) })}
        options={getSiteOrganizationPeopleListQueryOptions(
          organizationId,
          organizationPeopleListParams(search),
        )}
        search={search}
        loadErrorTitle={t(($) => $.organization.people.loadError)}
        collection={t(($) => $.nav.people)}
        pageHeader={{
          search: <DataGrid.GlobalFilter placeholder={t(($) => $.organization.people.search)} />,
          add: (
            <AddSplitButton
              label={t(($) => $.organization.people.invite)}
              moreLabel={t(($) => $.organization.people.inviteMore)}
              to={inviteRoute.to}
              params={{ organizationId }}
              search
            >
              {hasBilling ? (
                <MenuItemLink to={billingMemberRoute.to} params={{ organizationId }} search>
                  {t(($) => $.organization.people.inviteBilling)}
                </MenuItemLink>
              ) : null}
            </AddSplitButton>
          ),
        }}
        empty={{ title: t(($) => $.organization.people.empty) }}
        rowClick="none"
        columns={[
          {
            accessorKey: 'email',
            header: t(($) => $.organization.people.column),
            cell: ({ row: { original: person } }) => (
              <Stack gap={0}>
                {person.name ? (
                  <>
                    <Text size="sm">{person.name}</Text>
                    <Text size="sm" c="dimmed">
                      {person.email}
                    </Text>
                  </>
                ) : (
                  <Text size="sm">{person.email}</Text>
                )}
              </Stack>
            ),
          },
          {
            accessorKey: 'organizationRole',
            header: t(($) => $.organization.people.roleColumn),
            cell: ({ row: { original: person } }) => {
              if (person.organizationRole) {
                return organizationRoles[person.organizationRole]
              }
              return person.billingInvitationId === null ? (
                '-'
              ) : (
                <Group gap="xs">
                  <Text size="sm">{organizationRoles.billing_member}</Text>
                  <StatusIndicator type="pending">
                    {t(($) => $.organization.people.invited)}
                  </StatusIndicator>
                </Group>
              )
            },
          },
          {
            id: 'workspaces',
            header: t(($) => $.organization.people.workspacesColumn),
            cell: ({ row: { original: person } }) =>
              person.memberships.length + person.invitations.length === 0 ? (
                '-'
              ) : (
                <Stack gap={4}>
                  {person.memberships.map((membership) => (
                    <Place
                      key={membership.id}
                      workspace={membership.workspace}
                      role={roleLabels[membership.role]}
                      deactivated={membership.deactivatedAt !== null}
                    />
                  ))}
                  {person.invitations.map((invitation) => (
                    <Place
                      key={`${invitation.id} ${invitation.workspace.id}`}
                      workspace={invitation.workspace}
                      role={roleLabels[invitation.role]}
                      invited
                    />
                  ))}
                </Stack>
              ),
          },
          {
            id: 'actions',
            header: '',
            meta: { type: 'actions' },
            cell: ({ row: { original: person } }) => {
              const places = reactivatable(person)
              const invitations = invitationsOf(
                person,
                organizationRoles[OrganizationRole.billing_member],
              )
              const owners = ownerActions(person)
              const userId = deactivatableUser(person)
              const billingMemberId =
                person.organizationRole === OrganizationRole.billing_member ? person.userId : null
              // The destructive actions come last, behind a divider (docs/standards/ui.md).
              const changes = [
                ...owners.changes,
                ...places.map(({ id, workspace }) => (
                  <Menu.Item
                    key={`reactivate ${id}`}
                    leftSection={<Icon icon={IconUserCheck} />}
                    onClick={() =>
                      reactivate.mutate({
                        organizationId,
                        workspaceId: workspace.id,
                        membershipId: id,
                      })
                    }
                  >
                    {t(($) => $.organization.people.reactivate, { workspace: workspace.name })}
                  </Menu.Item>
                )),
                ...invitations.map(({ id, workspaces }) => (
                  <Menu.Item
                    key={`resend ${id}`}
                    leftSection={<Icon icon={IconSend} />}
                    onClick={() => resend.mutate({ organizationId, invitationId: id })}
                  >
                    {t(($) => $.organization.people.resend, { workspaces })}
                  </Menu.Item>
                )),
              ]
              const removals = [
                ...invitations.map(({ id, workspaces }) => (
                  <Menu.Item
                    key={`revoke ${id}`}
                    leftSection={<Icon icon={IconBan} />}
                    onClick={() => onRevoke(id, { name: person.email })}
                  >
                    {t(($) => $.organization.people.revoke, { workspaces })}
                  </Menu.Item>
                )),
                ...owners.removals,
                billingMemberId === null ? null : (
                  <Menu.Item
                    key="remove-billing"
                    leftSection={<Icon icon={IconCreditCardOff} />}
                    onClick={() => onRemoveBillingMember(billingMemberId, { name: person.email })}
                  >
                    {t(($) => $.organization.people.removeBilling)}
                  </Menu.Item>
                ),
                userId === null ? null : (
                  <Menu.Item
                    key="deactivate"
                    leftSection={<Icon icon={IconUserMinus} />}
                    onClick={() => void onDeactivate(person, userId)}
                  >
                    {t(($) => $.organization.people.deactivateEverywhere)}
                  </Menu.Item>
                ),
              ].filter((item) => item !== null)
              return changes.length + removals.length === 0 ? null : (
                <RowActionsMenu>
                  {changes}
                  {changes.length > 0 && removals.length > 0 ? <Menu.Divider /> : null}
                  {removals}
                </RowActionsMenu>
              )
            },
          },
        ]}
      />
      <Outlet />
    </Stack>
  )
}
