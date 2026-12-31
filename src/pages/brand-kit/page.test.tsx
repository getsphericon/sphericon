import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  SiteBrandKitSaveBody as zSiteBrandKitSaveBody,
  SiteBrandKitSaveResponse as zSiteBrandKitSaveResponse,
} from '../../generated/site-orval/forms.ts'
import type {
  EmailBlock,
  Permission,
  BrandKitResource,
  SiteWorkspaceResource,
  SiteSaveBrandKitInput,
} from '../../generated/site-orval/models.ts'
import { getSiteBrandKitGetMockHandler } from '../../generated/site-orval/site-brand-kit/site-brand-kit.msw.ts'
import {
  getSiteBrandKitSaveUrl,
  getSiteBrandKitGetUrl,
} from '../../generated/site-orval/site-brand-kit/site-brand-kit.ts'
import { getSiteImagesCreateUrl } from '../../generated/site-orval/site-images/site-images.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as brandKitRoute } from '../../routes/workspaces/$workspaceId/brand-kit.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { DEFAULT_FOOTER, hex, workspace as workspacePayload } from '../../test/payloads.ts'
import { pickPicture, UPLOADED_IMAGE, UPLOADED_PICTURE } from '../../test/pictureUpload.ts'
import { recording, requestTarget } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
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

const renderPage = async (
  permissions: Permission[],
  overrides: Partial<SiteWorkspaceResource> = {},
) => {
  worker.use(getSiteWorkspacesListMockHandler([{ ...workspace(permissions), ...overrides }]))
  return renderWithRouter(<BrandKitPage />, routeMount(brandKitRoute, { workspaceId: '1' }))
}

// A footer the Workspace wrote: one paragraph, no tag in it.
const ACME_FOOTER: EmailBlock[] = [
  {
    id: 'acme-1',
    type: 'paragraph',
    props: {},
    content: [{ type: 'text', text: 'Acme Inc, 1 Main St', styles: {} }],
    children: [],
  },
]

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
  footer: ACME_FOOTER,
  defaultFooter: DEFAULT_FOOTER,
  footerWarnings: [],
  updatedAt: '2026-01-01T00:00:00Z',
  revision: 2,
}

test('the recreation waits while the form holds a change, and a Save makes the form clean', async () => {
  let current = KIT
  worker.use(
    http.get<{ workspaceId: string }>(getSiteBrandKitGetUrl(':workspaceId'), () =>
      HttpResponse.json(current),
    ),
    http.put<{ workspaceId: string }, SiteSaveBrandKitInput>(
      getSiteBrandKitSaveUrl(':workspaceId'),
      async ({ request }) => {
        const body = zSiteBrandKitSaveBody.parse(await request.json())
        current = zSiteBrandKitSaveResponse.parse({ ...KIT, ...body, revision: 3 })
        return HttpResponse.json(current)
      },
    ),
  )
  const { screen } = await renderPage(['brand_kit:manage'])
  const recreate = screen.getByRole('button', { name: 'Recreate the starter templates' })
  await expect.element(recreate).toBeEnabled()

  await screen.getByLabelText('Website').fill('https://acme.co/shop')
  await expect.element(recreate).toBeDisabled()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText('Brand kit saved')).toBeInTheDocument()
  await expect.element(screen.getByLabelText('Website')).toHaveValue('https://acme.co/shop')
  await expect.element(recreate).toBeEnabled()
})

test('without brand_kit:manage the Brand kit shows but does not change', async () => {
  worker.use(getSiteBrandKitGetMockHandler(KIT))
  const { screen } = await renderPage([])

  await expect.element(screen.getByLabelText('Website')).toHaveValue('https://acme.co')
  await expect.element(screen.getByLabelText('Website')).toBeDisabled()
  await expect.element(screen.getByRole('button', { name: 'Save' })).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Upload logo' })).not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Restore the default footer' }))
    .not.toBeInTheDocument()
})

// The default is no copy of the footer: the kit goes back to having none set, so it follows the default.
test('Restore the default footer shows the default in the editor and the save clears the footer to none set', async () => {
  const bodies: unknown[] = []
  worker.use(
    getSiteBrandKitGetMockHandler(KIT),
    http.put<{ workspaceId: string }, SiteSaveBrandKitInput>(
      getSiteBrandKitSaveUrl(':workspaceId'),
      recording(bodies, KIT),
    ),
  )
  const { screen } = await renderPage(['brand_kit:manage'])
  await expect.element(screen.getByText('Acme Inc, 1 Main St')).toBeVisible()
  await expect.element(screen.getByText(/If you no longer wish/)).not.toBeInTheDocument()

  await screen.getByRole('button', { name: 'Restore the default footer' }).click()

  await expect
    .element(screen.getByText(/If you no longer wish to receive these emails/))
    .toBeVisible()
  await expect.element(screen.getByText('Acme Inc, 1 Main St')).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Save' }).click()
  await expect.poll(() => bodies).toEqual([{ ...KIT, footer: [] }])
})

// The logo is uploaded to the image library instead of hosted elsewhere: its address fills the
// logo's field, which stays an address, the page shows the picture, and Save stores the address.
test('an uploaded logo fills the logo address, shows, and is saved', async () => {
  const uploads: string[] = []
  const bodies: unknown[] = []
  let current = KIT
  worker.use(
    http.get<{ workspaceId: string }>(getSiteBrandKitGetUrl(':workspaceId'), () =>
      HttpResponse.json(current),
    ),
    http.post<{ workspaceId: string }, Blob>(
      getSiteImagesCreateUrl(':workspaceId'),
      async ({ request }) => {
        const file = await request.arrayBuffer()
        uploads.push(`${requestTarget(request)} ${file.byteLength}`)
        return HttpResponse.json(UPLOADED_IMAGE)
      },
    ),
    http.put<{ workspaceId: string }, SiteSaveBrandKitInput>(
      getSiteBrandKitSaveUrl(':workspaceId'),
      async ({ request }) => {
        const body = await request.json()
        bodies.push(body)
        current = { ...KIT, logoUrl: body.logoUrl, revision: 3 }
        return HttpResponse.json(current)
      },
    ),
  )
  const { screen } = await renderPage(['brand_kit:manage'])

  await expect
    .element(screen.getByRole('img', { name: 'Logo' }))
    .toHaveAttribute('src', KIT.logoUrl)
  await pickPicture(screen, 'Upload logo')

  await expect.element(screen.getByLabelText('Logo address')).toHaveValue(UPLOADED_PICTURE)
  await expect
    .element(screen.getByRole('img', { name: 'Logo' }))
    .toHaveAttribute('src', UPLOADED_PICTURE)
  expect(uploads).toEqual(['POST /ui/workspaces/1/images 4'])
  await expectAccessible()
  await screen.getByRole('button', { name: 'Save' }).click()
  await expect.poll(() => bodies).toEqual([{ ...KIT, logoUrl: UPLOADED_PICTURE }])
  await expect.element(screen.getByText('Brand kit saved')).toBeInTheDocument()
  await expect.element(screen.getByLabelText('Logo address')).toHaveValue(UPLOADED_PICTURE)
  await expect
    .element(screen.getByRole('img', { name: 'Logo' }))
    .toHaveAttribute('src', UPLOADED_PICTURE)
})

// A file the library refuses says why, and the logo stays the one the form held.
test.each([
  [422, 'the file is not a PNG, JPEG or GIF picture'],
  [413, 'the request body is larger than the limit of 5242880 bytes'],
])('a refused upload (%i) shows its reason and keeps the logo', async (status, detail) => {
  worker.use(
    getSiteBrandKitGetMockHandler(KIT),
    http.post<{ workspaceId: string }, Blob>(getSiteImagesCreateUrl(':workspaceId'), () =>
      siteRefusal(status, { fields: {}, form: detail }),
    ),
  )
  const { screen } = await renderPage(['brand_kit:manage'])

  await pickPicture(screen, 'Upload logo')

  await expect.element(screen.getByText(detail)).toBeVisible()
  await expect.element(screen.getByLabelText('Logo address')).toHaveValue(KIT.logoUrl)
  await expect
    .element(screen.getByRole('img', { name: 'Logo' }))
    .toHaveAttribute('src', KIT.logoUrl)
})
