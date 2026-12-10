import { Button } from '@mantine/core'
import { expect, test } from 'vitest'
import { cdp, userEvent } from 'vitest/browser'

import { zConsentEvidence, zSiteUpdateContactInput } from '../generated/site/zod.gen.ts'
import { fieldProblems } from '../test/problem.ts'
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
    validators: { onBlur: schema },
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
          unplaced.push(
            showFieldErrors(form, {
              code: 'invalid_request',
              status: 400,
              errors: fieldProblems(refusal),
            }),
          )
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
            showFieldErrors(form, {
              code: 'invalid_request',
              status: 400,
              errors: fieldProblems({ entries: ['Too few'] }),
            })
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
                    code: 'invalid_request',
                    status: 400,
                    errors: fieldProblems({ 'entries[0].email': ['Enter a valid email address.'] }),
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

test('Save shows a schema error in a field never edited and does not send', async () => {
  const sent: unknown[] = []
  function TooLong() {
    const form = useAppForm({
      defaultValues: { firstName: 'Ada', locale: 'x'.repeat(36) },
      validators: { onBlur: schema },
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
  // Editing another field leaves the untouched locale quiet.
  await screen.getByLabelText('First name').fill('Grace')
  await expect.element(screen.getByLabelText('Locale')).not.toHaveAttribute('aria-invalid')

  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByLabelText('Locale')).toHaveAttribute('aria-invalid', 'true')
  expect(sent).toEqual([])
})

// press holds the main mouse button down at (x, y) of the page and lets it up there, as a person's
// click does, through the browser's own input (CDP): what the press does to the layout before the
// button comes up decides whether a click fires. locator.click lands in one piece and cannot show
// that.
async function press(x: number, y: number) {
  const frame = window.frameElement?.getBoundingClientRect()
  const scale = frame ? frame.width / window.innerWidth : 1
  const at = {
    x: (frame?.x ?? 0) + x * scale,
    y: (frame?.y ?? 0) + y * scale,
    button: 'left' as const,
    clickCount: 1,
  }
  const session = cdp()
  await session.send('Input.dispatchMouseEvent', { ...at, type: 'mouseMoved' })
  try {
    await session.send('Input.dispatchMouseEvent', { ...at, type: 'mousePressed' })
  } finally {
    // A failed press must not leave the mouse button down for the next test.
    await session.send('Input.dispatchMouseEvent', { ...at, type: 'mouseReleased' })
  }
}

function topEdgeOf(element: Element) {
  const { left, top, width } = element.getBoundingClientRect()
  return { x: left + width / 2, y: top + 2 }
}

// A form of three required fields with Save right below the last, which records the button each
// submit came from.
function Evidence({ submitters }: { submitters: unknown[] }) {
  const form = useAppForm({
    defaultValues: { wording: '', source: '', brand: '' },
    validators: { onBlur: zConsentEvidence },
  })
  return (
    <form
      onSubmit={(event) => {
        event.preventDefault()
        submitters.push(event.nativeEvent.submitter?.textContent)
        void submitForm(form)
      }}
    >
      <form.AppField name="wording">{(field) => <field.TextField label="Wording" />}</form.AppField>
      <form.AppField name="source">{(field) => <field.TextField label="Source" />}</form.AppField>
      <form.AppField name="brand">{(field) => <field.TextField label="Brand" />}</form.AppField>
      <Button type="submit">{SAVE}</Button>
    </form>
  )
}

test('an invalid value stays quiet during first input, even after another field was checked', async () => {
  const screen = await renderWithProviders(<Evidence submitters={[]} />)
  await screen.getByLabelText('Wording').fill('Consent')
  const source = screen.getByLabelText('Source')
  await source.click()
  await userEvent.keyboard('x{Backspace}')
  await expect.element(source).not.toHaveAttribute('aria-invalid')
  await userEvent.keyboard('{Tab}')
  await expect.element(source).toHaveAttribute('aria-invalid', 'true')
  await source.fill('signup')
  await userEvent.keyboard('{Tab}')
  await expect.element(source).not.toHaveAttribute('aria-invalid')
})

test('Enter saves a correction before the field blurs again', async () => {
  const sent: unknown[] = []
  const screen = await renderWithProviders(<Probe sent={sent} refusal={{}} unplaced={[]} />)
  const locale = screen.getByLabelText('Locale')
  await locale.fill('x'.repeat(36))
  await userEvent.tab()
  await expect.element(locale).toHaveAttribute('aria-invalid', 'true')
  await locale.fill('en')
  await userEvent.keyboard('{Enter}')
  await expect.poll(() => sent).toEqual([{ ...READ, locale: 'en' }])
})

test('the first press on Save submits from a changed invalid field', async () => {
  const submitters: unknown[] = []
  const screen = await renderWithProviders(<Evidence submitters={submitters} />)
  await screen.getByLabelText('Brand').click()
  await userEvent.keyboard('x{Backspace}')
  const { x, y } = topEdgeOf(screen.getByRole('button', { name: SAVE }).element())
  await press(x, y)
  await expect.poll(() => submitters).toEqual([SAVE])
  await expect.element(screen.getByLabelText('Source')).toHaveAttribute('aria-invalid', 'true')
  await expect.element(screen.getByLabelText('Brand')).toHaveAttribute('aria-invalid', 'true')
})

// The press on Save takes the focus from Brand, which was never changed. An error shown on that
// blur would push Save down under the held button, and the press would end beside it: no click,
// no submit (#2284).
test('a press on Save submits when it takes the focus from an empty field that was never changed', async () => {
  const submitters: unknown[] = []
  const screen = await renderWithProviders(<Evidence submitters={submitters} />)
  // Leaving Wording runs the schema, including the fields not reached yet.
  await screen.getByLabelText('Wording').fill('I agree')
  await screen.getByLabelText('Brand').click()
  const { x, y } = topEdgeOf(screen.getByRole('button', { name: SAVE }).element())

  await press(x, y)

  await expect.poll(() => submitters).toEqual([SAVE])
  // The submit touches every field: Source, never focused, shows its error too.
  await expect.element(screen.getByLabelText('Source')).toHaveAttribute('aria-invalid', 'true')
  await expect.element(screen.getByLabelText('Brand')).toHaveAttribute('aria-invalid', 'true')
})

// Tab leaves a field as a click does: the form cannot tell them apart without tracking presses, so
// a field Tab passes through unchanged shows nothing until the submit (ADR 0205).
test('Tab through an empty field never changed shows no error until the submit, and a changed one shows it', async () => {
  const submitters: unknown[] = []
  const screen = await renderWithProviders(<Evidence submitters={submitters} />)
  await screen.getByLabelText('Wording').fill('I agree')
  await userEvent.keyboard('{Tab}')
  await expect.element(screen.getByLabelText('Source')).toHaveFocus()
  await userEvent.keyboard('{Tab}')
  await expect.element(screen.getByLabelText('Brand')).toHaveFocus()
  await expect.element(screen.getByLabelText('Source')).not.toHaveAttribute('aria-invalid')

  // Brand typed and emptied again changed: Tab out of it shows its error at once.
  await userEvent.keyboard('x{Backspace}{Tab}')
  await expect.element(screen.getByRole('button', { name: SAVE })).toHaveFocus()
  await expect.element(screen.getByLabelText('Brand')).toHaveAttribute('aria-invalid', 'true')
  await expect.element(screen.getByLabelText('Source')).not.toHaveAttribute('aria-invalid')

  await userEvent.keyboard('{Enter}')

  await expect.poll(() => submitters).toEqual([SAVE])
  await expect.element(screen.getByLabelText('Source')).toHaveAttribute('aria-invalid', 'true')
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
