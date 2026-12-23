import {
  Box,
  Button,
  Card,
  Checkbox,
  EmptyState,
  Group,
  Menu,
  Stack,
  Switch,
  Text,
} from '@mantine/core'
import { IconTrash } from '@tabler/icons-react'
import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { useId, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { DnsRecordFields } from '../../components/DnsRecordFields.tsx'
import { Icon } from '../../components/Icon.tsx'
import { InlineHint } from '../../components/InlineHint.tsx'
import { AddButtonLink, EmptyAddLink, PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { RoutedDialog } from '../../components/RoutedDialog.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { TableSkeleton } from '../../components/Skeletons.tsx'
import { StatusIndicator } from '../../components/StatusIndicator.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { SiteAddJoinDomainInput as zSiteAddJoinDomainInput } from '../../generated/site-orval/forms.ts'
import type {
  DnsProof,
  SiteAddJoinDomainInput,
  SiteJoinDomainResource,
} from '../../generated/site-orval/models.ts'
import {
  getSiteJoinDomainsListSuspenseQueryOptions,
  getSiteDomainJoinGetQueryOptions,
  useSiteDomainJoinSet,
  useSiteJoinDomainsVerify,
  useSiteJoinDomainsRemove,
  useSiteJoinDomainsCreate,
} from '../../generated/site-orval/site-join-domains/site-join-domains.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useFormat } from '../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as listRoute } from '../../routes/workspaces/$workspaceId/settings/team/access.tsx'
import { Route as newRoute } from '../../routes/workspaces/$workspaceId/settings/team/access/join-domains/new.tsx'
import { can } from '../../utils/permissions.ts'
import { workspaceOptions } from '../../utils/workspace.ts'

// JoinDomainRow shows one Join domain. A verified one is a single line with the date it was
// proven; a pending one has Verify next to its menu and shows the TXT record to publish, each part
// in a field to copy, and when it was last checked. Remove is in the row's menu.
function JoinDomainRow({
  domain,
  verifying,
  onVerify,
  onRemove,
}: {
  domain: SiteJoinDomainResource
  verifying: boolean
  onVerify: () => void
  onRemove: () => void
}) {
  const { t } = useTranslation()
  const { formatDate, formatRelative } = useFormat()
  // The proof fields are the contract's shared DNS proof, which a Sending domain carries too.
  const proof: DnsProof = domain
  const header = (
    <Group justify="space-between" wrap="nowrap">
      <Group gap="sm">
        <Text variant="strong">{domain.domain}</Text>
        {proof.verified ? (
          <StatusIndicator type="success">{t(($) => $.joinDomains.verified)}</StatusIndicator>
        ) : (
          <StatusIndicator type="pending">{t(($) => $.joinDomains.pending)}</StatusIndicator>
        )}
        {proof.verifiedAt ? (
          <Text size="sm" c="dimmed">
            {t(($) => $.joinDomains.verifiedSince, { date: formatDate(proof.verifiedAt) })}
          </Text>
        ) : null}
      </Group>
      <Group gap="xs" wrap="nowrap">
        {proof.verified ? null : (
          <Button variant="default" size="compact-sm" loading={verifying} onClick={onVerify}>
            {t(($) => $.joinDomains.verify)}
          </Button>
        )}
        <RowActionsMenu>
          <Menu.Item leftSection={<Icon icon={IconTrash} />} onClick={onRemove}>
            {t(($) => $.joinDomains.remove)}
          </Menu.Item>
        </RowActionsMenu>
      </Group>
    </Group>
  )

  if (proof.verified) {
    return (
      <Card withBorder padding="sm">
        {header}
      </Card>
    )
  }
  return (
    <Card withBorder padding="md">
      <Stack gap="md">
        {header}
        <Stack gap="xs">
          <Text variant="description" size="sm">
            {t(($) => $.joinDomains.recordHint)}
          </Text>
          <DnsRecordFields
            type={domain.record.type}
            host={domain.record.host}
            value={domain.record.value}
          />
        </Stack>
        <Text size="xs" c="dimmed">
          {proof.lastCheckedAt
            ? t(($) => $.joinDomains.lastChecked, { when: formatRelative(proof.lastCheckedAt) })
            : t(($) => $.joinDomains.notChecked)}
        </Text>
      </Stack>
    </Card>
  )
}

// JoinDomainsList shows each domain with its record; the section's boundary shows the load and
// its failure.
function JoinDomainsList({
  workspaceId,
  verifyingId,
  onVerify,
  onRemove,
}: {
  workspaceId: string
  verifyingId: string | null
  onVerify: (id: string) => void
  onRemove: (id: string) => void
}) {
  const { t } = useTranslation()
  const domains = useSuspenseQuery(getSiteJoinDomainsListSuspenseQueryOptions(workspaceId)).data

  if (domains.length === 0) {
    // Whoever sees the section may add: the page renders it for no one else.
    return (
      <EmptyState title={t(($) => $.joinDomains.empty)}>
        <EmptyState.Actions>
          <EmptyAddLink
            label={t(($) => $.joinDomains.add)}
            to={newRoute.to}
            params={{ workspaceId }}
            search
          />
        </EmptyState.Actions>
      </EmptyState>
    )
  }
  return domains.map((domain) => (
    <JoinDomainRow
      key={domain.id}
      domain={domain}
      verifying={verifyingId === domain.id}
      onVerify={() => onVerify(domain.id)}
      onRemove={() => onRemove(domain.id)}
    />
  ))
}

// JoinDomainsSection is the "Domain access" panel: add a domain, publish the TXT record it
// shows, Verify, remove, and switch domain join on or off (a person who proves an address on a
// verified domain after that becomes a member). It needs join_domains:manage: the page does not
// render it for anyone else, and the API refuses them.
export function JoinDomainsSection({ workspaceId }: { workspaceId: string }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const confirmDelete = useConfirmation()
  const joinQuery = useQuery(getSiteDomainJoinGetQueryOptions(workspaceId))
  // "Tell me when someone joins" is asked when the switch is turned on, ticked by default (ADR
  // 0317). Once it is on, the box shows the choice the Workspace kept with the switch.
  const [asked, setAsked] = useState(true)
  const notifyLockedId = useId()
  const enabled = joinQuery.data?.enabled ?? false
  const notifyMe = enabled ? (joinQuery.data?.notifyMe ?? asked) : asked

  // The switch writes what it is turned to, and the last write wins (ADR 0205).
  const joinMutation = useSiteDomainJoinSet({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.joinDomains.switchSaved)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.joinDomains.switchError),
        ),
    },
  })
  const verifyMutation = useSiteJoinDomainsVerify({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.joinDomains.verifiedToast)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.joinDomains.verifyError),
        ),
    },
  })
  const removeMutation = useSiteJoinDomainsRemove({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.joinDomains.removeError),
        ),
    },
  })

  const onRemove = (id: string) => {
    confirmDelete({
      title: t(($) => $.joinDomains.removeConfirmTitle),
      description: t(($) => $.joinDomains.removeConfirmDescription),
      confirmLabel: t(($) => $.joinDomains.remove),
      onConfirm: () => removeMutation.mutate({ workspaceId, joinDomainId: id }),
    })
  }

  return (
    <Box>
      <PageHeader order={2} title={t(($) => $.joinDomains.title)}>
        <AddButtonLink
          variant="default"
          label={t(($) => $.joinDomains.add)}
          to={newRoute.to}
          params={{ workspaceId }}
          search
        />
      </PageHeader>
      <Stack gap="sm">
        <Switch
          label={t(($) => $.joinDomains.switchLabel)}
          description={t(($) => $.joinDomains.switchDescription)}
          checked={enabled}
          disabled={!joinQuery.isSuccess || joinMutation.isPending}
          onChange={(event) => {
            if (joinQuery.data) {
              joinMutation.mutate({
                workspaceId,
                data: { enabled: event.currentTarget.checked, notifyMe },
              })
            }
          }}
        />
        <Checkbox
          label={t(($) => $.joinDomains.notifyMe)}
          description={t(($) => $.joinDomains.notifyMeDescription)}
          checked={notifyMe}
          disabled={enabled || !joinQuery.isSuccess}
          aria-describedby={enabled ? notifyLockedId : undefined}
          onChange={(event) => setAsked(event.currentTarget.checked)}
        />
        {enabled ? (
          <InlineHint id={notifyLockedId}>{t(($) => $.joinDomains.notifyMeLocked)}</InlineHint>
        ) : null}

        <QueryBoundary fallback={<TableSkeleton />} errorTitle={t(($) => $.joinDomains.loadError)}>
          <JoinDomainsList
            workspaceId={workspaceId}
            verifyingId={verifyMutation.isPending ? verifyMutation.variables.joinDomainId : null}
            onVerify={(id) => verifyMutation.mutate({ workspaceId, joinDomainId: id })}
            onRemove={onRemove}
          />
        </QueryBoundary>
      </Stack>
    </Box>
  )
}

// NewJoinDomainModal is the form of a new Join domain over the Access tab, at an address of its
// own (ADR 0348).
export function NewJoinDomainModal() {
  const { t } = useTranslation()
  const { workspaceId } = newRoute.useParams()
  const { data: workspace } = useSuspenseQuery(workspaceOptions(workspaceId))
  return (
    <RoutedDialog
      list={listRoute.to}
      title={t(($) => $.joinDomains.add)}
      allowed={can(workspace, 'join_domains:manage')}
    >
      {(close) => (
        <JoinDomainAdd workspaceId={workspaceId} onDone={() => close({ replace: true })} />
      )}
    </RoutedDialog>
  )
}

// JoinDomainAdd claims a domain, sent as typed: the server trims and canonicalizes it (ADR 0206).
function JoinDomainAdd({ workspaceId, onDone }: { workspaceId: string; onDone: () => void }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { domain: '' },
    validators: {
      onDynamic: zSiteAddJoinDomainInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useSiteJoinDomainsCreate({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.joinDomains.added)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.joinDomains.addError),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(body: SiteAddJoinDomainInput) {
    // Not run once the dialog is gone (docs/architecture/frontend.md, "A routed dialog").
    await mutation.mutateAsync({ workspaceId, data: body }, { onSuccess: onDone })
  }

  return (
    <SaveForm form={form} pending={mutation.isPending}>
      <Stack>
        <form.AppField name="domain">
          {(field) => (
            <field.TextField
              label={t(($) => $.joinDomains.domainLabel)}
              placeholder="acme.com"
              withAsterisk
              data-autofocus
            />
          )}
        </form.AppField>
        <Button type="submit" loading={mutation.isPending}>
          {t(($) => $.joinDomains.add)}
        </Button>
      </Stack>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={mutation.isPending} />
      </form.AppForm>
    </SaveForm>
  )
}
