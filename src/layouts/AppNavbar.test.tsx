import { expect, test } from 'vitest'

import { Route as emailMetricsRoute } from '../routes/workspaces/$workspaceId/analytics/email-metrics.tsx'
import { Route as newPeopleRoute } from '../routes/workspaces/$workspaceId/analytics/new-people.tsx'
import { Route as contactsRoute } from '../routes/workspaces/$workspaceId/contacts/index.tsx'
import { Route as customFieldsRoute } from '../routes/workspaces/$workspaceId/custom-fields/index.tsx'
import { Route as overviewRoute } from '../routes/workspaces/$workspaceId/index.tsx'
import { Route as rulesRoute } from '../routes/workspaces/$workspaceId/rules/index.tsx'
import { Route as transactionalEmailsRoute } from '../routes/workspaces/$workspaceId/transactional-emails/index.tsx'
import { expectAccessible } from '../test/expectAccessible.ts'
import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../test/routeMount.ts'
import { AppNavbar } from './AppNavbar.tsx'

test('an analytics report links in the default window outside the section, which the URL leaves out', async () => {
  const { screen } = await renderWithRouter(<AppNavbar workspaceId="AcmeWs01" />)
  await screen.getByText('Analytics', { exact: true }).click()

  await expect
    .element(screen.getByRole('link', { name: 'New people', exact: true }))
    .toHaveAttribute('href', routeMount(newPeopleRoute, { workspaceId: 'AcmeWs01' }).initialPath)
  await expectAccessible()
})

test("the overview's period does not ride into the analytics links", async () => {
  const { screen } = await renderWithRouter(
    <AppNavbar workspaceId="AcmeWs01" />,
    withSearch(routeMount(overviewRoute, { workspaceId: 'AcmeWs01' }), { range: '90d' }),
  )
  await screen.getByText('Analytics', { exact: true }).click()

  await expect
    .element(screen.getByRole('link', { name: 'New people', exact: true }))
    .toHaveAttribute('href', routeMount(newPeopleRoute, { workspaceId: 'AcmeWs01' }).initialPath)
})

test('the analytics group is open on one of its reports, and keeps the chosen window', async () => {
  const { screen } = await renderWithRouter(
    <AppNavbar workspaceId="AcmeWs01" />,
    withSearch(routeMount(newPeopleRoute, { workspaceId: 'AcmeWs01' }), { range: '90d' }),
  )

  await expect
    .element(screen.getByRole('link', { name: 'Email metrics', exact: true }))
    .toHaveAttribute(
      'href',
      `${routeMount(emailMetricsRoute, { workspaceId: 'AcmeWs01' }).initialPath}?range=90d`,
    )
})

test('only the section being viewed is current, the overview not on a page under it', async () => {
  const { screen } = await renderWithRouter(
    <AppNavbar workspaceId="AcmeWs01" />,
    routeMount(contactsRoute, { workspaceId: 'AcmeWs01' }),
  )

  await expect
    .element(screen.getByRole('link', { name: 'Contacts', exact: true }))
    .toHaveAttribute('aria-current', 'page')
  await expect
    .element(screen.getByRole('link', { name: 'Overview', exact: true }))
    .not.toHaveAttribute('aria-current')
})

test('the people sections sit under one group, closed until one of them is viewed', async () => {
  const { screen } = await renderWithRouter(<AppNavbar workspaceId="AcmeWs01" />)

  await expect.element(screen.getByText('People', { exact: true })).toBeVisible()
  await expect
    .element(screen.getByRole('link', { name: 'Contacts', exact: true }))
    .not.toBeInTheDocument()
})

test('the people group is open on one of its pages', async () => {
  const { screen } = await renderWithRouter(
    <AppNavbar workspaceId="AcmeWs01" />,
    routeMount(customFieldsRoute, { workspaceId: 'AcmeWs01' }),
  )

  await expect.element(screen.getByRole('link', { name: 'Contacts', exact: true })).toBeVisible()
  await expect
    .element(screen.getByRole('link', { name: 'Suppression list', exact: true }))
    .toBeVisible()
})

test('the email sections sit under one group, closed until one of them is viewed', async () => {
  const { screen } = await renderWithRouter(<AppNavbar workspaceId="AcmeWs01" />)

  await expect.element(screen.getByRole('link', { name: 'Broadcasts', exact: true })).toBeVisible()
  await expect
    .element(screen.getByRole('link', { name: 'Channels', exact: true }))
    .not.toBeInTheDocument()
  await expect.element(screen.getByText('Emails', { exact: true })).toBeVisible()
  await expect
    .element(screen.getByRole('link', { name: 'Templates', exact: true }))
    .not.toBeInTheDocument()
})

test('the email group is open on one of its pages', async () => {
  const { screen } = await renderWithRouter(
    <AppNavbar workspaceId="AcmeWs01" />,
    routeMount(transactionalEmailsRoute, { workspaceId: 'AcmeWs01' }),
  )

  await expect.element(screen.getByRole('link', { name: 'Templates', exact: true })).toBeVisible()
})

test('the workflow group is open on one of its pages', async () => {
  const { screen } = await renderWithRouter(
    <AppNavbar workspaceId="AcmeWs01" />,
    routeMount(rulesRoute, { workspaceId: 'AcmeWs01' }),
  )

  await expect.element(screen.getByRole('link', { name: 'Automations', exact: true })).toBeVisible()
})

test('the website group announces its pages as coming soon, without links', async () => {
  const { screen } = await renderWithRouter(<AppNavbar workspaceId="AcmeWs01" />)
  await screen.getByText('Website', { exact: true }).click()

  await expect.element(screen.getByText('Popups', { exact: true })).toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Popups' })).not.toBeInTheDocument()
})
