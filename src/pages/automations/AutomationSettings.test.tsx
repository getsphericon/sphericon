import { http } from 'msw'
import { expect, test } from 'vitest'

import { getSiteAutomationsReviewUrl } from '../../generated/site-orval/site-automations/site-automations.ts'
import { draftAutomation, renderEditor } from '../../test/automationEditor.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'

test('the Automation settings save the Public name by itself', async () => {
  const { screen, bodies } = await renderEditor({
    ...draftAutomation([]),
    publicName: 'Old welcome messages',
  })

  await screen.getByRole('button', { name: 'Automation settings' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Automation settings' })
  const name = dialog.getByRole('textbox', { name: 'Public name' })
  await expect.element(name).toHaveValue('Old welcome messages')
  await expectAccessible()
  await name.fill('Welcome messages')
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => bodies).toEqual([{ publicName: 'Welcome messages' }])
  await expect.element(dialog).not.toBeInTheDocument()
})

test('Publish shows the refusal when the Automation needs a Public name', async () => {
  const message = 'Add a Public name before publishing a version with a Send step.'
  const { screen } = await renderEditor(
    { ...draftAutomation([]), publicName: null },
    http.get<{ workspaceId: string; automationId: string }>(
      getSiteAutomationsReviewUrl(':workspaceId', ':automationId'),
      () => siteRefusal(400, { fields: { publicName: message } }),
    ),
  )

  await screen.getByRole('button', { name: 'Publish' }).click()

  await expect.element(screen.getByText(message)).toBeVisible()
})
