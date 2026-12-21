import { Badge, Box, Button, Card, DataList, Group, Modal, Stack, Text } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useId } from 'react'
import { useTranslation } from 'react-i18next'

import { DnsRecordFields } from '../../../components/DnsRecordFields.tsx'
import { LeaveDialog } from '../../../components/LeaveDialog.tsx'
import { PageHeader } from '../../../components/PageHeader.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { TableSkeleton } from '../../../components/Skeletons.tsx'
import { FormActions } from '../../../forms/FormActions.tsx'
import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { useAppForm } from '../../../forms/useAppForm.ts'
import { SetTrackingDomainInput as zSetTrackingDomainInput } from '../../../generated/site-orval/forms.ts'
import type {
  SetTrackingDomainInput,
  TrackingDomainResource,
  TrackingDomainServingState,
  SiteWorkspaceResource,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteTrackingDomainsListSuspenseQueryOptions,
  useSiteTrackingDomainsSet,
  useSiteTrackingDomainsVerify,
  useSiteTrackingDomainsRemove,
} from '../../../generated/site-orval/site-tracking-domains/site-tracking-domains.ts'
import { useConfirmation } from '../../../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { can } from '../../../utils/permissions.ts'
import { Setting } from './Setting.tsx'

const stateColor: Record<TrackingDomainServingState, string> = {
  pending: 'gray',
  dns_verified: 'yellow',
  serving: 'teal',
}

// TrackingState shows where a host's verification stands and, when something holds it back, why.
function TrackingState({ domain }: { domain: TrackingDomainResource }) {
  const { t } = useTranslation()
  const labels: Record<TrackingDomainServingState, string> = {
    pending: t(($) => $.settings.trackingDomain.state.pending),
    dns_verified: t(($) => $.settings.trackingDomain.state.dnsVerified),
    serving: t(($) => $.settings.trackingDomain.state.serving),
  }
  return (
    <Group gap="sm">
      <Text fw={600}>{domain.host}</Text>
      <Badge color={stateColor[domain.servingState]} variant="light">
        {labels[domain.servingState]}
      </Badge>
    </Group>
  )
}

function HostTakenNote({ domain }: { domain: TrackingDomainResource }) {
  const { t } = useTranslation()
  return domain.reason === 'host_taken' ? (
    <Text c="red" size="xs">
      {t(($) => $.settings.trackingDomain.hostTaken)}
    </Text>
  ) : null
}

// DnsRecords are the two records to publish at the DNS provider of the host and keep (ADR 0173): the
// CNAME at the edge, and the TXT that shows the host is this Workspace's.
function DnsRecords({ domain }: { domain: TrackingDomainResource }) {
  const { t } = useTranslation()
  return (
    <Stack gap="xs">
      <Text variant="description" size="sm">
        {t(($) => $.settings.trackingDomain.recordHint)}
      </Text>
      <DnsRecordFields
        type={domain.record.type}
        host={domain.record.host}
        value={domain.record.target}
      />
      <DnsRecordFields
        type={domain.ownershipRecord.type}
        host={domain.ownershipRecord.host}
        value={domain.ownershipRecord.value}
      />
    </Stack>
  )
}

// HostForm sets a host, in a modal: the Workspace's first, or another one that replaces the current
// host. The host is sent as typed: the server trims it, and a host it refuses (spaces alone, not a
// host below a domain, or one of the Instance's own) shows on the field (ADR 0206). A Save the
// server accepts closes the modal.
function HostForm({ workspaceId, onClose }: { workspaceId: string; onClose: () => void }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { host: '' },
    validators: {
      onDynamic: zSetTrackingDomainInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const setMutation = useSiteTrackingDomainsSet({
    mutation: {
      onSuccess: () => {
        actionFeedback.success(t(($) => $.settings.trackingDomain.setDone))
        return onClose()
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.trackingDomain.setError),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(body: SetTrackingDomainInput) {
    await setMutation.mutateAsync({ workspaceId, data: body })
  }
  // isDirty stays once a field changed, even when it is typed back; this follows the values.
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)

  return (
    <>
      <SaveForm form={form} pending={setMutation.isPending}>
        <Stack>
          <form.AppField name="host">
            {(field) => (
              <field.TextField
                label={t(($) => $.settings.trackingDomain.hostLabel)}
                description={t(($) => $.settings.trackingDomain.hostDescription)}
                placeholder="t.example.com"
                withAsterisk
                data-autofocus
              />
            )}
          </form.AppField>
          <FormActions onCancel={onClose} loading={setMutation.isPending} />
        </Stack>
      </SaveForm>
      {/* A pending Save carries the changes: leaving then loses nothing. */}
      <LeaveDialog dirty={changed && !setMutation.isPending} message={t(($) => $.leave.message)} />
    </>
  )
}

// TrackingDomains shows the current host, a pending replacement and the retired hosts, with the
// actions a member with tracking_domains:manage may take; the section's boundary shows the load.
function TrackingDomains({ workspaceId, canManage }: { workspaceId: string; canManage: boolean }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const confirm = useConfirmation()
  const replacementTitleId = useId()
  const [changeOpened, { open: openChange, close: closeChange }] = useDisclosure(false)
  const domains = useSuspenseQuery(getSiteTrackingDomainsListSuspenseQueryOptions(workspaceId)).data
  const current = domains.find((domain) => domain.rotationState === 'current')
  const replacement = domains.find((domain) => domain.rotationState === 'replacement')
  const retired = domains.filter((domain) => domain.rotationState === 'retired')

  const verifyMutation = useSiteTrackingDomainsVerify({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.settings.trackingDomain.verifyDone)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.trackingDomain.verifyError),
        ),
    },
  })
  const removeMutation = useSiteTrackingDomainsRemove({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.trackingDomain.removeError),
        ),
    },
  })
  const verifyingId = verifyMutation.isPending ? verifyMutation.variables.trackingDomainId : null
  const remove = (id: string) => removeMutation.mutate({ workspaceId, trackingDomainId: id })
  const verifyButton = (domain: TrackingDomainResource) => (
    <Button
      size="compact-sm"
      loading={verifyingId === domain.id}
      onClick={() => verifyMutation.mutate({ workspaceId, trackingDomainId: domain.id })}
    >
      {t(($) => $.settings.trackingDomain.verify)}
    </Button>
  )

  // A current host that served (and is still verified) is retired, so the links sent on it keep
  // working; one that never served is deleted. A pending replacement takes its place either way.
  const onRemoveCurrent = (domain: TrackingDomainResource) => {
    const retires = Boolean(domain.servedAt) && domain.servingState !== 'pending'
    const outcome = retires
      ? t(($) => $.settings.trackingDomain.removeRetires, {
          host: domain.host,
          target: domain.record.target,
        })
      : t(($) => $.settings.trackingDomain.removeDeletes, { host: domain.host })
    const promotes = replacement
      ? ` ${t(($) => $.settings.trackingDomain.removePromotes, { host: replacement.host })}`
      : ''
    confirm({
      title: t(($) => $.settings.trackingDomain.removeTitle),
      description: outcome + promotes,
      confirmLabel: t(($) => $.settings.trackingDomain.remove),
      onConfirm: () => remove(domain.id),
    })
  }
  const onForget = (domain: TrackingDomainResource) => {
    confirm({
      title: t(($) => $.settings.trackingDomain.forgetTitle),
      description: t(($) => $.settings.trackingDomain.forgetDescription, { host: domain.host }),
      confirmLabel: t(($) => $.settings.trackingDomain.forget),
      onConfirm: () => remove(domain.id),
    })
  }

  return (
    <Stack gap="md">
      {current ? (
        // The current host and its replacement are sections named for their part, so their DNS
        // records, which point at the same edge, are told apart.
        <Card
          component="section"
          withBorder
          padding="sm"
          aria-label={t(($) => $.settings.trackingDomain.currentTitle)}
        >
          <Stack gap="xs">
            <Group justify="space-between">
              <TrackingState domain={current} />
              {canManage ? (
                <Group gap="xs">
                  {verifyButton(current)}
                  <Button size="compact-sm" variant="default" onClick={openChange}>
                    {t(($) => $.settings.trackingDomain.change)}
                  </Button>
                  <Button
                    size="compact-sm"
                    variant="light"
                    onClick={() => onRemoveCurrent(current)}
                  >
                    {t(($) => $.settings.trackingDomain.remove)}
                  </Button>
                </Group>
              ) : null}
            </Group>
            <HostTakenNote domain={current} />
            <DnsRecords domain={current} />
          </Stack>
        </Card>
      ) : null}
      {current ? null : (
        <Stack gap="xs">
          <DataList>
            <Setting
              label={t(($) => $.settings.trackingDomain.hostLabel)}
              value={null}
              editLabel={canManage ? t(($) => $.settings.trackingDomain.editHost) : undefined}
              errorTitle={t(($) => $.settings.trackingDomain.loadError)}
              renderForm={(close) => <HostForm workspaceId={workspaceId} onClose={close} />}
            />
          </DataList>
          <Text variant="description" size="sm" c="dimmed">
            {t(($) => $.settings.trackingDomain.empty)}
          </Text>
        </Stack>
      )}

      {replacement ? (
        <Card component="section" withBorder padding="sm" aria-labelledby={replacementTitleId}>
          <Stack gap="xs">
            <Text id={replacementTitleId} size="xs" c="dimmed" tt="uppercase" fw={600}>
              {t(($) => $.settings.trackingDomain.replacementTitle)}
            </Text>
            <Group justify="space-between">
              <TrackingState domain={replacement} />
              {canManage ? (
                <Group gap="xs">
                  {verifyButton(replacement)}
                  <Button
                    size="compact-sm"
                    variant="light"
                    loading={removeMutation.isPending}
                    onClick={() => remove(replacement.id)}
                  >
                    {t(($) => $.settings.trackingDomain.cancelReplacement)}
                  </Button>
                </Group>
              ) : null}
            </Group>
            {current ? (
              <Text variant="description" size="sm" c="dimmed">
                {t(($) => $.settings.trackingDomain.replacementNote, {
                  current: current.host,
                  host: replacement.host,
                })}
              </Text>
            ) : null}
            <HostTakenNote domain={replacement} />
            <DnsRecords domain={replacement} />
          </Stack>
        </Card>
      ) : null}

      {retired.length > 0 ? (
        <Stack gap="xs">
          <Text size="xs" c="dimmed" tt="uppercase" fw={600}>
            {t(($) => $.settings.trackingDomain.retiredTitle)}
          </Text>
          <Text variant="description" size="sm" c="dimmed">
            {t(($) => $.settings.trackingDomain.retiredDescription)}
          </Text>
          {retired.map((domain) => (
            <Group key={domain.id} justify="space-between">
              <Text>{domain.host}</Text>
              {canManage ? (
                <Button size="compact-sm" variant="subtle" onClick={() => onForget(domain)}>
                  {t(($) => $.settings.trackingDomain.forget)}
                </Button>
              ) : null}
            </Group>
          ))}
        </Stack>
      ) : null}

      <Modal
        opened={changeOpened}
        onClose={closeChange}
        title={t(($) => $.settings.trackingDomain.changeTitle)}
      >
        <Stack>
          <Text variant="description" size="sm">
            {t(($) => $.settings.trackingDomain.changeDescription, { host: current?.host ?? '' })}
          </Text>
          {changeOpened && <HostForm workspaceId={workspaceId} onClose={closeChange} />}
        </Stack>
      </Modal>
    </Stack>
  )
}

// TrackingDomainSection lets the Workspace serve its links and its tracker on a host of its own
// (ADR 0071). It shows only when the Instance offers Tracking domains (a CNAME target to point at);
// any member sees the hosts, setting, checking and removing one needs tracking_domains:manage.
export function TrackingDomainSection({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  if (!workspace.trackingTarget) {
    return null
  }
  return (
    <Box>
      <PageHeader order={4} title={t(($) => $.settings.trackingDomain.title)} />
      <Text variant="description" c="dimmed" size="sm" mb="sm">
        {t(($) => $.settings.trackingDomain.description, { target: workspace.trackingTarget })}
      </Text>
      <QueryBoundary
        fallback={<TableSkeleton />}
        errorTitle={t(($) => $.settings.trackingDomain.loadError)}
      >
        <TrackingDomains
          workspaceId={workspace.id}
          canManage={can(workspace, 'tracking_domains:manage')}
        />
      </QueryBoundary>
    </Box>
  )
}
