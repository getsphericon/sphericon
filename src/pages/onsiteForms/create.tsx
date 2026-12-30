import { Button, Group, Radio, Stack, useModalCloseGuard } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { RoutedDialog } from '../../components/RoutedDialog.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { onsiteFormRules } from '../../generated/onsiteFormRules.gen.ts'
import {
  SiteOnsiteFormCreateInput as zSiteOnsiteFormCreateInput,
  SiteOnsiteFormFormat as zSiteOnsiteFormFormat,
  SiteOnsiteFormPurpose as zSiteOnsiteFormPurpose,
} from '../../generated/site-orval/forms.ts'
import { SiteOnsiteFormFormat, SiteOnsiteFormPurpose } from '../../generated/site-orval/models.ts'
import { getSiteBrandKitGetSuspenseQueryOptions } from '../../generated/site-orval/site-brand-kit/site-brand-kit.ts'
import { useSiteOnsiteFormsCreate } from '../../generated/site-orval/site-on-site-forms/site-on-site-forms.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { i18n } from '../../i18n.ts'
import { Route as listRoute } from '../../routes/workspaces/$workspaceId/onsite-forms.tsx'
import { Route as editRoute } from '../../routes/workspaces/$workspaceId/onsite-forms_/$onsiteFormId/edit.tsx'
import { starterDocument } from './document.ts'
import { FormFormat, FormPurpose } from './state.tsx'

// What the dialog asks: what to show and its Format, which the form keeps from then on (ADR 0085),
// its name, and the Placement an embedded one fills.
const createForm = zSiteOnsiteFormCreateInput
  .pick({ name: true })
  .extend({
    name: zSiteOnsiteFormCreateInput.shape.name.trim().min(1),
    purpose: zSiteOnsiteFormPurpose,
    format: zSiteOnsiteFormFormat,
    placement: z.string().trim(),
  })
  .refine(({ format, placement }) => format !== 'embedded' || placement !== '', {
    path: ['placement'],
    error: () => i18n.t(($) => $.onsiteForms.placementRequired),
  })
type CreateValues = z.infer<typeof createForm>

// A banner asks for nothing, so it has none of the formats whose rules always ask.
const offeredFormats = (purpose: SiteOnsiteFormPurpose) =>
  Object.values(SiteOnsiteFormFormat).filter(
    (format) =>
      purpose === SiteOnsiteFormPurpose.capture ||
      !onsiteFormRules.signupFormats.some((asked) => asked === format),
  )

// The dialog is over the list, at an address of its own (ADR 0348).
export function NewOnsiteFormModal() {
  const { t } = useTranslation()
  const { workspaceId } = listRoute.useParams()
  return (
    <RoutedDialog list={listRoute.to} title={t(($) => $.onsiteForms.create)}>
      {() => (
        <QueryBoundary fallback={<BlockSkeleton />} errorTitle={t(($) => $.onsiteForms.loadError)}>
          <CreateFormBody workspaceId={workspaceId} />
        </QueryBoundary>
      )}
    </RoutedDialog>
  )
}

function CreateFormBody({ workspaceId }: { workspaceId: string }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const cancel = useModalCloseGuard()
  const navigate = useNavigate()
  const { data: kit } = useSuspenseQuery(getSiteBrandKitGetSuspenseQueryOptions(workspaceId))
  const blank: CreateValues = {
    name: '',
    purpose: SiteOnsiteFormPurpose.capture,
    format: SiteOnsiteFormFormat.popup,
    placement: '',
  }
  const form = useAppForm({
    defaultValues: blank,
    validators: {
      onDynamic: createForm,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, create(value)),
    },
  })
  const mutation = useSiteOnsiteFormsCreate({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.onsiteForms.created)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.onsiteForms.saveError),
          form,
        ),
    },
  })
  async function create({ name, purpose, format, placement }: CreateValues) {
    await mutation.mutateAsync(
      {
        workspaceId,
        data: {
          name,
          format,
          definition: {
            ...(format === 'embedded' && { placement }),
            content: starterDocument(
              t,
              {
                background: kit.backgroundColor,
                text: kit.textColor,
                accent: kit.accentColor,
                accentText: kit.buttonTextColor,
              },
              purpose,
            ),
            // A form does not ask the known by default (ADR 0092); a banner asks nobody for anything.
            audience: purpose === SiteOnsiteFormPurpose.notice ? 'everyone' : 'anonymous',
            priority: 'normal',
            closeFrequency: 'afterDays',
            closeFrequencyDays: 7,
          },
        },
      },
      {
        // Opens the new draft's editor. A callback of the call, so it does not run once the dialog
        // is gone.
        onSuccess: (created) =>
          void navigate({
            to: editRoute.to,
            params: { workspaceId, onsiteFormId: created.id },
            replace: true,
            ignoreBlocker: true,
          }),
      },
    )
  }

  // Still pending once created, until the draft's editor opens.
  const pending = mutation.isPending || mutation.isSuccess

  return (
    <SaveForm form={form} pending={pending}>
      <Stack>
        <form.AppField
          name="purpose"
          listeners={{
            // A format the new purpose does not offer gives way to the first one it does.
            onChange: ({ value }) => {
              const offered = offeredFormats(value)
              if (!offered.includes(form.getFieldValue('format')) && offered[0]) {
                form.setFieldValue('format', offered[0])
              }
            },
          }}
        >
          {(field) => (
            <field.RadioGroupField label={t(($) => $.onsiteForms.whatToShow)} withBlockChildren>
              <Stack gap="xs">
                <Radio
                  value={SiteOnsiteFormPurpose.capture}
                  label={<FormPurpose purpose={SiteOnsiteFormPurpose.capture} />}
                  description={t(($) => $.onsiteForms.whatFormHint)}
                />
                <Radio
                  value={SiteOnsiteFormPurpose.notice}
                  label={<FormPurpose purpose={SiteOnsiteFormPurpose.notice} />}
                  description={t(($) => $.onsiteForms.whatBannerHint)}
                />
              </Stack>
            </field.RadioGroupField>
          )}
        </form.AppField>
        <form.Subscribe selector={(state) => state.values}>
          {({ purpose, format }) => (
            <>
              <form.AppField name="format">
                {(field) => (
                  <field.RadioGroupField label={t(($) => $.onsiteForms.format)} withBlockChildren>
                    <Stack gap="xs">
                      {offeredFormats(purpose).map((value) => (
                        <Radio key={value} value={value} label={<FormFormat format={value} />} />
                      ))}
                    </Stack>
                  </field.RadioGroupField>
                )}
              </form.AppField>
              {format === 'embedded' && (
                <form.AppField name="placement">
                  {(field) => (
                    <field.TextField
                      label={t(($) => $.onsiteForms.placement)}
                      description={t(($) => $.onsiteForms.placementDescription)}
                      withAsterisk
                    />
                  )}
                </form.AppField>
              )}
            </>
          )}
        </form.Subscribe>
        <form.AppField name="name">
          {(field) => (
            <field.TextField label={t(($) => $.onsiteForms.name)} withAsterisk data-autofocus />
          )}
        </form.AppField>
        <Group justify="flex-end">
          <Button variant="default" onClick={cancel}>
            {t(($) => $.actions.cancel)}
          </Button>
          <Button type="submit" loading={pending}>
            {t(($) => $.actions.continue)}
          </Button>
        </Group>
      </Stack>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={pending} />
      </form.AppForm>
    </SaveForm>
  )
}
