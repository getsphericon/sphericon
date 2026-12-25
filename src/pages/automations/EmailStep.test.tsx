import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import { draftAutomation, nodeButton, renderEditor, save } from '../../test/automationEditor.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { DEFAULT_STYLE, stepId } from '../../test/payloads.ts'

// The message editor of a new email step's message.
async function writing() {
  const { screen, saved } = await renderEditor(
    draftAutomation([
      {
        id: stepId(11),
        type: 'email',
        subject: 'Hi',
        previewText: '',
        style: DEFAULT_STYLE,
        body: '',
        integrationId: null,
        doc: null,
      },
    ]),
  )
  await nodeButton(screen, 'Send email').click()
  await screen.getByRole('button', { name: 'Edit message' }).click()
  const message = screen.getByRole('textbox', { name: 'Message' })
  await expect.element(message).toBeVisible()
  // Before the menu is used: BlockNote leaves attributes of its menu on the text after it closes.
  await expectAccessible()
  await message.click()
  return { screen, saved }
}

// The `{{` menu takes a property of the triggering Event by its name (ADR 0391).
test('a property typed after "{{" goes into the message as a variable', async () => {
  const { screen, saved } = await writing()
  await userEvent.keyboard('{{{{event.properties.amount')
  await screen.getByRole('option', { name: 'event.properties.amount', exact: true }).click()
  await screen.getByRole('button', { name: 'Done' }).click()
  await save(screen)

  await expect
    .poll(() => JSON.stringify(saved()))
    .toContain('"props":{"name":"event.properties.amount","fallback":""}')
})

test("the path picked from the menu is followed by the property's name", async () => {
  const { screen, saved } = await writing()
  await userEvent.keyboard('{{{{event')
  await screen.getByRole('option', { name: /^event\.properties\./ }).click()
  await userEvent.keyboard('total')
  await screen.getByRole('option', { name: 'event.properties.total', exact: true }).click()
  await screen.getByRole('button', { name: 'Done' }).click()
  await save(screen)

  await expect
    .poll(() => JSON.stringify(saved()))
    .toContain('"props":{"name":"event.properties.total","fallback":""}')
})
