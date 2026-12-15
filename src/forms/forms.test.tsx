import { Button } from '@mantine/core'
import { expect, test } from 'vitest'
import { cdp, userEvent } from 'vitest/browser'
import { z } from 'zod'

import { zConsentEvidence, zSiteUpdateContactInput } from '../generated/site/zod.gen.ts'
import { fieldProblems } from '../test/problem.ts'
import { renderWithProviders } from '../test/renderWithProviders.tsx'
import { placeRefusals, refusedBy } from './refusals.ts'
import { SaveForm } from './SaveForm.tsx'
import { submitForm } from './submitForm.ts'
import { useAppForm } from './useAppForm.ts'

// A form of two fields the contract bounds, saved through its submit. Its write is refused with
// the way a server refuses it; `refusedBy` hands that to the form.
const schema = zSiteUpdateContactInput.pick({ firstName: true, locale: true })
const READ = { firstName: 'Ada', locale: '' }
// The buttons' labels: a test's own words, not the app's catalog.
const SAVE = 'Save'
const PLACE = 'Place'

async function refuse(refusal: Record<string, string[]>) {
  // The generated client rejects with the problem body itself.
  return await Promise.reject({
    code: 'invalid_request',
    status: 400,
    errors: fieldProblems(refusal),
  })
}

// The server's answers to the writes of the form's submits, one per submit; none is an accepted
// write.
type Write = () => Promise<unknown>

function Probe({ sent, writes }: { sent: unknown[]; writes: Write[] }) {
  const form = useAppForm({
    defaultValues: READ,
    validators: {
      onDynamic: schema,
      onSubmitAsync: async ({ value, formApi }) => {
        sent.push(value)
        return refusedBy(formApi, writes.shift()?.())
      },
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

test('a refused Save shows under its field, and Save sends the same values again', async () => {
  const sent: unknown[] = []
  const writes: Write[] = [async () => refuse({ firstName: ['Taken'] })]
  const screen = await renderWithProviders(<Probe sent={sent} writes={writes} />)
  await screen.getByRole('button', { name: SAVE }).click()

  await expect.element(screen.getByText('Taken')).toBeVisible()
  await expect.element(screen.getByLabelText('First name')).toHaveAttribute('aria-invalid', 'true')

  await screen.getByRole('button', { name: SAVE }).click()
  await expect.element(screen.getByText('Taken')).not.toBeInTheDocument()
  await expect.poll(() => sent).toEqual([READ, READ])
})

test("a refusal's next change of its field takes it away", async () => {
  const writes: Write[] = [async () => refuse({ firstName: ['Taken'] })]
  const screen = await renderWithProviders(<Probe sent={[]} writes={writes} />)
  await screen.getByRole('button', { name: SAVE }).click()
  await expect.element(screen.getByText('Taken')).toBeVisible()

  await screen.getByLabelText('First name').fill('Grace')

  await expect.element(screen.getByText('Taken')).not.toBeInTheDocument()
})

test('a refusal stays under its field when the focus leaves it unchanged', async () => {
  const writes: Write[] = [async () => refuse({ firstName: ['Taken'] })]
  const screen = await renderWithProviders(<Probe sent={[]} writes={writes} />)
  const name = screen.getByLabelText('First name')
  await screen.getByRole('button', { name: SAVE }).click()
  await expect.element(name).toHaveAccessibleDescription('Taken')

  await name.click()
  await screen.getByLabelText('Locale').click()

  await expect.element(screen.getByLabelText('Locale')).toHaveFocus()
  await expect.element(name).toHaveAccessibleDescription('Taken')
})

test('a refusal that names a path no field renders still shows the messages of the fields that are', async () => {
  const writes: Write[] = [
    async () => refuse({ firstName: ['Taken'], 'entries[1].name': ['Unknown'] }),
  ]
  const screen = await renderWithProviders(<Probe sent={[]} writes={writes} />)

  await screen.getByRole('button', { name: SAVE }).click()

  await expect.element(screen.getByText('Taken')).toBeVisible()
  await expect.element(screen.getByText('Unknown')).not.toBeInTheDocument()
})

// A form of the first name that places the problem given on click, and records what no field took.
function Place({
  problem,
  unplaced,
}: {
  problem: Parameters<typeof placeRefusals>[1]
  unplaced: unknown[]
}) {
  const form = useAppForm({ defaultValues: READ })
  return (
    <>
      <form.AppField name="firstName">
        {(field) => <field.TextField label="First name" />}
      </form.AppField>
      <Button
        onClick={() => {
          unplaced.push(placeRefusals(form, problem).unplaced)
        }}
      >
        {PLACE}
      </Button>
    </>
  )
}

test('a problem that names no field comes back whole for the toast', async () => {
  const unplaced: unknown[] = []
  const screen = await renderWithProviders(
    <Place problem={{ code: 'invalid_request', status: 400, errors: [] }} unplaced={unplaced} />,
  )

  await screen.getByRole('button', { name: PLACE }).click()

  expect(unplaced).toEqual([{}])
})

test('the messages of paths no field renders come back as the server wrote them', async () => {
  const unplaced: unknown[] = []
  const refusal = { 'entries[1].name': ['Unknown'], firstName: ['Taken'] }
  const screen = await renderWithProviders(
    <Place
      problem={{ code: 'invalid_request', status: 400, errors: fieldProblems(refusal) }}
      unplaced={unplaced}
    />,
  )
  await screen.getByRole('button', { name: PLACE }).click()

  expect(unplaced).toEqual([{ 'entries[1].name': ['Unknown'] }])
})

// A form of a list of rows, saved through its submit: each save is answered by `write` with the
// write of the server, or an accepted one.
interface Entries {
  entries: { name: string; email?: string }[]
}

function EntriesForm({
  defaultValues,
  write,
}: {
  defaultValues: Entries
  write: (value: Entries) => Promise<unknown>
}) {
  const form = useAppForm({
    defaultValues,
    validators: { onSubmitAsync: async ({ value, formApi }) => refusedBy(formApi, write(value)) },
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
    </form>
  )
}

test('a refused list is saved again once one of its rows changed', async () => {
  const sent: unknown[] = []
  const writes: Write[] = [async () => refuse({ entries: ['Too few'] })]
  const screen = await renderWithProviders(
    <EntriesForm
      defaultValues={{ entries: [{ name: 'Ada' }] }}
      write={async (value) => {
        sent.push(value)
        await writes.shift()?.()
      }}
    />,
  )
  await screen.getByRole('button', { name: SAVE }).click()
  await expect.element(screen.getByText('Too few')).toBeVisible()

  // A row is a field of its own: its change leaves the list's refusal in place.
  await screen.getByLabelText('Name').fill('Grace')
  await screen.getByRole('button', { name: SAVE }).click()

  await expect
    .poll(() => sent)
    .toEqual([{ entries: [{ name: 'Ada' }] }, { entries: [{ name: 'Grace' }] }])
  await expect.element(screen.getByText('Too few')).not.toBeInTheDocument()
})

test('a refusal of a part of a list no field renders shows under the list', async () => {
  const screen = await renderWithProviders(
    <EntriesForm
      defaultValues={{ entries: [{ name: 'Ada', email: '' }] }}
      write={async () => refuse({ 'entries[0].email': ['Enter a valid email address.'] })}
    />,
  )
  await screen.getByRole('button', { name: SAVE }).click()

  await expect.element(screen.getByText('Enter a valid email address.')).toBeVisible()
  await expect.element(screen.getByLabelText('Name')).not.toHaveAttribute('aria-invalid')
})

test('Save shows a schema error in a field never edited and does not send', async () => {
  const sent: unknown[] = []
  function TooLong() {
    const form = useAppForm({
      defaultValues: { firstName: 'Ada', locale: 'x'.repeat(36) },
      validators: { onDynamic: schema },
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

test("a SaveForm's Save shows the schema's error under a required field, not the browser's", async () => {
  const sent: unknown[] = []
  function SignIn() {
    const form = useAppForm({
      defaultValues: { email: '' },
      validators: { onDynamic: z.object({ email: z.string().min(1, 'Email is required.') }) },
      onSubmit: ({ value }) => {
        sent.push(value)
      },
    })
    return (
      <SaveForm form={form} pending={false}>
        <form.AppField name="email">
          {(field) => <field.TextField label="Email" type="email" required />}
        </form.AppField>
        <Button type="submit">{SAVE}</Button>
      </SaveForm>
    )
  }
  const screen = await renderWithProviders(<SignIn />)
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText('Email is required.')).toBeVisible()
  await expect.element(screen.getByLabelText(/^Email/)).toBeRequired()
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
    validators: { onDynamic: zConsentEvidence },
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

// ADR 0228: one validation mode for every form, quiet until the first submit, then on each change.
test('leaving a field with a mistake before the first submit shows no error', async () => {
  const screen = await renderWithProviders(<Evidence submitters={[]} />)
  const wording = screen.getByLabelText('Wording')
  await wording.click()
  await userEvent.keyboard('x{Backspace}{Tab}')
  await userEvent.keyboard('{Tab}{Tab}')

  await expect.element(wording).not.toHaveAttribute('aria-invalid')
  await expect.element(screen.getByLabelText('Source')).not.toHaveAttribute('aria-invalid')
  await expect.element(screen.getByLabelText('Brand')).not.toHaveAttribute('aria-invalid')
})

test('after a submit a correction clears its error on change, and a new mistake shows on change', async () => {
  const sent: unknown[] = []
  const screen = await renderWithProviders(<Probe sent={sent} writes={[]} />)
  const locale = screen.getByLabelText('Locale')
  await locale.fill('x'.repeat(36))
  await expect.element(locale).not.toHaveAttribute('aria-invalid')
  await screen.getByRole('button', { name: SAVE }).click()
  await expect.element(locale).toHaveAttribute('aria-invalid', 'true')

  await locale.fill('en')
  await expect.element(locale).not.toHaveAttribute('aria-invalid')

  await locale.fill('x'.repeat(36))
  await expect.element(locale).toHaveAttribute('aria-invalid', 'true')
  expect(sent).toEqual([])
})

test('Enter saves a correction made after a refused submit', async () => {
  const sent: unknown[] = []
  const screen = await renderWithProviders(<Probe sent={sent} writes={[]} />)
  const locale = screen.getByLabelText('Locale')
  await locale.fill('x'.repeat(36))
  await userEvent.keyboard('{Enter}')
  await expect.element(locale).toHaveAttribute('aria-invalid', 'true')
  await locale.fill('en')
  await userEvent.keyboard('{Enter}')
  await expect.poll(() => sent).toEqual([{ ...READ, locale: 'en' }])
})

// The press on Save takes the focus from a field. No error appears on that blur, so Save does not
// move under the held button and the press ends on it: click, submit (#2284).
test('a press on Save submits when it takes the focus from a changed invalid field', async () => {
  const submitters: unknown[] = []
  const screen = await renderWithProviders(<Evidence submitters={submitters} />)
  await screen.getByLabelText('Brand').click()
  await userEvent.keyboard('x{Backspace}')
  const { x, y } = topEdgeOf(screen.getByRole('button', { name: SAVE }).element())
  await press(x, y)
  await expect.poll(() => submitters).toEqual([SAVE])
  // The submit checks every field: the ones never focused show their errors too.
  await expect.element(screen.getByLabelText('Source')).toHaveAttribute('aria-invalid', 'true')
  await expect.element(screen.getByLabelText('Brand')).toHaveAttribute('aria-invalid', 'true')
})

test('a press on Save submits when it takes the focus from an empty field that was never changed', async () => {
  const submitters: unknown[] = []
  const screen = await renderWithProviders(<Evidence submitters={submitters} />)
  await screen.getByLabelText('Wording').fill('I agree')
  await screen.getByLabelText('Brand').click()
  const { x, y } = topEdgeOf(screen.getByRole('button', { name: SAVE }).element())

  await press(x, y)

  await expect.poll(() => submitters).toEqual([SAVE])
  await expect.element(screen.getByLabelText('Source')).toHaveAttribute('aria-invalid', 'true')
  await expect.element(screen.getByLabelText('Brand')).toHaveAttribute('aria-invalid', 'true')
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
  defaultCountry: string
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
      {(field) => <field.PhoneField label="Phone" defaultCountry={defaultCountry} />}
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
