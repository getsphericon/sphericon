import { Button, Group, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { RemoteAvatar } from '../../components/RemoteAvatar.tsx'
import { ViewLink } from '../../components/ResourceLinks.tsx'
import { RoutedDialog } from '../../components/RoutedDialog.tsx'
import { AnchorLink, ButtonLink } from '../../components/RouterLink.tsx'
import { BlockSkeleton, PageSkeleton } from '../../components/Skeletons.tsx'
import { FormActions } from '../../forms/FormActions.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { SiteUpdateContactInput as zSiteUpdateContactInput } from '../../generated/site-orval/forms.ts'
import { getSiteContactConsentsGetSuspenseQueryOptions } from '../../generated/site-orval/site-consent/site-consent.ts'
import {
  getSiteContactsGetSuspenseQueryOptions,
  useSiteContactsCreate,
  useSiteContactsUpdate,
} from '../../generated/site-orval/site-contacts/site-contacts.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as contactsRoute } from '../../routes/workspaces/$workspaceId/contacts.tsx'
import { Route as contactsEditRoute } from '../../routes/workspaces/$workspaceId/contacts_/$contactId/edit.tsx'
import { Route as contactsDetailRoute } from '../../routes/workspaces/$workspaceId/contacts_/$contactId/index.tsx'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { contactName } from '../../utils/contactName.ts'
import { channelConsent } from './channelConsent.ts'
import { ContactFields } from './ContactFields.tsx'
import { blankContact, contactValues } from './contactSchema.ts'
import type { ContactValues } from './contactSchema.ts'
import { CustomFieldsEditor } from './CustomFieldsEditor.tsx'

// The create form over the list, at an address of its own (ADR 0348): a success closes it, and the
// list reads the new Contact again (src/queryClient.ts). A Contact whose address looks like a typo
// opens its page instead, which asks about it (ADR 0238). The body mounts with the modal, so every
// opening starts blank. It asks for who the Contact is (the keys, the name, the tags); the profile
// is edited on its page. Every Member may add a Contact, so it asks for no Permission.
export function NewContactModal() {
  const { t } = useTranslation()
  return (
    <RoutedDialog list={contactsRoute.to} title={t(($) => $.form.createTitle)}>
      {(close) => <ContactCreate onClose={close} />}
    </RoutedDialog>
  )
}

function ContactCreate({ onClose }: { onClose: (options?: { replace?: boolean }) => void }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const navigate = useNavigate()
  const form = useAppForm({
    defaultValues: blankContact,
    validators: {
      onDynamic: zSiteUpdateContactInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useSiteContactsCreate({
    mutation: {
      onSuccess: () => {
        actionFeedback.success(t(($) => $.notifications.contactCreated))
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.saveErrorTitle),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(value: ContactValues) {
    // A callback of the call, not of the hook: it does not run once the dialog is gone, so a late
    // success never pulls the person off the page they went to.
    await mutation.mutateAsync(
      { workspaceId, data: value },
      {
        onSuccess: ({ id: contactId, email, suggestedEmail }) => {
          if (suggestedEmail === null) {
            onClose({ replace: true })
            return
          }
          void navigate({
            to: contactsDetailRoute.to,
            params: { workspaceId, contactId },
            state: { emailTypo: { email, suggestion: suggestedEmail } },
            replace: true,
            ignoreBlocker: true,
          })
        },
      },
    )
  }

  // Still pending once created, until the dialog is gone: the Contact's page takes a load to open.
  const pending = mutation.isPending || mutation.isSuccess

  return (
    <SaveForm form={form} pending={pending}>
      <Stack>
        <ContactFields form={form} profile={false} phoneNote={false} />
        <FormActions loading={pending} onCancel={() => onClose()} />
      </Stack>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={pending} />
      </form.AppForm>
    </SaveForm>
  )
}

export function ContactEditPage() {
  const { t } = useTranslation()
  const { contactId } = contactsEditRoute.useParams()
  return (
    <QueryBoundary fallback={<PageSkeleton />} errorTitle={t(($) => $.alerts.loadErrorTitle)}>
      {/* Another Contact's edit is a form of its own, not this one with other values. */}
      <ContactEdit key={contactId} />
    </QueryBoundary>
  )
}

// The edit of a read Contact (ADR 0205): its Save blocks the form and sends the form's values, and
// the Contact the server answered is the form's new start, so the form is clean once it is saved.
// The defaults are read from the query on every render; by the time the answer resets the form,
// the query holds it too (the QueryClient reads every query again first).
function ContactEdit() {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { workspaceId, contactId } = contactsEditRoute.useParams()

  const { data } = useSuspenseQuery(getSiteContactsGetSuspenseQueryOptions(workspaceId, contactId))
  const contact = contactValues(data)
  const form = useAppForm({
    defaultValues: contact,
    validators: {
      onDynamic: zSiteUpdateContactInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useSiteContactsUpdate({
    mutation: {
      onSuccess: (updated) => {
        actionFeedback.success(t(($) => $.notifications.contactUpdated))
        return form.reset(contactValues(updated))
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.saveErrorTitle),
          form,
        ),
    },
  })
  async function save(value: ContactValues) {
    await mutation.mutateAsync({ workspaceId, contactId, data: value })
  }
  // Consent to texts is for a number (ADR 0274): replacing one that has a Confirmation says so before
  // Save. Clearing it, or typing a number into an empty field, loses nothing the server warns of.
  const phone = useSelector(form.store, (state) => state.values.phone)
  const consent = useQuery({
    ...getSiteContactConsentsGetSuspenseQueryOptions(workspaceId, contactId),
    enabled: contact.phone !== '',
  })
  // Only a Confirmation known to exist warns: not while the read loads, when it fails, or when the
  // Contact has no entry on SMS.
  const confirmed = (channelConsent(consent.data, 'sms')?.confirmation ?? null) !== null
  const phoneNote = contact.phone !== '' && phone !== '' && phone !== contact.phone && confirmed

  const name = contactName(data)

  return (
    <Stack>
      {/* The header names the Contact, under the trail to its list (docs/standards/ui.md, "Page
          header"). */}
      <PageHeader
        title={name === '' ? t(($) => $.actions.edit) : t(($) => $.actions.editNamed, { name })}
        description="contacts"
        trail={
          <AnchorLink to={contactsRoute.to} params={{ workspaceId }}>
            {t(($) => $.nav.contacts)}
          </AnchorLink>
        }
        leftSection={<RemoteAvatar size="md" name={name} url={data.avatar} />}
      >
        <ViewLink target={{ to: contactsDetailRoute.to, params: { workspaceId, contactId } }} />
      </PageHeader>
      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          <ContactFields form={form} profile phoneNote={phoneNote} />
          <QueryBoundary
            fallback={<BlockSkeleton />}
            errorTitle={t(($) => $.alerts.customFieldLoadErrorTitle)}
          >
            <form.AppField name="customFields">
              {() => (
                <CustomFieldsEditor workspaceId={workspaceId} stored={data.customFields ?? {}} />
              )}
            </form.AppField>
          </QueryBoundary>
          <Group justify="flex-end">
            <ButtonLink
              variant="default"
              to={contactsDetailRoute.to}
              params={{ workspaceId, contactId }}
            >
              {t(($) => $.actions.cancel)}
            </ButtonLink>
            <Button type="submit" loading={mutation.isPending}>
              {t(($) => $.actions.save)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={mutation.isPending} />
      </form.AppForm>
    </Stack>
  )
}
