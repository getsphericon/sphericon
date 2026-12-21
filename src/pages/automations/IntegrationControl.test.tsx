import { Button } from '@mantine/core'
import { expect, test } from 'vitest'

import { refusedBy } from '../../forms/refusals.ts'
import { submitForm } from '../../forms/submitForm.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import { getSiteIntegrationsListMockHandler } from '../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { emailIntegration, testId } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { refusedWith } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { IntegrationControl } from './IntegrationControl.tsx'

// The Save button's label: a test's own word, not the app's catalog.
const SAVE = 'Save'

// The picker in a send step's form, bound to its integrationId: Save submits the form, and the
// server refuses it at that field.
function Harness({ refusal }: { refusal: Record<string, string[]> }) {
  const form = useAppForm({
    defaultValues: { integrationId: testId(21) },
    validators: {
      onSubmitAsync: async ({ formApi }) => refusedBy(formApi, refusedWith(refusal)),
    },
  })
  return (
    <form
      onSubmit={(event) => {
        event.preventDefault()
        void submitForm(form)
      }}
    >
      <form.AppField name="integrationId">
        {() => <IntegrationControl channel="email" />}
      </form.AppField>
      <Button type="submit">{SAVE}</Button>
    </form>
  )
}

test("the form's error at the step's integrationId shows on the picker", async () => {
  worker.use(getSiteIntegrationsListMockHandler([emailIntegration(testId(21), 'Mailgun relay')]))
  const { screen } = await renderWithRouter(
    <Harness refusal={{ integrationId: ['The integration is archived'] }} />,
    routeMount(workspaceRoute, { workspaceId: '1' }),
  )
  const picker = screen.getByRole('combobox', { name: 'Integration' })
  await expect.element(picker).toHaveValue('Mailgun relay')

  await screen.getByRole('button', { name: SAVE }).click()

  await expect.element(screen.getByText('The integration is archived')).toBeVisible()
  await expect.element(picker).toHaveAttribute('aria-invalid', 'true')
  await expectAccessible()
})
