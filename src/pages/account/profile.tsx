import { Badge, Button, Divider, Group, Stack, Text, TextInput } from '@mantine/core'
import { modals } from '@mantine/modals'
import { useQueryClient, useSuspenseQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { FormActions } from '../../forms/FormActions.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteUserEmailChangeMutation,
  siteUserGetMeOptions,
  siteUserSignOutEverywhereMutation,
  siteUserUpdateMeMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteUserResource } from '../../generated/site/types.gen.ts'
import { zSiteEmailChangeInput, zSiteUpdateMeInput } from '../../generated/site/zod.gen.ts'
import { useActionModal } from '../../hooks/useActionModal.tsx'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { resolveLocale } from '../../i18n.ts'
import { Route as loginRoute } from '../../routes/login.tsx'
import { browserTimeZone, TIME_ZONES } from '../../utils/datetime.ts'
import { regionalFormatOptions } from '../../utils/regionalFormats.ts'
import { DeleteUserSection } from './DeleteUserForm.tsx'
import { OptionalConsentsSection } from './OptionalConsentsSection.tsx'

// The part of the User the profile form edits, as it is read and as the update takes it. An empty
// time zone follows the browser (ADR 0068), and an empty Regional format follows the Instance's
// language.
function profileOf({ name, timezone, regionalFormat }: SiteUserResource) {
  return { name, timezone, regionalFormat }
}

// ProfileForm starts from the loaded User: the parent renders it once the User is read. A save
// resets it to the User the server answered.
function ProfileForm({ user }: { user: SiteUserResource }) {
  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: profileOf(user),
    validators: {
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const updateMutation = useResourceMutation({
    mutation: siteUserUpdateMeMutation(),
    successMessage: t(($) => $.profile.updated),
    errorTitle: t(($) => $.profile.errorTitle),
    form,
    onDone: (updated) => form.reset(profileOf(updated)),
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(body: ReturnType<typeof profileOf>) {
    await updateMutation.mutateAsync({ body })
  }

  return (
    <SaveForm form={form} pending={updateMutation.isPending}>
      <Stack>
        <form.AppField name="name">
          {(field) => <field.TextField label={t(($) => $.profile.nameLabel)} required />}
        </form.AppField>
        <TextInput
          label={t(($) => $.profile.emailLabel)}
          value={user.email}
          disabled
          rightSectionWidth={110}
          rightSection={
            <Badge color={user.emailVerified ? 'teal' : 'gray'} variant="light">
              {user.emailVerified
                ? t(($) => $.profile.verifiedBadge)
                : t(($) => $.profile.unverifiedBadge)}
            </Badge>
          }
        />
        <form.AppField name="timezone">
          {(field) => (
            <field.SelectField
              label={t(($) => $.profile.timezoneLabel)}
              description={t(($) => $.profile.timezoneDescription)}
              placeholder={t(($) => $.profile.timezoneBrowser, { zone: browserTimeZone() })}
              data={TIME_ZONES}
              searchable
              clearable
            />
          )}
        </form.AppField>
        <form.AppField name="regionalFormat">
          {(field) => (
            <field.SelectField
              label={t(($) => $.profile.regionalFormatLabel)}
              description={t(($) => $.profile.regionalFormatDescription)}
              placeholder={t(($) => $.profile.regionalFormatDefault)}
              data={regionalFormatOptions(resolveLocale(), user.regionalFormat)}
              searchable
              clearable
            />
          )}
        </form.AppField>
        <Group justify="flex-end">
          <Button type="submit" loading={updateMutation.isPending}>
            {t(($) => $.actions.save)}
          </Button>
        </Group>
      </Stack>
    </SaveForm>
  )
}

// PasswordForm changes the password: the current one proves it is the User.
function PasswordForm({ onClose }: { onClose: () => void }) {
  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { currentPassword: '', newPassword: '' },
    validators: {
      // The form always sends both passwords, which the contract makes optional for a profile change
      // without one: `required()` types them as the form holds them and adds no check.
      onDynamic: zSiteUpdateMeInput.pick({ currentPassword: true, newPassword: true }).required(),
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const updateMutation = useResourceMutation({
    mutation: siteUserUpdateMeMutation(),
    successMessage: t(($) => $.profile.passwordChanged),
    errorTitle: t(($) => $.profile.passwordErrorTitle),
    form,
    onDone: onClose,
  })
  async function save(body: typeof form.state.values) {
    await updateMutation.mutateAsync({ body })
  }

  return (
    <SaveForm form={form} pending={updateMutation.isPending}>
      <Stack>
        <form.AppField name="currentPassword">
          {(field) => (
            <field.PasswordField
              label={t(($) => $.profile.currentPasswordLabel)}
              required
              data-autofocus
            />
          )}
        </form.AppField>
        <form.AppField name="newPassword">
          {(field) => <field.PasswordField label={t(($) => $.profile.newPasswordLabel)} required />}
        </form.AppField>
        <FormActions
          submitLabel={t(($) => $.profile.passwordSectionTitle)}
          loading={updateMutation.isPending}
          onCancel={onClose}
        />
      </Stack>
    </SaveForm>
  )
}

// EmailForm requests an email change; the new address must confirm via link.
function EmailForm({ onClose }: { onClose: () => void }) {
  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { newEmail: '', currentPassword: '' },
    validators: {
      onDynamic: zSiteEmailChangeInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const changeMutation = useResourceMutation({
    mutation: siteUserEmailChangeMutation(),
    successMessage: t(($) => $.profile.changeEmailSuccess),
    errorTitle: t(($) => $.profile.changeEmailErrorTitle),
    form,
    onDone: onClose,
  })
  async function save(body: typeof form.state.values) {
    await changeMutation.mutateAsync({ body })
  }

  return (
    <SaveForm form={form} pending={changeMutation.isPending}>
      <Stack>
        <form.AppField name="newEmail">
          {(field) => (
            <field.TextField
              label={t(($) => $.profile.newEmailLabel)}
              type="email"
              required
              data-autofocus
            />
          )}
        </form.AppField>
        <form.AppField name="currentPassword">
          {(field) => (
            <field.PasswordField
              label={t(($) => $.profile.currentPasswordForEmailLabel)}
              required
            />
          )}
        </form.AppField>
        <FormActions
          submitLabel={t(($) => $.profile.changeEmailButton)}
          loading={changeMutation.isPending}
          onCancel={onClose}
        />
      </Stack>
    </SaveForm>
  )
}

// SignInSection opens the change of the email and of the password, each in a modal.
function SignInSection() {
  const { t } = useTranslation()
  const email = useActionModal(
    t(($) => $.profile.emailSectionTitle),
    (close) => <EmailForm onClose={close} />,
  )
  const password = useActionModal(
    t(($) => $.profile.passwordSectionTitle),
    (close) => <PasswordForm onClose={close} />,
  )
  return (
    <Stack>
      <Divider label={t(($) => $.profile.signInSectionTitle)} />
      <Group justify="flex-end">
        <Button variant="default" onClick={email.open}>
          {t(($) => $.profile.emailSectionTitle)}
        </Button>
        <Button variant="default" onClick={password.open}>
          {t(($) => $.profile.passwordSectionTitle)}
        </Button>
      </Group>
      {email.modal}
      {password.modal}
    </Stack>
  )
}

// SessionsSection ends every session of the user, this browser's included, so
// it asks first and lands on the login screen. Nothing is lost, the user signs in
// again: the button and the confirmation are yellow for caution, red is kept for deletion.
function SessionsSection() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const queryClient = useQueryClient()

  const signOut = useResourceMutation({
    mutation: siteUserSignOutEverywhereMutation(),
    // The session ends: nothing of it is refreshed, the cache is cleared below.
    invalidate: false,
    errorTitle: t(($) => $.profile.signOutEverywhereErrorTitle),
    onDone: async () => {
      queryClient.clear()
      await navigate({ to: loginRoute.to })
    },
  })

  const confirm = () => {
    modals.openConfirmModal({
      title: t(($) => $.profile.signOutEverywhereTitle),
      children: <Text>{t(($) => $.profile.signOutEverywhereConfirm)}</Text>,
      labels: {
        cancel: t(($) => $.actions.cancel),
        confirm: t(($) => $.profile.signOutEverywhereButton),
      },
      confirmProps: { color: 'yellow' },
      onConfirm: () => signOut.mutate({}),
    })
  }

  return (
    <Stack>
      <Divider label={t(($) => $.profile.sessionsSectionTitle)} />
      <Text size="sm" c="dimmed">
        {t(($) => $.profile.signOutEverywhereDescription)}
      </Text>
      <Group justify="flex-end">
        <Button color="yellow" variant="light" loading={signOut.isPending} onClick={confirm}>
          {t(($) => $.profile.signOutEverywhereButton)}
        </Button>
      </Group>
    </Stack>
  )
}

export function ProfilePage() {
  const { t } = useTranslation()

  return (
    <Stack>
      <PageHeader title={t(($) => $.profile.title)} />

      <QueryBoundary fallback={<BlockSkeleton />} errorTitle={t(($) => $.profile.loadErrorTitle)}>
        <Profile />
      </QueryBoundary>
    </Stack>
  )
}

// Profile is every section of the page, shown once the User loads.
function Profile() {
  const user = useSuspenseQuery(siteUserGetMeOptions()).data

  return (
    <Stack>
      <ProfileForm user={user} />
      <SignInSection />
      <OptionalConsentsSection />
      <SessionsSection />
      <DeleteUserSection />
    </Stack>
  )
}
