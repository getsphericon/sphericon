import { Modal } from '@mantine/core'
import { useMutation } from '@tanstack/react-query'
import { Outlet } from '@tanstack/react-router'
import { noop } from 'es-toolkit'
import { useState } from 'react'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import { RoutedDialog } from '../components/RoutedDialog.tsx'
import { Route as topicsRoute } from '../routes/workspaces/$workspaceId/settings/topics.tsx'
import { Route as newTopicRoute } from '../routes/workspaces/$workspaceId/settings/topics/new.tsx'
import { WAYS_TO_CLOSE } from '../test/closeModal.ts'
import { expectAccessible } from '../test/expectAccessible.ts'
import { idle } from '../test/queryClients.ts'
import { renderWithProviders } from '../test/renderWithProviders.tsx'
import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { requestGate } from '../test/requestGate.ts'
import { routeMount, withSearch } from '../test/routeMount.ts'
import { FormActions } from './FormActions.tsx'
import { SaveForm } from './SaveForm.tsx'
import { useAppForm } from './useAppForm.ts'

// The guards every form of the app shares, on a form of one field: no page tests them again.

const succeeds = async () => Promise.resolve()

// A form whose write runs `save`; `onSaved` runs once it succeeded.
function NameForm({
  save = succeeds,
  onSaved,
  leaveGuard = false,
}: {
  save?: ((name: string) => Promise<void>) | undefined
  onSaved?: (() => void) | undefined
  leaveGuard?: boolean
}) {
  // On the hook, as a late answer runs it: with what the form's last draw before it was gone passed.
  const write = useMutation({ mutationFn: save, onSuccess: () => onSaved?.() })
  const form = useAppForm({
    defaultValues: { name: 'Ada' },
    onSubmit: async ({ value }) => {
      await write.mutateAsync(value.name)
    },
  })
  return (
    <SaveForm form={form} pending={write.isPending}>
      <form.AppField name="name">{(field) => <field.TextField label="Name" />}</form.AppField>
      <FormActions loading={write.isPending} onCancel={noop} />
      {leaveGuard ? (
        <form.AppForm>
          <form.LeaveGuard message="Not saved yet" pending={write.isPending} />
        </form.AppForm>
      ) : null}
    </SaveForm>
  )
}

function FormInModal() {
  const [opened, setOpened] = useState(true)
  return (
    <Modal
      opened={opened}
      onClose={() => setOpened(false)}
      title="Rename"
      closeButtonProps={{ 'aria-label': 'Close' }}
    >
      <NameForm onSaved={() => setOpened(false)} />
    </Modal>
  )
}

test.each(WAYS_TO_CLOSE)('%s asks before a half-typed form is dropped', async (_, close) => {
  const screen = await renderWithProviders(<FormInModal />)
  const dialog = screen.getByRole('dialog', { name: 'Rename' })
  const name = dialog.getByLabelText('Name')
  await name.fill('Grace')

  await close(screen, dialog)
  await screen.getByRole('button', { name: 'Keep editing' }).click()
  await expect.element(name).toHaveValue('Grace')

  await close(screen, dialog)
  await screen.getByRole('button', { name: 'Leave' }).click()
  await expect.element(dialog).not.toBeInTheDocument()
})

test('a form typed back to what was read closes without a question', async () => {
  const screen = await renderWithProviders(<FormInModal />)
  const dialog = screen.getByRole('dialog', { name: 'Rename' })
  await dialog.getByLabelText('Name').fill('Grace')
  await dialog.getByLabelText('Name').fill('Ada')

  await userEvent.keyboard('{Escape}')

  await expect.element(dialog).not.toBeInTheDocument()
})

test('a pending Save takes no second submit and no edit', async () => {
  const gate = requestGate()
  const saved: string[] = []
  const screen = await renderWithProviders(
    <NameForm
      save={async (name) => {
        saved.push(name)
        await gate.hold()
      }}
    />,
  )
  const name = screen.getByLabelText('Name')
  await name.fill('Grace')
  await screen.getByRole('button', { name: 'Save' }).click()
  await gate.received

  await expect.element(name).toBeDisabled()
  await expect.element(screen.getByRole('button', { name: 'Save' })).toBeDisabled()
  // A form takes a submit even while its controls are disabled.
  name.element().closest('form')?.requestSubmit()
  gate.release()

  await expect.element(name).toBeEnabled()
  expect(saved).toEqual(['Grace'])
})

const PARAMS = { workspaceId: '101' }
const LIST = routeMount(topicsRoute, PARAMS)
const DIALOG = routeMount(newTopicRoute, PARAMS)

test('leaving a page asks while it holds changes, and not while its Save carries them', async () => {
  const gate = requestGate()
  const { screen, router } = await renderWithRouter(
    <NameForm save={async () => gate.hold()} leaveGuard />,
    LIST,
  )
  const name = screen.getByLabelText('Name')
  const leave = async () => router.navigate({ to: '/account' })
  await name.fill('Grace')

  void leave()
  await expect.element(screen.getByText('Not saved yet')).toBeVisible()
  await expectAccessible()
  await screen.getByRole('button', { name: 'Keep editing' }).click()
  await expect.element(name).toHaveValue('Grace')
  expect(router.state.location.pathname).toBe(LIST.initialPath)

  await screen.getByRole('button', { name: 'Save' }).click()
  await gate.received
  await leave()
  expect(router.state.location.pathname).toBe('/account')
  gate.release()
})

// A dialog with an address of its own over its list, whose write closes it.
async function renderDialog(save?: () => Promise<void>, path = DIALOG.initialPath) {
  return renderWithRouter(<Outlet />, {
    ...LIST,
    initialPath: withSearch({ initialPath: path }, { search: 'prom', page: '2' }).initialPath,
    destinations: [
      {
        route: newTopicRoute,
        ui: (
          <RoutedDialog list={topicsRoute.to} title="New record">
            {(close) => <NameForm save={save} onSaved={() => close({ replace: true })} />}
          </RoutedDialog>
        ),
      },
    ],
  })
}

test.each([
  ['as the app writes it', DIALOG.initialPath],
  ['with a slash at its end', `${DIALOG.initialPath}/`],
])('a dialog with an address %s closes to its list as it was searched', async (_, path) => {
  const { screen, router } = await renderDialog(undefined, path)
  await expect.element(screen.getByRole('dialog', { name: 'New record' })).toBeVisible()

  await userEvent.keyboard('{Escape}')

  await expect.poll(() => router.state.location.pathname).toBe(LIST.initialPath)
  expect(router.state.location.search).toEqual({ search: 'prom', page: 2 })
})

test('a write that succeeds after the person left the dialog does not pull them back', async () => {
  const gate = requestGate()
  const { screen, router } = await renderDialog(async () => gate.hold())
  await screen.getByRole('dialog').getByLabelText('Name').fill('Grace')
  await screen.getByRole('button', { name: 'Save' }).click()
  await gate.received

  await router.navigate({ to: '/account' })
  gate.release()

  await idle()
  expect(router.state.location.pathname).toBe('/account')
})
