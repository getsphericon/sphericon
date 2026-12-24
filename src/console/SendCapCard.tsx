import { Button, Card, Group, Stack, Text, Title } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useMutation } from '@tanstack/react-query'
import type { UseMutationOptions } from '@tanstack/react-query'
import type { ReactNode } from 'react'

import { FormModal } from '../components/FormModal.tsx'
import { useConfirmation } from '../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../hooks/useMutationFeedback.ts'
import { SendCapForm } from './SendCapForm.tsx'
import { useChangeNotice } from './useChangeNotice.ts'

// The words of one Send cap card, a Workspace's or the Instance's default, already translated.
interface SendCapCopy {
  title: string
  // The Send cap as it stands: its value, or that there is none.
  summary?: string | undefined
  description: string
  set: string
  change: string
  remove: string
  removeTitle: string
  removeDescription: string
  formTitle: string
  formDescription: string
  saved: string
  removed: string
  unchanged: string
  error: string
}

// A change of a Send cap answers whether anything changed.
interface Change {
  changed: boolean
}

interface SendCapCardProps<
  TSave extends Change,
  TSaveError,
  TSaveVars,
  TSaveCtx,
  TClear extends Change,
  TClearError,
  TClearVars,
  TClearCtx,
> {
  // Undefined when the operator can write the setting without reading its current value.
  perDay: number | null | undefined
  readOnly?: boolean
  copy: SendCapCopy
  // What the card shows under the value, such as the sends of the last 24 hours.
  children?: ReactNode
  // The generated mutation that sets the Send cap, and its variables for the form's body.
  save: UseMutationOptions<TSave, TSaveError, TSaveVars, TSaveCtx>
  saveVariables: (body: { perDay: number }) => TSaveVars
  // The generated mutation that removes it, and its variables.
  clear: UseMutationOptions<TClear, TClearError, TClearVars, TClearCtx>
  clearVariables: TClearVars
}

// A Send cap (ADR 0067) a Staff member sets, changes or removes: the value, a form in a modal to set
// or change it, and a confirmed removal. Each change says whether anything changed.
export function SendCapCard<
  TSave extends Change,
  TSaveError,
  TSaveVars,
  TSaveCtx,
  TClear extends Change,
  TClearError,
  TClearVars,
  TClearCtx,
>({
  perDay,
  readOnly,
  copy,
  children,
  save,
  saveVariables,
  clear,
  clearVariables,
}: SendCapCardProps<
  TSave,
  TSaveError,
  TSaveVars,
  TSaveCtx,
  TClear,
  TClearError,
  TClearVars,
  TClearCtx
>) {
  const ask = useConfirmation()
  const [opened, { open, close }] = useDisclosure(false)
  const notifyCleared = useChangeNotice(copy.removed, copy.unchanged)
  const feedback = useMutationFeedback()
  const clearing = useMutation({
    ...clear,
    onError: (error) => feedback.error(error, copy.error),
    onSuccess: notifyCleared,
  })

  return (
    <Card withBorder>
      <Title order={2} mb="sm">
        {copy.title}
      </Title>
      <Stack gap="xs">
        {copy.summary && <Text size="sm">{copy.summary}</Text>}
        {children}
        <Text size="sm" c="dimmed">
          {copy.description}
        </Text>
      </Stack>
      {!readOnly && (
        <>
          <Group mt="md">
            <Button variant="default" onClick={open}>
              {perDay === undefined || perDay === null ? copy.set : copy.change}
            </Button>
            {perDay === null ? null : (
              <Button
                variant="default"
                loading={clearing.isPending}
                onClick={() =>
                  ask({
                    title: copy.removeTitle,
                    description: copy.removeDescription,
                    confirmLabel: copy.remove,
                    onConfirm: () => clearing.mutate(clearVariables),
                  })
                }
              >
                {copy.remove}
              </Button>
            )}
          </Group>
          <FormModal opened={opened} onClose={close} title={copy.formTitle}>
            <SaveSendCap
              perDay={perDay ?? null}
              copy={copy}
              save={save}
              saveVariables={saveVariables}
              onClose={close}
            />
          </FormModal>
        </>
      )}
    </Card>
  )
}

function SaveSendCap<TSave extends Change, TSaveError, TSaveVars, TSaveCtx>({
  perDay,
  copy,
  save,
  saveVariables,
  onClose,
}: {
  perDay: number | null
  copy: SendCapCopy
  save: UseMutationOptions<TSave, TSaveError, TSaveVars, TSaveCtx>
  saveVariables: (body: { perDay: number }) => TSaveVars
  onClose: () => void
}) {
  const notify = useChangeNotice(copy.saved, copy.unchanged)
  const feedback = useMutationFeedback()
  const saving = useMutation({
    ...save,
    onError: (error) => feedback.error(error, copy.error),
    onSuccess: (change) => {
      notify(change)
      onClose()
    },
  })

  return (
    <SendCapForm
      perDay={perDay}
      description={copy.formDescription}
      pending={saving.isPending}
      onSubmit={(body) => saving.mutate(saveVariables(body))}
      onCancel={onClose}
    />
  )
}
