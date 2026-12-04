import { Button, Group, Modal, Stack, Text, Title } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { LeaveDialog } from '../../../components/LeaveDialog.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { showFieldErrors } from '../../../forms/showFieldErrors.ts'
import { useAppForm } from '../../../forms/useAppForm.ts'
import {
  siteWorkspacesGetOptions,
  siteWorkspacesSetLinkIdentityMutation,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteWorkspaceResource } from '../../../generated/site/types.gen.ts'
import { zSiteSetLinkIdentityInput } from '../../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../../hooks/useResourceMutation.ts'
import { maxItemsOf } from '../../../utils/bounds.ts'
import { can } from '../../../utils/permissions.ts'

const LINK_IDENTITY_HOSTS = maxItemsOf(zSiteSetLinkIdentityInput.shape.linkIdentityHosts)

// The settings as the form holds them: the update's input, which the read Workspace is (ADR 0206).
type LinkIdentityValues = z.input<typeof zSiteSetLinkIdentityInput>

// The switch and the hostnames of the Workspace's own sites, where its tracker runs, over the
// Workspace as read. A Save the server accepts closes the modal.
function LinkIdentityForm({ workspaceId, onClose }: { workspaceId: string; onClose: () => void }) {
  const { t } = useTranslation()
  const path = { workspaceId }
  const { data } = useSuspenseQuery(siteWorkspacesGetOptions({ path }))
  const values: LinkIdentityValues = data
  const form = useAppForm({
    defaultValues: values,
    validators: { onChange: zSiteSetLinkIdentityInput },
    onSubmit: ({ value }) => save(value),
  })
  const mutation = useResourceMutation({
    mutation: siteWorkspacesSetLinkIdentityMutation(),
    successMessage: t(($) => $.settings.saved),
    errorTitle: t(($) => $.settings.linkIdentity.errorTitle),
    form: { showFieldErrors: (error) => showFieldErrors(form, error) },
    onDone: onClose,
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  function save(value: LinkIdentityValues) {
    mutation.mutate({ path, body: value })
  }
  // isDirty stays once a field changed, even when it is typed back; this follows the values.
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)

  return (
    <>
      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          <form.AppField name="linkIdentityEnabled">
            {(field) => (
              <field.SwitchField
                data-autofocus
                label={t(($) => $.settings.linkIdentity.enabledLabel)}
              />
            )}
          </form.AppField>
          <form.AppField name="linkIdentityHosts">
            {(field) => (
              <field.TagsField
                label={t(($) => $.settings.linkIdentity.hostsLabel)}
                description={t(($) => $.settings.linkIdentity.hostsDescription)}
                maxTags={LINK_IDENTITY_HOSTS}
                splitChars={[',', ' ']}
                acceptValueOnBlur
              />
            )}
          </form.AppField>
          <Group justify="flex-end">
            <Button variant="default" onClick={onClose}>
              {t(($) => $.actions.cancel)}
            </Button>
            <Button type="submit" loading={mutation.isPending}>
              {t(($) => $.actions.save)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
      {/* A pending Save carries the changes: leaving then loses nothing. */}
      <LeaveDialog dirty={changed && !mutation.isPending} message={t(($) => $.leave.message)} />
    </>
  )
}

// LinkIdentitySection shows the Workspace's Link identity tokens (ADR 0160): whether the click of a
// tracked link to one of its own sites carries the recipient's token, which the tracker there turns
// into the binding of the anonymous visitor. Every member sees the setting; an Owner or Admin
// changes it in a modal.
export function LinkIdentitySection({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  const [opened, { open, close }] = useDisclosure(false)
  const hosts = workspace.linkIdentityHosts.join(', ')

  return (
    <Stack gap="xs">
      <Title order={4}>{t(($) => $.settings.linkIdentity.title)}</Title>
      <Text size="sm" c="dimmed">
        {t(($) => $.settings.linkIdentity.description)}
      </Text>
      <Group gap="xs">
        <Text size="sm">
          {workspace.linkIdentityEnabled
            ? t(($) => $.settings.linkIdentity.on, { hosts })
            : t(($) => $.settings.linkIdentity.off)}
        </Text>
        {can(workspace, 'workspace:update') ? (
          <Button variant="subtle" size="compact-sm" onClick={open}>
            {t(($) => $.settings.linkIdentity.change)}
          </Button>
        ) : null}
      </Group>
      <Modal opened={opened} onClose={close} title={t(($) => $.settings.linkIdentity.title)}>
        {opened && (
          <QueryBoundary
            fallback={<BlockSkeleton />}
            errorTitle={t(($) => $.settings.linkIdentity.loadError)}
          >
            <LinkIdentityForm workspaceId={workspace.id} onClose={close} />
          </QueryBoundary>
        )}
      </Modal>
    </Stack>
  )
}
