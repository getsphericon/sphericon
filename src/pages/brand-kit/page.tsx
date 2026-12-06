import { Button, Fieldset, Group, Image, SimpleGrid, Stack, Text } from '@mantine/core'
import { useDebouncedValue } from '@mantine/hooks'
import { modals } from '@mantine/modals'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQueries } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { LeaveDialog } from '../../components/LeaveDialog.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteBrandKitGetOptions,
  siteBrandKitRecreateStarterTemplatesMutation,
  siteBrandKitSaveMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { BrandKitResource } from '../../generated/site/types.gen.ts'
import { zSiteSaveBrandKitInput } from '../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as brandKitRoute } from '../../routes/workspaces/$workspaceId/brand-kit.tsx'
import { boundsOf } from '../../utils/bounds.ts'
import { can } from '../../utils/permissions.ts'
import { workspaceOptions } from '../../utils/workspace.ts'
import { LogoUpload } from './LogoUpload.tsx'

// The contract's bounds (TypeSpec -> zod) are the single source for the inputs' range.
const RADIUS = boundsOf(zSiteSaveBrandKitInput.shape.buttonRadius)
const FOOTER = zSiteSaveBrandKitInput.shape.footerText

// The kit as the form holds it: the save's input, which the read is.
type BrandKitValues = z.input<typeof zSiteSaveBrandKitInput>

// shown is whether the page loads the logo's address as a picture: an http or https address.
function shown(address: string): boolean {
  const url = URL.parse(address.trim())
  return url !== null && (url.protocol === 'http:' || url.protocol === 'https:')
}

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
  const { t } = useTranslation()
  const recreateMutation = useResourceMutation({
    mutation: siteBrandKitRecreateStarterTemplatesMutation(),
    successMessage: t(($) => $.brandKit.recreated),
    errorTitle: t(($) => $.brandKit.recreateErrorTitle),
  })

  const confirmRecreate = () => {
    modals.openConfirmModal({
      title: t(($) => $.brandKit.recreateTitle),
      children: <Text>{t(($) => $.brandKit.recreateDescription)}</Text>,
      labels: {
        cancel: t(($) => $.actions.cancel),
        confirm: t(($) => $.brandKit.recreateConfirm),
      },
      onConfirm: () => recreateMutation.mutate({ path: { workspaceId } }),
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

// BrandKitPage edits the Workspace's Brand kit (ADR 0040): the colors, fonts, logo, website,
// button style and footer the editor offers. Saving it needs brand_kit:manage; every member sees it.
// Saving it changes no message already written.
export function BrandKitPage() {
  const { t } = useTranslation()
  const { workspaceId } = brandKitRoute.useParams()

  return (
    <Stack>
      <PageHeader title={t(($) => $.brandKit.title)} />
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
  const { t } = useTranslation()
  const [{ data: workspace }, { data: kit }] = useSuspenseQueries({
    queries: [workspaceOptions(workspaceId), siteBrandKitGetOptions({ path: { workspaceId } })],
  })
  const values: BrandKitValues = kit
  const form = useAppForm({
    defaultValues: values,
    validators: { onChange: zSiteSaveBrandKitInput },
    onSubmit: ({ value }) => save(value),
  })
  const mutation = useResourceMutation({
    mutation: siteBrandKitSaveMutation(),
    successMessage: t(($) => $.brandKit.saved),
    errorTitle: t(($) => $.brandKit.errorTitle),
    form,
    onDone: (saved) => form.reset(saved),
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  function save(value: BrandKitValues) {
    mutation.mutate({ path: { workspaceId }, body: value })
  }
  // isDirty stays once a field changed, even when it is typed back; this follows the values.
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)
  // The picture follows the address once typing pauses, so each keystroke fetches nothing.
  const [logoUrl] = useDebouncedValue(
    useSelector(form.store, (state) => state.values.logoUrl),
    400,
  )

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
              <form.AppField name="accentColor">
                {(field) => (
                  <field.ColorField label={t(($) => $.brandKit.accentColorLabel)} format="hex" />
                )}
              </form.AppField>
              <form.AppField name="buttonTextColor">
                {(field) => (
                  <field.ColorField
                    label={t(($) => $.brandKit.buttonTextColorLabel)}
                    format="hex"
                  />
                )}
              </form.AppField>
              <form.AppField name="textColor">
                {(field) => (
                  <field.ColorField label={t(($) => $.brandKit.textColorLabel)} format="hex" />
                )}
              </form.AppField>
              <form.AppField name="backgroundColor">
                {(field) => (
                  <field.ColorField
                    label={t(($) => $.brandKit.backgroundColorLabel)}
                    format="hex"
                  />
                )}
              </form.AppField>
              <form.AppField name="headingFont">
                {(field) => (
                  <field.TextField
                    label={t(($) => $.brandKit.headingFontLabel)}
                    description={t(($) => $.brandKit.fontDescription)}
                  />
                )}
              </form.AppField>
              <form.AppField name="bodyFont">
                {(field) => (
                  <field.TextField
                    label={t(($) => $.brandKit.bodyFontLabel)}
                    description={t(($) => $.brandKit.fontDescription)}
                  />
                )}
              </form.AppField>
              <form.AppField name="buttonRadius">
                {(field) => (
                  <field.NumberField
                    label={t(($) => $.brandKit.buttonRadiusLabel)}
                    min={RADIUS.min}
                    max={RADIUS.max}
                    allowDecimal={false}
                  />
                )}
              </form.AppField>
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
                    <LogoUpload
                      workspaceId={workspaceId}
                      onUploaded={(url) => form.setFieldValue('logoUrl', url)}
                    />
                  )}
                  {shown(logoUrl) && (
                    <Image
                      src={logoUrl.trim()}
                      alt={t(($) => $.brandKit.logoAlt)}
                      h={48}
                      w="auto"
                      fit="contain"
                    />
                  )}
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
            <form.AppField name="footerText">
              {(field) => (
                <field.TextareaField
                  label={t(($) => $.brandKit.footerTextLabel)}
                  description={t(($) => $.brandKit.footerTextDescription)}
                  autosize
                  minRows={2}
                  maxLength={FOOTER.maxLength ?? undefined}
                />
              )}
            </form.AppField>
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
      {/* A pending Save carries the changes: leaving then loses nothing. */}
      <LeaveDialog dirty={changed && !mutation.isPending} message={t(($) => $.leave.message)} />
    </Stack>
  )
}
