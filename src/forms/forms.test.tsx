import { Button } from '@mantine/core'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import { zSiteUpdateContactInput } from '../generated/site/zod.gen.ts'
import { renderWithProviders } from '../test/renderWithProviders.tsx'
import { showFieldErrors } from './showFieldErrors.ts'
import { submitForm } from './submitForm.ts'
import { useAppForm } from './useAppForm.ts'

// A form of two fields the contract bounds, saved through submitForm. Refuse stands in for a
// refused write: it hands a problem to showFieldErrors and keeps what came back.
const schema = zSiteUpdateContactInput.pick({ firstName: true, locale: true })
const READ = { firstName: 'Ada', locale: '' }
// The buttons' labels: a test's own words, not the app's catalog.
const SAVE = 'Save'
const REFUSE = 'Refuse'

function Probe({
  sent,
  refusal,
  unplaced,
}: {
  sent: unknown[]
  refusal: Record<string, string[]>
  unplaced: unknown[]
}) {
  const form = useAppForm({
    defaultValues: READ,
    validators: { onChange: schema },
    onSubmit: ({ value }) => {
      sent.push(value)
    },
  })
  return (
    <form
      onSubmit={(event) => {
        event.preventDefault()
        void submitForm(form)
      }}
    >
      <form.AppField name="firstName">
        {(field) => <field.TextField label="First name" />}
      </form.AppField>
      <form.AppField name="locale">{(field) => <field.TextField label="Locale" />}</form.AppField>
      <Button type="submit">{SAVE}</Button>
      <Button
        onClick={() => {
          unplaced.push(showFieldErrors(form, { status: 422, errors: refusal }))
        }}
      >
        {REFUSE}
      </Button>
    </form>
  )
}

test('a refusal shows under its field, and Save sends the same values again', async () => {
  const sent: unknown[] = []
  const unplaced: unknown[] = []
  const screen = await renderWithProviders(
    <Probe sent={sent} refusal={{ firstName: ['Taken'] }} unplaced={unplaced} />,
  )
  await screen.getByRole('button', { name: 'Save' }).click()
  await screen.getByRole('button', { name: 'Refuse' }).click()

  await expect.element(screen.getByText('Taken')).toBeVisible()
  await expect.element(screen.getByLabelText('First name')).toHaveAttribute('aria-invalid', 'true')
  expect(unplaced).toEqual([undefined])

  await screen.getByRole('button', { name: 'Save' }).click()
  await expect.poll(() => sent).toEqual([READ, READ])
})

test("a refusal's next change of its field takes it away", async () => {
  const screen = await renderWithProviders(
    <Probe sent={[]} refusal={{ firstName: ['Taken'] }} unplaced={[]} />,
  )
  await screen.getByRole('button', { name: 'Refuse' }).click()
  await expect.element(screen.getByText('Taken')).toBeVisible()

  await screen.getByLabelText('First name').fill('Grace')

  await expect.element(screen.getByText('Taken')).not.toBeInTheDocument()
})

test('the messages of paths no field renders come back as the server wrote them', async () => {
  const unplaced: unknown[] = []
  const screen = await renderWithProviders(
    <Probe
      sent={[]}
      refusal={{ firstName: ['Taken'], 'entries[1].name': ['Unknown'] }}
      unplaced={unplaced}
    />,
  )
  await screen.getByRole('button', { name: 'Refuse' }).click()

  await expect.element(screen.getByText('Taken')).toBeVisible()
  expect(unplaced).toEqual([{ 'entries[1].name': ['Unknown'] }])
})

test('a problem that names no field comes back whole for the toast', async () => {
  const unplaced: unknown[] = []
  const screen = await renderWithProviders(<Probe sent={[]} refusal={{}} unplaced={unplaced} />)
  await screen.getByRole('button', { name: 'Refuse' }).click()
  expect(unplaced).toEqual([{}])
})

test('a refused list is saved again once one of its rows changed', async () => {
  const sent: unknown[] = []
  function Entries() {
    const form = useAppForm({
      defaultValues: { entries: [{ name: 'Ada' }] },
      onSubmit: ({ value }) => {
        sent.push(value)
      },
    })
    return (
      <form
        onSubmit={(event) => {
          event.preventDefault()
          void submitForm(form)
        }}
      >
        <form.AppField name="entries" mode="array">
          {(list) => (
            <>
              <form.AppField name="entries[0].name">
                {(field) => <field.TextField label="Name" />}
              </form.AppField>
              <list.ErrorText />
            </>
          )}
        </form.AppField>
        <Button type="submit">{SAVE}</Button>
        <Button
          onClick={() => {
            showFieldErrors(form, { status: 422, errors: { entries: ['Too few'] } })
          }}
        >
          {REFUSE}
        </Button>
      </form>
    )
  }
  const screen = await renderWithProviders(<Entries />)
  await screen.getByRole('button', { name: 'Refuse' }).click()
  await expect.element(screen.getByText('Too few')).toBeVisible()

  // A row is a field of its own: its change leaves the list's refusal in place.
  await screen.getByLabelText('Name').fill('Grace')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => sent).toEqual([{ entries: [{ name: 'Grace' }] }])
})

test('a refusal of a part of a list no field renders shows under the list', async () => {
  const unplaced: unknown[] = []
  function Entries() {
    const form = useAppForm({ defaultValues: { entries: [{ name: 'Ada', email: '' }] } })
    return (
      <form.AppField name="entries" mode="array">
        {(list) => (
          <>
            <form.AppField name="entries[0].name">
              {(field) => <field.TextField label="Name" />}
            </form.AppField>
            <list.ErrorText />
            <Button
              onClick={() => {
                unplaced.push(
                  showFieldErrors(form, {
                    status: 422,
                    errors: { 'entries[0].email': ['Enter a valid email address.'] },
                  }),
                )
              }}
            >
              {REFUSE}
            </Button>
          </>
        )}
      </form.AppField>
    )
  }
  const screen = await renderWithProviders(<Entries />)
  await screen.getByRole('button', { name: 'Refuse' }).click()

  await expect.element(screen.getByText('Enter a valid email address.')).toBeVisible()
  await expect.element(screen.getByLabelText('Name')).not.toHaveAttribute('aria-invalid')
  expect(unplaced).toEqual([undefined])
})

test("a schema error shows once its field is touched, or on a Save, and the Save doesn't send", async () => {
  const sent: unknown[] = []
  function TooLong() {
    const form = useAppForm({
      defaultValues: { firstName: 'Ada', locale: 'x'.repeat(36) },
      validators: { onChange: schema },
      onSubmit: ({ value }) => {
        sent.push(value)
      },
    })
    return (
      <form
        onSubmit={(event) => {
          event.preventDefault()
          void submitForm(form)
        }}
      >
        <form.AppField name="firstName">
          {(field) => <field.TextField label="First name" />}
        </form.AppField>
        <form.AppField name="locale">{(field) => <field.TextField label="Locale" />}</form.AppField>
        <Button type="submit">{SAVE}</Button>
      </form>
    )
  }
  const screen = await renderWithProviders(<TooLong />)
  // A change of another field runs the schema; the untouched locale stays quiet.
  await screen.getByLabelText('First name').fill('Grace')
  await expect.element(screen.getByLabelText('Locale')).not.toHaveAttribute('aria-invalid')

  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByLabelText('Locale')).toHaveAttribute('aria-invalid', 'true')
  expect(sent).toEqual([])
})

test('a NumberField hands the form a number as typed, and null while it is blank', async () => {
  const values: unknown[] = []
  function Seconds() {
    const form = useAppForm({
      defaultValues: { seconds: 60 },
      listeners: {
        onChange: ({ formApi }) => {
          values.push(formApi.state.values.seconds)
        },
      },
    })
    return (
      <form.AppField name="seconds">
        {(field) => <field.NumberField label="Seconds" />}
      </form.AppField>
    )
  }
  const screen = await renderWithProviders(<Seconds />)
  await screen.getByLabelText('Seconds').fill('')
  await userEvent.keyboard('-5')

  await expect.element(screen.getByLabelText('Seconds')).toHaveValue('-5')
  await expect.poll(() => values).toEqual([null, null, -5])
})

// A form of one phone, which records each value the field hands it.
function PhoneProbe({
  stored,
  defaultCountry,
  values,
}: {
  stored: string
  defaultCountry?: string
  values: unknown[]
}) {
  const form = useAppForm({
    defaultValues: { phone: stored },
    listeners: {
      onChange: ({ formApi }) => {
        values.push(formApi.state.values.phone)
      },
    },
  })
  return (
    <form.AppField name="phone">
      {(field) => (
        <field.PhoneField label="Phone" {...(defaultCountry ? { defaultCountry } : {})} />
      )}
    </form.AppField>
  )
}

test('a PhoneField shows a stored number and leaves it as stored until it is typed in', async () => {
  const values: unknown[] = []
  const screen = await renderWithProviders(
    <PhoneProbe stored="+442071234567" defaultCountry="us" values={values} />,
  )

  await expect.element(screen.getByLabelText('Phone')).toHaveValue('+44 2071 234567')
  expect(values).toEqual([])
})

test('a PhoneField reads digits without a dial code in its default country', async () => {
  const values: unknown[] = []
  const screen = await renderWithProviders(
    <PhoneProbe stored="" defaultCountry="us" values={values} />,
  )
  await screen.getByLabelText('Phone').fill('4155550100')

  await expect.poll(() => values.at(-1)).toBe('+14155550100')
})
