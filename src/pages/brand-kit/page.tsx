import { Button, Fieldset, Group, Image, Input, SimpleGrid, Stack, Text } from '@mantine/core'
import { useDebouncedValue } from '@mantine/hooks'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQueries } from '@tanstack/react-query'
import { isEqual } from 'es-toolkit'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { EmailMessageEditor } from '../../components/EmailMessageEditor.tsx'
import { LintWarnings } from '../../components/LintWarnings.tsx'
import { MessageStyleFields } from '../../components/MessageStyleFields.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { PictureUploadButton } from '../../components/PictureUploadButton.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { SiteSaveBrandKitInput as zSiteSaveBrandKitInput } from '../../generated/site-orval/forms.ts'
import type { BrandKitResource } from '../../generated/site-orval/models.ts'
import {
  getSiteBrandKitGetSuspenseQueryOptions,
  useSiteBrandKitRecreateStarterTemplates,
  useSiteBrandKitSave,
} from '../../generated/site-orval/site-brand-kit/site-brand-kit.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as brandKitRoute } from '../../routes/workspaces/$workspaceId/brand-kit.tsx'
import { NOTHING_BOUND } from '../../utils/mergeTags.ts'
import { brandStyle } from '../../utils/messageStyle.ts'
import { can } from '../../utils/permissions.ts'
import { isPictureAddress } from '../../utils/pictures.ts'
import { workspaceOptions } from '../../utils/workspace.ts'

// The kit as the form holds it: the save's input, which the read is.
type BrandKitValues = z.input<typeof zSiteSaveBrandKitInput>

// The blocks a footer is written in (ADR 0255): text, headings, a divider, a picture and an emoji. A
// footer is paragraphs with the two merge tags; the other Email blocks are a message's.
const FOOTER_MENU = [
  'paragraph',
  'heading',
  'heading_2',
  'heading_3',
  'divider',
  'image',
  'emoji',
] as const

// The kit holds a message's style as seven fields of its own, beside its logo, website and footer.
const STYLE_FIELDS = {
  backgroundColor: 'backgroundColor',
  textColor: 'textColor',
  headingFont: 'headingFont',
  bodyFont: 'bodyFont',
  accentColor: 'accentColor',
  buttonTextColor: 'buttonTextColor',
  buttonRadius: 'buttonRadius',
} as const

// What the page shows of the stored kit under its form: the first save's hint, the recreation of
// the starter Templates once it is saved, or that the person may only read it. The recreation acts
// on the stored kit, so it waits while the form holds a change or saves one.
function BrandKitActions({
  workspaceId,
  kit,
  canChange,
  busy,
}: {
  workspaceId: string
  kit: BrandKitResource
  canChange: boolean
  busy: boolean
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const confirm = useConfirmation()
  const recreateMutation = useSiteBrandKitRecreateStarterTemplates({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.brandKit.recreated)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.brandKit.recreateErrorTitle),
        ),
    },
  })

  const confirmRecreate = () => {
    confirm({
      title: t(($) => $.brandKit.recreateTitle),
      description: t(($) => $.brandKit.recreateDescription),
      confirmLabel: t(($) => $.brandKit.recreateConfirm),
      onConfirm: () => recreateMutation.mutate({ workspaceId }),
    })
  }

  if (!canChange) {
    return (
      <Text c="dimmed" size="sm">
        {t(($) => $.brandKit.readOnly)}
      </Text>
    )
  }
  if (!kit.saved) {
    return (
      <Text c="dimmed" size="sm">
        {t(($) => $.brandKit.firstSaveHint)}
      </Text>
    )
  }
  return (
    <Group justify="flex-end">
      <Button
        variant="default"
        loading={recreateMutation.isPending}
        disabled={busy}
        onClick={confirmRecreate}
      >
        {t(($) => $.brandKit.recreateButton)}
      </Button>
    </Group>
  )
}

// The logo at the address the form holds. The picture follows the address once typing pauses, so
// each keystroke fetches nothing.
function LogoPreview({ url }: { url: string }) {
  const { t } = useTranslation()
  const [shown] = useDebouncedValue(url, 400)
  if (!isPictureAddress(shown)) {
    return null
  }
  return (
    <Image src={shown.trim()} alt={t(($) => $.brandKit.logoAlt)} h={48} w="auto" fit="contain" />
  )
}

// BrandKitPage edits the Workspace's Brand kit (ADR 0040): the colors, fonts, logo, website,
// button style and footer the editor offers. Saving it needs brand_kit:manage; every member sees it.
// Saving it changes no message already written.
export function BrandKitPage() {
  const { t } = useTranslation()
  const { workspaceId } = brandKitRoute.useParams()

  return (
    <Stack>
      <PageHeader title={t(($) => $.brandKit.title)} description="brandKit" />
      <QueryBoundary fallback={<BlockSkeleton />} errorTitle={t(($) => $.brandKit.loadErrorTitle)}>
        <BrandKit workspaceId={workspaceId} />
      </QueryBoundary>
    </Stack>
  )
}

// BrandKit reads the kit and the caller's Workspace; the page's boundary shows the load and its
// failure. The form edits the kit as read (ADR 0206): Save sends it whole with the edits, the server
// ignores what it does not take (whether it is saved, when, its revision) and the last save wins
// (ADR 0205). The kit the server answered is the form's new start, so the form is clean once saved.
function BrandKit({ workspaceId }: { workspaceId: string }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const [{ data: workspace }, { data: kit }] = useSuspenseQueries({
    queries: [workspaceOptions(workspaceId), getSiteBrandKitGetSuspenseQueryOptions(workspaceId)],
  })
  const values: BrandKitValues = kit
  const form = useAppForm({
    defaultValues: values,
    validators: {
      onDynamic: zSiteSaveBrandKitInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useSiteBrandKitSave({
    mutation: {
      onSuccess: (saved) => {
        actionFeedback.success(t(($) => $.brandKit.saved))
        return form.reset(saved)
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.brandKit.errorTitle),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(value: BrandKitValues) {
    await mutation.mutateAsync({ workspaceId, data: value })
  }
  // isDirty stays once a field changed, even when it is typed back; this follows the values.
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)
  // The footer's editor reads its document once; a restore of the default mounts it again.
  const [restores, setRestores] = useState(0)
  // The footer is drawn in the style the form holds, as a message is in its own.
  const style = useSelector(form.store, (state) => brandStyle(state.values), { compare: isEqual })

  if (!workspace) {
    return null
  }
  // Read only without brand_kit:manage: the API refuses the save of everyone else.
  const canChange = can(workspace, 'brand_kit:manage')
  return (
    <Stack>
      <SaveForm form={form} pending={mutation.isPending}>
        <Fieldset variant="unstyled" disabled={!canChange}>
          <Stack>
            <SimpleGrid cols={{ base: 1, sm: 2 }}>
              <MessageStyleFields form={form} fields={STYLE_FIELDS} />
              <Stack gap="xs">
                <form.AppField name="logoUrl">
                  {(field) => (
                    <field.TextField
                      label={t(($) => $.brandKit.logoUrlLabel)}
                      description={t(($) => $.brandKit.logoUrlDescription)}
                    />
                  )}
                </form.AppField>
                {/* An instance with no storage for uploads takes the logo by its address alone. */}
                {canChange && !workspace.imageUploadAvailable && (
                  <Text size="sm" c="dimmed">
                    {t(($) => $.brandKit.logoStorageOff)}
                  </Text>
                )}
                <Group>
                  {canChange && workspace.imageUploadAvailable && (
                    <PictureUploadButton
                      workspaceId={workspaceId}
                      label={t(($) => $.brandKit.logoUpload)}
                      errorTitle={t(($) => $.brandKit.logoUploadErrorTitle)}
                      onUploaded={(url) => form.setFieldValue('logoUrl', url)}
                    />
                  )}
                  <form.Subscribe selector={(state) => state.values.logoUrl}>
                    {(logoUrl) => <LogoPreview url={logoUrl} />}
                  </form.Subscribe>
                </Group>
              </Stack>
              <form.AppField name="websiteUrl">
                {(field) => (
                  <field.TextField
                    label={t(($) => $.brandKit.websiteUrlLabel)}
                    description={t(($) => $.brandKit.websiteUrlDescription)}
                  />
                )}
              </form.AppField>
            </SimpleGrid>
            <Input.Wrapper
              withBlockChildren
              label={t(($) => $.brandKit.footerLabel)}
              description={t(($) => $.brandKit.footerDescription)}
            >
              <form.AppField name="footer">
                {(field) => (
                  <>
                    <EmailMessageEditor
                      // The editor reads its document once: a restore mounts it again.
                      key={restores}
                      menuItems={FOOTER_MENU}
                      // No footer set shows the default one: the kit follows it again.
                      doc={field.state.value.length === 0 ? kit.defaultFooter : field.state.value}
                      onChange={field.handleChange}
                      messageStyle={style}
                      bound={NOTHING_BOUND}
                      actions={
                        <>
                          <LintWarnings warnings={kit.footerWarnings} compact />
                          {canChange && (
                            <Button
                              size="compact-sm"
                              variant="default"
                              onClick={() => {
                                // None set: the save stores no footer, so the kit follows the default
                                // as it changes (ADR 0255).
                                field.handleChange([])
                                setRestores((n) => n + 1)
                              }}
                            >
                              {t(($) => $.brandKit.footerRestore)}
                            </Button>
                          )}
                        </>
                      }
                    />
                    <field.ErrorText />
                  </>
                )}
              </form.AppField>
              <Text size="sm" c="dimmed">
                {t(($) => $.brandKit.footerNote)}
              </Text>
            </Input.Wrapper>
            {canChange && (
              <Group justify="flex-end">
                <Button type="submit" loading={mutation.isPending}>
                  {t(($) => $.actions.save)}
                </Button>
              </Group>
            )}
          </Stack>
        </Fieldset>
      </SaveForm>
      <BrandKitActions
        workspaceId={workspaceId}
        kit={kit}
        canChange={canChange}
        busy={changed || mutation.isPending}
      />
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={mutation.isPending} />
      </form.AppForm>
    </Stack>
  )
}
