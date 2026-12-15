import { expect, test } from 'vitest'
import * as z from 'zod'

import { renderWithProviders } from '../test/renderWithProviders.tsx'
import { submitForm } from './submitForm.ts'
import { useAppForm } from './useAppForm.ts'
import { useRefusals } from './useRefusals.ts'

const SAVE = 'Save'

const schema = z.object({ name: z.string(), list: z.array(z.object({ days: z.int() })) })

// Two fields, one of them a list no field of its own renders the parts of, which reports each list
// of refusals it reads.
function TwoFields({ onRead }: { onRead: (refusals: ReturnType<typeof useRefusals>) => void }) {
  const form = useAppForm({
    defaultValues: { name: '', list: [{ days: 0.5 }] },
    validators: { onDynamic: schema },
  })
  return (
    <form
      onSubmit={(event) => {
        event.preventDefault()
        void submitForm(form)
      }}
    >
      <form.AppField name="name">{(field) => <field.TextField label="Name" />}</form.AppField>
      <form.AppField name="list">{() => <Parts onRead={onRead} />}</form.AppField>
      <button type="submit">{SAVE}</button>
    </form>
  )
}

function Parts({ onRead }: { onRead: (refusals: ReturnType<typeof useRefusals>) => void }) {
  const refusals = useRefusals()
  onRead(refusals)
  return <output>{refusals.map(({ path }) => path).join()}</output>
}

test("a field's refusals name the part, and stay the same list while another field is typed", async () => {
  const read = new Set<unknown>()
  const screen = await renderWithProviders(
    <TwoFields
      onRead={(refusals) => {
        read.add(refusals)
      }}
    />,
  )

  await screen.getByRole('button', { name: SAVE }).click()
  await expect.element(screen.getByRole('status')).toHaveTextContent('[0].days')
  const shown = [...read]
  await screen.getByLabelText('Name').fill('Ada')
  await expect.element(screen.getByLabelText('Name')).toHaveValue('Ada')

  expect([...read]).toEqual(shown)
})
