import {
  Badge,
  Box,
  Button,
  Card,
  Code,
  Group,
  Menu,
  Modal,
  Stack,
  Switch,
  Text,
} from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconTrash } from '@tabler/icons-react'
import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { CopyTextButton } from '../../components/CopyTextButton.tsx'
import { AddButton, PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { TableSkeleton } from '../../components/Skeletons.tsx'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { showFieldErrors } from '../../forms/showFieldErrors.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteDomainJoinGetOptions,
  siteDomainJoinSetMutation,
  siteJoinDomainsAddMutation,
  siteJoinDomainsListOptions,
  siteJoinDomainsRemoveMutation,
  siteJoinDomainsVerifyMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  SiteAddJoinDomainInput,
  SiteJoinDomainResource,
} from '../../generated/site/types.gen.ts'
import { zSiteAddJoinDomainInput } from '../../generated/site/zod.gen.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'

// JoinDomainRow shows one Join domain with its state, the TXT record still to publish while it
// is pending, a Verify button and Remove in the row's menu.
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
  return (
    <Card withBorder padding="sm">
      <Stack gap="xs">
        <Group justify="space-between">
          <Group gap="sm">
            <Text fw={600}>{domain.domain}</Text>
            {domain.verified ? (
              <Badge color="teal" variant="light">
                {t(($) => $.joinDomains.verified)}
              </Badge>
            ) : (
              <Badge color="gray" variant="light">
                {t(($) => $.joinDomains.pending)}
              </Badge>
            )}
          </Group>
          <Group gap="xs">
            {domain.verified ? null : (
              <Button size="xs" loading={verifying} onClick={onVerify}>
                {t(($) => $.joinDomains.verify)}
              </Button>
            )}
            <RowActionsMenu>
              <Menu.Item leftSection={<IconTrash size={16} />} color="red" onClick={onRemove}>
                {t(($) => $.joinDomains.remove)}
              </Menu.Item>
            </RowActionsMenu>
          </Group>
        </Group>
        {domain.verified ? null : (
          <Stack gap={4}>
            <Text size="sm">{t(($) => $.joinDomains.recordHint)}</Text>
            <div>
              <Text size="xs" c="dimmed">
                {t(($) => $.joinDomains.recordHost)}
              </Text>
              <Code>{domain.record.host}</Code>
            </div>
            <div>
              <Text size="xs" c="dimmed">
                {t(($) => $.joinDomains.recordValue)}
              </Text>
              <Group gap="xs" wrap="nowrap" align="center">
                <Code>{domain.record.value}</Code>
                <CopyTextButton
                  value={domain.record.value}
                  size="compact-xs"
                  label="⧉"
                  copiedLabel="✓"
                />
              </Group>
            </div>
          </Stack>
        )}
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
  const domains = useSuspenseQuery(siteJoinDomainsListOptions({ path: { workspaceId } })).data

  if (domains.length === 0) {
    return <Text size="sm">{t(($) => $.joinDomains.empty)}</Text>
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
  const { t } = useTranslation()
  const confirmDelete = useConfirmation()
  const joinQuery = useQuery(siteDomainJoinGetOptions({ path: { workspaceId } }))
  const [addOpened, { open: openAdd, close: closeAdd }] = useDisclosure(false)

  // The switch is made on the revision it shows (ADR 0119): a refusal says why, and the QueryClient
  // reads it again.
  const joinMutation = useResourceMutation({
    mutation: siteDomainJoinSetMutation(),
    successMessage: t(($) => $.joinDomains.switchSaved),
    errorTitle: t(($) => $.joinDomains.switchError),
  })
  const verifyMutation = useResourceMutation({
    mutation: siteJoinDomainsVerifyMutation(),
    successMessage: t(($) => $.joinDomains.verifiedToast),
    errorTitle: t(($) => $.joinDomains.verifyError),
  })
  const removeMutation = useResourceMutation({
    mutation: siteJoinDomainsRemoveMutation(),
    errorTitle: t(($) => $.joinDomains.removeError),
  })

  const onRemove = (id: string) => {
    confirmDelete({
      title: t(($) => $.joinDomains.removeConfirmTitle),
      description: t(($) => $.joinDomains.removeConfirmDescription),
      confirmLabel: t(($) => $.joinDomains.remove),
      onConfirm: () => removeMutation.mutate({ path: { workspaceId, id } }),
    })
  }

  return (
    <Box>
      <PageHeader order={4} title={t(($) => $.joinDomains.title)}>
        <AddButton label={t(($) => $.joinDomains.add)} onClick={openAdd} />
      </PageHeader>
      <Stack gap="sm">
        <Switch
          label={t(($) => $.joinDomains.switchLabel)}
          description={t(($) => $.joinDomains.switchDescription)}
          checked={joinQuery.data?.enabled ?? false}
          disabled={!joinQuery.isSuccess || joinMutation.isPending}
          onChange={(event) => {
            if (joinQuery.data) {
              joinMutation.mutate({
                path: { workspaceId },
                body: { revision: joinQuery.data.revision, enabled: event.currentTarget.checked },
              })
            }
          }}
        />

        <QueryBoundary fallback={<TableSkeleton />} errorTitle={t(($) => $.joinDomains.loadError)}>
          <JoinDomainsList
            workspaceId={workspaceId}
            verifyingId={verifyMutation.isPending ? verifyMutation.variables.path.id : null}
            onVerify={(id) => verifyMutation.mutate({ path: { workspaceId, id } })}
            onRemove={onRemove}
          />
        </QueryBoundary>
      </Stack>

      <Modal opened={addOpened} onClose={closeAdd} title={t(($) => $.joinDomains.add)}>
        <JoinDomainAdd workspaceId={workspaceId} onDone={closeAdd} />
      </Modal>
    </Box>
  )
}

// JoinDomainAdd claims a domain, sent as typed: the server trims and canonicalizes it (ADR 0206).
function JoinDomainAdd({ workspaceId, onDone }: { workspaceId: string; onDone: () => void }) {
  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { domain: '' },
    validators: { onChange: zSiteAddJoinDomainInput },
    onSubmit: ({ value }) => save(value),
  })
  const mutation = useResourceMutation({
    mutation: siteJoinDomainsAddMutation(),
    successMessage: t(($) => $.joinDomains.added),
    errorTitle: t(($) => $.joinDomains.addError),
    form: { showFieldErrors: (error) => showFieldErrors(form, error) },
    onDone,
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  function save(body: SiteAddJoinDomainInput) {
    mutation.mutate({ path: { workspaceId }, body })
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
    </SaveForm>
  )
}
