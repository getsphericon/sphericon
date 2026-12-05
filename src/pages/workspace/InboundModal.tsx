import { Alert, Button, Group, Input, Modal, Stack, Text } from '@mantine/core'
import type CoreForm from '@rjsf/core'
import { Form } from '@rjsf/mantine'
import { customizeValidator } from '@rjsf/validator-ajv8'
import { useSelector } from '@tanstack/react-form'
import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import ajvFormats from 'ajv-formats'
import { Ajv2020 } from 'ajv/dist/2020.js'
import { useRef } from 'react'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { CodeBlock } from '../../components/CodeBlock.tsx'
import { CopyTextButton } from '../../components/CopyTextButton.tsx'
import { LeaveDialog } from '../../components/LeaveDialog.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteIntegrationsGetOptions,
  siteIntegrationsRegenerateKeyMutation,
  siteIntegrationsUpdateMutation,
  sitePresetsListOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteIntegrationResource } from '../../generated/site/types.gen.ts'
import { zSiteUpdateIntegrationInput } from '../../generated/site/zod.gen.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { getProblemFieldErrors } from '../../utils/apiErrors.ts'
import { useIntegrationGone } from './integrationGone.ts'
import { formSchema, formUi, serverErrors } from './presetParams.ts'
import type { PresetParams } from './presetParams.ts'

// A Preset's params are full JSON Schema 2020-12 (a custom Preset may use any of it), so the form
// validates by an Ajv of that draft, set up as rjsf sets up its own, `format`s included
// (ajv-formats, called by `.default`: under nodenext its default import is the CommonJS module).
// The server stays the authority: its refusal lands on the fields too.
const validator = customizeValidator<PresetParams>({
  extenderFn: () =>
    ajvFormats.default(
      new Ajv2020({ allErrors: true, multipleOfPrecision: 8, strict: false, verbose: true }),
    ),
})

// The Integration as the form holds it: the update's input, which the read is (ADR 0206). Its
// params are read without their secrets, and a secret left blank keeps the stored one.
type InboundValues = z.input<typeof zSiteUpdateIntegrationInput>

// Whether a refusal names the params alone: the generated form shows it (serverErrors), and no
// toast repeats it.
function refusesParamsOnly(error: unknown) {
  const names = Object.keys(getProblemFieldErrors(error) ?? {})
  return names.length > 0 && names.every((name) => name === 'params' || name.startsWith('params.'))
}

// The inbound side of the Integration as read (ADR 0037): its hook URL with the operations on it,
// and the Preset its provider callbacks are read with, with that Preset's params in a form
// generated from the Preset's schema (ADR 0066). A Telegram bot's and a Twilio account's Preset is
// fixed; a Twilio Auth Token is a param to rotate here. A Save the server accepts closes the modal.
function InboundForm({
  workspaceId,
  id,
  onClose,
}: {
  workspaceId: string
  id: string
  onClose: () => void
}) {
  const { t } = useTranslation()
  const confirm = useConfirmation()
  const path = { workspaceId, id }
  const { data } = useSuspenseQuery(siteIntegrationsGetOptions({ path }))
  const telegram = data.provider === 'telegram'
  const fixed = telegram || data.provider === 'twilio'
  const presetsQuery = useQuery({ ...sitePresetsListOptions(), enabled: !telegram })
  // The generated params form, which validates its own fields when the Save is tried.
  const paramsForm = useRef<CoreForm<PresetParams>>(null)
  const values: InboundValues = data
  const form = useAppForm({
    defaultValues: values,
    validators: { onChange: zSiteUpdateIntegrationInput },
    onSubmit: ({ value }) => save(value),
  })
  const gone = useIntegrationGone(onClose)
  const saveError = t(($) => $.settings.integrations.inbound.saveError)
  const mutation = useResourceMutation({
    mutation: siteIntegrationsUpdateMutation(),
    successMessage: t(($) => $.settings.integrations.inbound.saved),
    errorTitle: saveError,
    // An Integration deleted while the modal was open closes it, and the list drops it.
    handleError: (error) => gone(error, saveError) || refusesParamsOnly(error),
    form,
    onDone: onClose,
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  function save(body: InboundValues) {
    mutation.mutate({ path, body })
  }
  // Retiring the old secrets of a rotation and a new hook key act on the stored Integration: they
  // wait while the form holds a change or a write is under way.
  const retire = useResourceMutation({
    mutation: siteIntegrationsUpdateMutation(),
    successMessage: t(($) => $.settings.integrations.inbound.retired),
    errorTitle: saveError,
    handleError: (error) => gone(error, saveError),
  })
  const regenerateError = t(($) => $.settings.integrations.inbound.regenerateError)
  const regenerate = useResourceMutation({
    mutation: siteIntegrationsRegenerateKeyMutation(),
    successMessage: t(($) => $.settings.integrations.inbound.regenerated),
    errorTitle: regenerateError,
    handleError: (error) => gone(error, regenerateError),
  })
  // isDirty stays once a field changed, even when it is typed back; this follows the values.
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)
  const preset = useSelector(form.store, (state) => state.values.preset ?? null)
  const busy = changed || mutation.isPending || retire.isPending || regenerate.isPending
  const presets = presetsQuery.data ?? []
  const selected = presets.find((p) => p.name === preset)
  // Only the stored Preset's secrets have a stored value to keep; no secret carries over.
  const saved = new Set(selected?.name === data.preset ? data.secretsSet : [])
  // The last Save's refusal of the params, which the generated form shows until they change.
  const refused = serverErrors(mutation.error)
  const refusedWhole = getProblemFieldErrors(mutation.error)?.params ?? []

  const onRegenerate = () => {
    confirm({
      title: t(($) => $.settings.integrations.inbound.regenerateConfirmTitle),
      description: telegram
        ? t(($) => $.settings.integrations.inbound.telegramRegenerateConfirm)
        : t(($) => $.settings.integrations.inbound.regenerateConfirm),
      confirmLabel: t(($) => $.settings.integrations.inbound.regenerate),
      onConfirm: () => regenerate.mutate({ path }),
    })
  }

  return (
    <>
      <Stack>
        <Text c="dimmed" size="sm">
          {telegram
            ? t(($) => $.settings.integrations.inbound.telegramDescription)
            : t(($) => $.settings.integrations.inbound.description)}
        </Text>
        <Stack gap={4}>
          <Text size="sm" fw={500}>
            {t(($) => $.settings.integrations.inbound.hookUrl)}
          </Text>
          <CodeBlock>{data.hookUrl}</CodeBlock>
          <Group>
            <CopyTextButton value={data.hookUrl} size="compact-sm" />
            <Button
              size="compact-sm"
              color="red"
              variant="light"
              loading={regenerate.isPending}
              disabled={busy}
              onClick={onRegenerate}
            >
              {t(($) => $.settings.integrations.inbound.regenerate)}
            </Button>
          </Group>
        </Stack>
        {data.secretsRetiring.length > 0 ? (
          <Alert
            color="yellow"
            variant="light"
            title={t(($) => $.settings.integrations.inbound.rotating)}
          >
            <Stack gap="xs" align="flex-start">
              <Text size="sm">
                {t(($) => $.settings.integrations.inbound.rotatingDescription, {
                  names: data.secretsRetiring.join(', '),
                })}
              </Text>
              <Button
                size="compact-sm"
                variant="light"
                loading={retire.isPending}
                disabled={busy}
                onClick={() => retire.mutate({ path, body: { retireSecrets: true } })}
              >
                {t(($) => $.settings.integrations.inbound.retire)}
              </Button>
            </Stack>
          </Alert>
        ) : null}
        {telegram ? null : (
          <SaveForm form={form} pending={mutation.isPending}>
            <Stack>
              {fixed ? null : (
                <form.AppField
                  name="preset"
                  // The stored params belong to the stored Preset: a change of Preset starts from
                  // none.
                  listeners={{
                    onChange: ({ value }) =>
                      form.setFieldValue('params', value === data.preset ? data.params : {}),
                  }}
                >
                  {(field) => (
                    <field.SelectField
                      label={t(($) => $.settings.integrations.inbound.preset)}
                      placeholder={t(($) => $.settings.integrations.inbound.noPreset)}
                      data={presets.map((p) => ({ value: p.name, label: p.name }))}
                      description={selected?.description}
                      clearable
                    />
                  )}
                </form.AppField>
              )}
              {selected ? (
                <form.Field
                  name="params"
                  // A change of the params, or of the Preset, which starts them anew, takes the
                  // last Save's refusal of them away, as a field's next change takes its own.
                  listeners={{ onChange: () => mutation.reset() }}
                  validators={{
                    // The generated form shows its own errors; this only holds the Save back.
                    onSubmit: () =>
                      paramsForm.current?.validateForm() === false ? 'params' : undefined,
                  }}
                >
                  {(field) => (
                    <>
                      <Form
                        key={selected.name}
                        ref={paramsForm}
                        // Inside the Save's form: a `<form>` may not hold another.
                        tagName="div"
                        schema={formSchema(selected, saved)}
                        uiSchema={formUi(selected, saved, {
                          keep: t(($) => $.settings.integrations.inbound.secretKeep),
                          rotates: t(($) => $.settings.integrations.inbound.secretRotates),
                        })}
                        formData={field.state.value}
                        validator={validator}
                        showErrorList={false}
                        extraErrors={refused}
                        onChange={({ formData }) => field.handleChange(formData ?? {})}
                      />
                      {/* The Mantine theme shows a param's error on its input and hides the rest
                      (its FieldErrorTemplate): a refusal of the params as a whole shows here. */}
                      {refusedWhole.map((message) => (
                        <Input.Error key={message}>{message}</Input.Error>
                      ))}
                    </>
                  )}
                </form.Field>
              ) : null}
              <Group justify="flex-end">
                <Button type="submit" loading={mutation.isPending}>
                  {t(($) => $.settings.integrations.inbound.save)}
                </Button>
              </Group>
            </Stack>
          </SaveForm>
        )}
      </Stack>
      {/* A pending Save carries the changes: leaving then loses nothing. */}
      <LeaveDialog dirty={changed && !mutation.isPending} message={t(($) => $.leave.message)} />
    </>
  )
}

interface InboundModalProps {
  workspaceId: string
  integration: SiteIntegrationResource | null
  onClose: () => void
}

// The inbound side of an Integration (ADR 0037) in a modal.
export function InboundModal({ workspaceId, integration, onClose }: InboundModalProps) {
  const { t } = useTranslation()
  return (
    <Modal
      opened={integration !== null}
      onClose={onClose}
      size="lg"
      title={t(($) => $.settings.integrations.inbound.title, { name: integration?.name ?? '' })}
    >
      {integration ? (
        <QueryBoundary
          fallback={<BlockSkeleton />}
          errorTitle={t(($) => $.settings.integrations.loadError)}
        >
          <InboundForm workspaceId={workspaceId} id={integration.id} onClose={onClose} />
        </QueryBoundary>
      ) : null}
    </Modal>
  )
}
