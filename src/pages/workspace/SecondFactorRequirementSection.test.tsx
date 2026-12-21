import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type {
  SiteSecondFactorRequirementResource,
  SiteWorkspaceResource,
  SiteRequireSecondFactorInput,
} from '../../generated/site-orval/models.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import {
  getSiteWorkspacesRequireSecondFactorUrl,
  getSiteWorkspacesLiftSecondFactorRequirementUrl,
} from '../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { workspace as workspacePayload } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { worker } from '../../test/worker.ts'
import { formatDate, formatDateTime } from '../../utils/datetime.ts'
import { SecondFactorRequirementSection } from './SecondFactorRequirementSection.tsx'

const NOW = '2026-01-01T00:00:00Z'

const workspace = (over: Partial<SiteWorkspaceResource> = {}): SiteWorkspaceResource =>
  workspacePayload({
    id: '1',
    collectKey: 'ck',
    postalAddress: null,
    role: 'member',
    createdAt: NOW,
    ...over,
  })

// The Two-factor requirement as its operations answer it.
const requirement = (over: Partial<SiteSecondFactorRequirementResource> = {}) => ({
  secondFactorRequiredAt: null,
  marketingEmailArmedAt: null,
  secondFactorRequirementGraceEndsAt: null,
  revision: 1,
  ...over,
})

const listRoute = getSiteWorkspacesListMockHandler([workspace()])

test('a member holding second_factor:manage switches the requirement on', async () => {
  const required: string[] = []
  worker.use(
    listRoute,
    http.put<{ workspaceId: string }, SiteRequireSecondFactorInput>(
      getSiteWorkspacesRequireSecondFactorUrl(':workspaceId'),
      ({ params }) => {
        required.push(params.workspaceId)
        return HttpResponse.json(requirement({ secondFactorRequiredAt: '2026-03-01T00:00:00Z' }))
      },
    ),
  )
  const { screen } = await renderWithRouter(
    <SecondFactorRequirementSection
      workspace={workspace({ permissions: ['second_factor:manage'] })}
    />,
  )

  const toggle = screen.getByRole('switch', { name: 'Require two-factor authentication' })
  await expect.element(toggle).toBeEnabled()
  await toggle.click()

  await expect.poll(() => required).toEqual([workspace().id])
})

test('switching the requirement off asks first, then lifts it', async () => {
  const lifted: string[] = []
  worker.use(
    listRoute,
    http.delete<{ workspaceId: string }>(
      getSiteWorkspacesLiftSecondFactorRequirementUrl(':workspaceId'),
      ({ params }) => {
        lifted.push(params.workspaceId)
        return HttpResponse.json(requirement())
      },
    ),
  )
  const { screen } = await renderWithRouter(
    <SecondFactorRequirementSection
      workspace={workspace({
        permissions: ['second_factor:manage'],
        secondFactorRequiredAt: '2026-03-01T00:00:00Z',
      })}
    />,
  )

  await screen.getByRole('switch', { name: 'Require two-factor authentication' }).click()
  await expect.element(screen.getByRole('dialog')).toBeVisible()
  await expectAccessible()
  expect(lifted).toEqual([])
  await screen.getByRole('dialog').getByRole('button', { name: 'Turn off the requirement' }).click()

  await expect.poll(() => lifted).toEqual([workspace().id])
})

test('without second_factor:manage the requirement and its grace show but do not change', async () => {
  worker.use(listRoute)
  const required = workspace({
    secondFactorRequiredAt: '2026-03-01T00:00:00Z',
    secondFactorRequirementGraceEndsAt: '2026-03-08T00:00:00Z',
  })
  const { screen } = await renderWithRouter(<SecondFactorRequirementSection workspace={required} />)

  const toggle = screen.getByRole('switch', { name: 'Require two-factor authentication' })
  await expect.element(toggle).toBeChecked()
  await expect.element(toggle).toBeDisabled()
  await expect
    .element(screen.getByText(new RegExp(`have until ${formatDate('2026-03-08T00:00:00Z', 'en')}`)))
    .toBeInTheDocument()
})

test('an owner sees when and why arming marketing email locked the requirement', async () => {
  worker.use(listRoute)
  const armedAt = '2026-01-02T12:00:00Z'
  const required = workspace({
    role: 'owner',
    permissions: ['second_factor:manage'],
    secondFactorRequiredAt: NOW,
    secondFactorRequirementGraceEndsAt: '2026-01-08T00:00:00Z',
    marketingEmailArmedAt: armedAt,
  })
  const { screen } = await renderWithRouter(<SecondFactorRequirementSection workspace={required} />)

  const toggle = screen.getByRole('switch', { name: 'Require two-factor authentication' })
  await expect.element(toggle).toBeChecked()
  await expect.element(toggle).toBeDisabled()
  await expect
    .element(
      screen.getByText(
        `Two-factor authentication is required because this workspace armed marketing email on ${formatDateTime(armedAt, 'en')}.`,
      ),
    )
    .toBeVisible()
  await expect
    .element(screen.getByText(`Required since ${formatDate(NOW, 'en')}.`, { exact: false }))
    .toBeVisible()
})
