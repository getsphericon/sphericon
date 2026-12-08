import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import {
  handleSiteBrandKitGet,
  handleSiteBrandKitRecreateStarterTemplates,
  handleSiteBrandKitSave,
  handleSiteImagesUpload,
  handleSiteWorkspacesList,
} from '../../generated/site/msw.gen.ts'
import type {
  Permission,
  BrandKitResource,
  SiteImage,
  SiteWorkspaceResource,
} from '../../generated/site/types.gen.ts'
import { Route as brandKitRoute } from '../../routes/workspaces/$workspaceId/brand-kit.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { hex, TIMESTAMPS, testId, workspace as workspacePayload } from '../../test/payloads.ts'
import { problem } from '../../test/problem.ts'
import { recording, requestTarget } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { BrandKitPage } from './page.tsx'

const workspace = (permissions: Permission[]): SiteWorkspaceResource =>
  workspacePayload({
    id: '1',
    collectKey: 'ck',
    postalAddress: null,
    permissions,
    mcpUrl: 'https://example.com/mcp',
    role: 'member',
  })

const renderPage = async (permissions: Permission[]) => {
  worker.use(handleSiteWorkspacesList({ body: [workspace(permissions)] }))
  return renderWithRouter(<BrandKitPage />, routeMount(brandKitRoute, { workspaceId: '1' }))
}

const KIT: BrandKitResource = {
  saved: true,
  accentColor: hex('ff5500'),
  textColor: hex('102030'),
  backgroundColor: hex('f0f4f8'),
  headingFont: 'Georgia, serif',
  bodyFont: 'Verdana, sans-serif',
  logoUrl: 'https://cdn.acme.co/logo.png',
  websiteUrl: 'https://acme.co',
  buttonTextColor: hex('fefefe'),
  buttonRadius: 12,
  footerText: 'Acme Inc',
  updatedAt: '2026-01-01T00:00:00Z',
  revision: 2,
}

const UNSAVED: BrandKitResource = {
  ...KIT,
  saved: false,
  accentColor: hex('2563eb'),
  logoUrl: '',
  websiteUrl: '',
  footerText: '',
  updatedAt: null,
  revision: 1,
}

test('brand_kit:manage saves the Brand kit and the first save announces the starter templates', async () => {
  const bodies: unknown[] = []
  worker.use(
    handleSiteBrandKitGet({ body: UNSAVED }),
    handleSiteBrandKitSave(recording(bodies, KIT)),
  )
  const { screen } = await renderPage(['brand_kit:manage'])

  await expect.element(screen.getByText(/also creates four starter templates/)).toBeInTheDocument()
  await expectAccessible()
  await expect
    .element(screen.getByRole('button', { name: 'Recreate the starter templates' }))
    .not.toBeInTheDocument()
  await screen.getByLabelText('Footer').fill('Acme Inc')
  await screen.getByLabelText('Website').fill(' https://acme.co/shop ')
  await screen.getByRole('button', { name: 'Save' }).click()

  // The kit goes as read with the edits, the website as typed: the server trims it (ADR 0206).
  await expect
    .poll(() => bodies)
    .toEqual([{ ...UNSAVED, footerText: 'Acme Inc', websiteUrl: ' https://acme.co/shop ' }])
})

// The Brand kit's style is the fields a message's Style panel edits (ADR 0218): each shows the
// kit's value and its edit is saved into the kit.
test("the kit's style fields show its values and save their edits", async () => {
  const bodies: unknown[] = []
  worker.use(handleSiteBrandKitGet({ body: KIT }), handleSiteBrandKitSave(recording(bodies, KIT)))
  const { screen } = await renderPage(['brand_kit:manage'])

  await expect.element(screen.getByLabelText('Accent color')).toHaveValue(KIT.accentColor)
  await expect.element(screen.getByLabelText('Body font')).toHaveValue(KIT.bodyFont)
  await screen.getByLabelText('Heading font').fill('Helvetica, sans-serif')
  await screen.getByLabelText('Button corner radius (px)').fill('6')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([{ ...KIT, headingFont: 'Helvetica, sans-serif', buttonRadius: 6 }])
})

test('a saved kit is recreated into starter templates only after a confirmation', async () => {
  const recreateRequests: string[] = []
  worker.use(
    handleSiteBrandKitGet({ body: KIT }),
    handleSiteBrandKitRecreateStarterTemplates(({ request }) => {
      recreateRequests.push(requestTarget(request))
      return HttpResponse.json([], { status: 201 })
    }),
  )
  const { screen } = await renderPage(['brand_kit:manage'])

  await screen.getByRole('button', { name: 'Recreate the starter templates' }).click()
  await expect.element(screen.getByText(/Templates and messages that already exist/)).toBeVisible()
  await screen.getByRole('button', { name: 'Cancel' }).click()
  expect(recreateRequests).toEqual([])

  await screen.getByRole('button', { name: 'Recreate the starter templates' }).click()
  await screen.getByRole('button', { name: 'Recreate', exact: true }).click()
  await expect
    .poll(() => recreateRequests)
    .toEqual(['POST /site/workspaces/1/brand-kit/starter-templates'])
})

test('the recreation waits while the form holds a change, and a Save makes the form clean', async () => {
  let current = KIT
  worker.use(
    handleSiteBrandKitGet(() => HttpResponse.json(current)),
    handleSiteBrandKitSave(async ({ request }) => {
      current = { ...KIT, ...((await request.json()) as object), revision: 3 }
      return HttpResponse.json(current)
    }),
  )
  const { screen } = await renderPage(['brand_kit:manage'])
  const recreate = screen.getByRole('button', { name: 'Recreate the starter templates' })
  await expect.element(recreate).toBeEnabled()

  await screen.getByLabelText('Footer').fill('Mine')
  await expect.element(recreate).toBeDisabled()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText('Brand kit saved')).toBeInTheDocument()
  await expect.element(screen.getByLabelText('Footer')).toHaveValue('Mine')
  await expect.element(recreate).toBeEnabled()
})

test('without brand_kit:manage the Brand kit shows but does not change', async () => {
  worker.use(handleSiteBrandKitGet({ body: KIT }))
  const { screen } = await renderPage([])

  await expect.element(screen.getByLabelText('Footer')).toHaveValue('Acme Inc')
  await expect.element(screen.getByLabelText('Footer')).toBeDisabled()
  await expect
    .element(screen.getByText('Only owners and admins can change the Brand kit'))
    .toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Save' })).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Upload logo' })).not.toBeInTheDocument()
})

test('a refused value shows the reason the server gave', async () => {
  worker.use(
    handleSiteBrandKitGet({ body: KIT }),
    handleSiteBrandKitSave(() =>
      problem(422, { detail: 'accentColor must be a color like #1a2b3c' }),
    ),
  )
  const { screen } = await renderPage(['brand_kit:manage'])

  await expect.element(screen.getByLabelText('Footer')).toHaveValue('Acme Inc')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .element(screen.getByText('accentColor must be a color like #1a2b3c'))
    .toBeInTheDocument()
})

const UPLOADED: SiteImage = {
  id: testId(30),
  url: 'https://app.test/media/0123456789abcdef0123456789abcdef.png',
  type: 'png',
  size: 4,
  createdAt: TIMESTAMPS.createdAt,
}

// pickLogo chooses file in the logo's upload: Mantine's FileButton opens a hidden file input.
async function pickLogo(screen: Awaited<ReturnType<typeof renderPage>>['screen'], file: File) {
  await expect.element(screen.getByRole('button', { name: 'Upload logo' })).toBeVisible()
  const input = screen.container.querySelector('input[type="file"]')
  expect(input).not.toBeNull()
  await userEvent.upload(input ?? document.body, file)
}

const PNG = new File([new Uint8Array([137, 80, 78, 71])], 'q3-logo.png', { type: 'image/png' })

// The logo is uploaded to the image library instead of hosted elsewhere: its address fills the
// logo's field, which stays an address, the page shows the picture, and Save stores the address.
test('an uploaded logo fills the logo address, shows, and is saved', async () => {
  const uploads: string[] = []
  const bodies: unknown[] = []
  let current = KIT
  worker.use(
    handleSiteBrandKitGet(() => HttpResponse.json(current)),
    handleSiteImagesUpload(async ({ request }) => {
      const file = await request.arrayBuffer()
      uploads.push(`${requestTarget(request)} ${file.byteLength}`)
      return HttpResponse.json(UPLOADED)
    }),
    handleSiteBrandKitSave(async ({ request }) => {
      const body = await request.json()
      bodies.push(body)
      current = { ...KIT, logoUrl: body.logoUrl, revision: 3 }
      return HttpResponse.json(current)
    }),
  )
  const { screen } = await renderPage(['brand_kit:manage'])

  await expect
    .element(screen.getByRole('img', { name: 'Logo' }))
    .toHaveAttribute('src', KIT.logoUrl)
  await pickLogo(screen, PNG)

  await expect.element(screen.getByLabelText('Logo address')).toHaveValue(UPLOADED.url)
  await expect
    .element(screen.getByRole('img', { name: 'Logo' }))
    .toHaveAttribute('src', UPLOADED.url)
  expect(uploads).toEqual(['POST /site/workspaces/1/images 4'])
  await expectAccessible()
  await screen.getByRole('button', { name: 'Save' }).click()
  await expect.poll(() => bodies).toEqual([{ ...KIT, logoUrl: UPLOADED.url }])
  await expect.element(screen.getByText('Brand kit saved')).toBeInTheDocument()
  await expect.element(screen.getByLabelText('Logo address')).toHaveValue(UPLOADED.url)
  await expect
    .element(screen.getByRole('img', { name: 'Logo' }))
    .toHaveAttribute('src', UPLOADED.url)
})

// An instance with no storage for uploads leaves the logo to its address, and says why.
test('without storage the Brand kit has only the logo address', async () => {
  worker.use(handleSiteBrandKitGet({ body: KIT }))
  worker.use(
    handleSiteWorkspacesList({
      body: [{ ...workspace(['brand_kit:manage']), imageUploadAvailable: false }],
    }),
  )
  const { screen } = await renderWithRouter(
    <BrandKitPage />,
    routeMount(brandKitRoute, { workspaceId: '1' }),
  )

  await expect.element(screen.getByLabelText('Logo address')).toBeEnabled()
  await expect
    .element(
      screen.getByText('This instance has no storage for uploaded pictures', { exact: false }),
    )
    .toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Upload logo' })).not.toBeInTheDocument()
  await expectAccessible()
})

// A file the library refuses says why, and the logo stays the one the form held.
test.each([
  [422, 'the file is not a PNG, JPEG or GIF picture'],
  [413, 'the request body is larger than the limit of 5242880 bytes'],
])('a refused upload (%i) shows its reason and keeps the logo', async (status, detail) => {
  worker.use(
    handleSiteBrandKitGet({ body: KIT }),
    handleSiteImagesUpload(() => problem(status, { detail })),
  )
  const { screen } = await renderPage(['brand_kit:manage'])

  await pickLogo(screen, PNG)

  await expect.element(screen.getByText(detail)).toBeVisible()
  await expect.element(screen.getByLabelText('Logo address')).toHaveValue(KIT.logoUrl)
  await expect
    .element(screen.getByRole('img', { name: 'Logo' }))
    .toHaveAttribute('src', KIT.logoUrl)
})
