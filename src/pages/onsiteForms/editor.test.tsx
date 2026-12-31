import type { FormDocument } from '@sphericon/analytics/form-blocks'
import type { FormStep } from '@sphericon/analytics/form-document'
import { http, HttpResponse } from 'msw'
import { expect, test, vi } from 'vitest'
import { page as browser, userEvent } from 'vitest/browser'

import type {
  SiteOnsiteFormDetail,
  SiteOnsiteFormInput,
  SiteOnsiteFormListItem,
  SiteOnsiteFormCreateInput,
  RevisionInput,
} from '../../generated/site-orval/models.ts'
import { getSiteBrandKitGetMockHandler } from '../../generated/site-orval/site-brand-kit/site-brand-kit.msw.ts'
import { getSiteOnsiteFormsGetMockHandler } from '../../generated/site-orval/site-on-site-forms/site-on-site-forms.msw.ts'
import {
  getSiteOnsiteFormsListUrl,
  getSiteOnsiteFormsCreateUrl,
  getSiteOnsiteFormsGetUrl,
  getSiteOnsiteFormsUpdateUrl,
  getSiteOnsiteFormsPreviewUrl,
} from '../../generated/site-orval/site-on-site-forms/site-on-site-forms.ts'
import { getSiteSegmentsGetUrl } from '../../generated/site-orval/site-segments/site-segments.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as listRoute } from '../../routes/workspaces/$workspaceId/onsite-forms.tsx'
import { Route as newRoute } from '../../routes/workspaces/$workspaceId/onsite-forms/new.tsx'
import { Route as editRoute } from '../../routes/workspaces/$workspaceId/onsite-forms_/$onsiteFormId/edit.tsx'
import { Route as privacyRoute } from '../../routes/workspaces/$workspaceId/settings/privacy.tsx'
import { inTurn, revisionChanged } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { EMPTY_CONDITION, page, UNSAVED_BRAND_KIT, workspace } from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { NewOnsiteFormModal } from './create.tsx'
import { OnsiteFormEditorPage } from './editor.tsx'
import { OnsiteFormsListPage } from './list.tsx'

const workspaceId = '101'
const detail = {
  id: '200',
  name: 'Newsletter signup',
  format: 'popup',
  purpose: 'capture',
  activityState: 'inactive',
  liveVersion: null,
  draftVersion: 1,
  archivedAt: null,
  revision: 1,
  liveSegment: null,
} as const

// A popup that asks for an email and thanks the visitor, in the Brand kit's colors.
function popup({
  heading,
  thanks = 'Thank you',
}: { heading?: string; thanks?: string } = {}): FormDocument {
  const capture: FormDocument['root']['props']['capture'] = [
    { type: 'Email', props: { id: 'email', label: 'Email' } },
    { type: 'Button', props: { id: 'submit', action: 'submit', label: 'Sign up' } },
  ]
  if (heading !== undefined) {
    capture.unshift({ type: 'Heading', props: { id: 'heading', text: heading } })
  }
  return {
    content: [],
    root: {
      props: {
        theme: {
          background: UNSAVED_BRAND_KIT.backgroundColor,
          text: UNSAVED_BRAND_KIT.textColor,
          accent: UNSAVED_BRAND_KIT.accentColor,
          accentText: UNSAVED_BRAND_KIT.buttonTextColor,
        },
        capture,
        success: [{ type: 'Heading', props: { id: 'done', text: thanks } }],
      },
    },
  }
}

test('creates a popup from an empty list, updates its thank-you step and reopens the draft', async () => {
  await browser.viewport(1280, 900)
  const stored: SiteOnsiteFormDetail = { ...detail }
  const saves: SiteOnsiteFormInput[] = []
  const listed: SiteOnsiteFormListItem[] = []
  worker.use(
    getSiteBrandKitGetMockHandler(UNSAVED_BRAND_KIT),
    http.get<{ workspaceId: string }>(getSiteOnsiteFormsListUrl(':workspaceId'), () =>
      HttpResponse.json(page(listed)),
    ),
    getSiteOnsiteFormsGetMockHandler(() => stored),
    http.post<{ workspaceId: string }, SiteOnsiteFormCreateInput>(
      getSiteOnsiteFormsCreateUrl(':workspaceId'),
      async ({ request }) => {
        const body = await request.json()
        stored.definition = { ...body.definition, segmentVersion: null }
        listed.push({ ...detail, priority: 'normal', newContacts: 0, views: 0, submitRate: null })
        return HttpResponse.json(detail)
      },
    ),
    http.put<{ workspaceId: string; onsiteFormId: string }, SiteOnsiteFormInput>(
      getSiteOnsiteFormsUpdateUrl(':workspaceId', ':onsiteFormId'),
      async ({ request }) => {
        const body = await request.json()
        saves.push(body)
        stored.definition = { ...body.definition, segmentVersion: null }
        return HttpResponse.json({ ...stored, revision: detail.revision + 1 })
      },
    ),
  )
  const { router } = await renderWithRouter(<OnsiteFormsListPage />, {
    ...routeMount(listRoute, { workspaceId }),
    destinations: [
      { route: newRoute, ui: <NewOnsiteFormModal /> },
      { route: editRoute, ui: <OnsiteFormEditorPage /> },
    ],
  })
  await browser.getByRole('link', { name: 'Add on-site form' }).first().click()
  const create = browser.getByRole('dialog', { name: 'Create on-site form' })
  await expectAccessible()
  await create.getByRole('button', { name: 'Continue' }).click()
  await expect.element(create.getByRole('textbox', { name: 'Name' })).toBeInvalid()
  await create.getByRole('textbox', { name: 'Name' }).fill(detail.name)
  await create.getByRole('button', { name: 'Continue' }).click()

  await expect
    .element(browser.getByRole('heading', { name: 'Edit Newsletter signup' }))
    .toBeVisible()
  await expect.element(browser.getByRole('button', { name: 'Publish', exact: true })).toBeVisible()
  await expect.element(browser.getByRole('link', { name: 'View', exact: true })).toBeVisible()
  const canvas = browser.frameLocator(browser.getByTitle('Form canvas'))
  const capture = canvas.getByTestId('dropzone:root:capture')
  const initialHeading = capture.getByText('Sign up for updates')
  const emailLabel = capture.getByText('Email', { exact: true })
  await expect.element(initialHeading).toBeVisible()
  await expectAccessible()

  const outlineEmail = browser.getByRole('group').filter({
    has: browser.getByRole('button', { name: 'Email', exact: true }),
  })
  const outlineHeading = browser
    .getByRole('group')
    .filter({
      has: browser.getByRole('button', { name: 'Heading', exact: true }),
    })
    .last()
  await outlineEmail.hover()
  await outlineHeading.hover()
  async function moveEmailBeforeHeading() {
    await userEvent.pointer([
      { keys: '[MouseLeft>]', target: outlineEmail, coords: { x: 4, y: 12 } },
      { target: outlineEmail, coords: { x: 14, y: 12 } },
      { target: outlineHeading, coords: { x: 14, y: 3 } },
      { target: outlineHeading, coords: { x: 16, y: 3 } },
      { keys: '[/MouseLeft]' },
    ])
  }
  await moveEmailBeforeHeading()
  await expect
    .poll(
      () =>
        emailLabel.element().getBoundingClientRect().top <
        initialHeading.element().getBoundingClientRect().top,
    )
    .toBe(true)
  const undo = browser.getByRole('button', { name: /^undo$/i })
  await expect.element(undo).toBeEnabled()
  await undo.click()
  await expect
    .poll(
      () =>
        initialHeading.element().getBoundingClientRect().top <
        emailLabel.element().getBoundingClientRect().top,
    )
    .toBe(true)
  await moveEmailBeforeHeading()

  await browser.getByText('Thank-you step', { exact: true }).first().click()
  await browser.getByRole('button', { name: 'Heading', exact: true }).nth(1).click()
  const text = browser.getByRole('textbox', { name: 'Text' })
  await expect.element(text).toHaveValue('Thank you')
  await text.fill('')
  await browser.getByRole('button', { name: 'Save draft' }).click()
  await expect.element(text).toBeInvalid()
  await expect
    .element(browser.getByRole('alert'))
    .toHaveTextContent(
      'Enter plain text in the Heading block on the thank-you step (up to 200 characters).',
    )
  await text.fill('Watch your inbox')
  await browser.getByRole('button', { name: 'Save draft' }).click()
  await expect
    .poll(() => saves.at(-1)?.definition.content)
    .toMatchObject({
      root: {
        props: {
          capture: [
            { type: 'Email', props: { label: 'Email' } },
            { type: 'Heading', props: { text: 'Sign up for updates' } },
            { type: 'Button', props: { label: 'Sign up', action: 'submit' } },
          ],
          success: [
            { type: 'Heading', props: { text: 'Watch your inbox' } },
            { type: 'CheckInbox', props: { text: expect.stringContaining('Check your inbox') } },
          ],
        },
      },
    })
  await expect
    .poll(() => saves.at(-1)?.definition)
    .toMatchObject({
      audience: 'anonymous',
      closeFrequency: 'afterDays',
      closeFrequencyDays: 7,
      priority: 'normal',
    })
  await expect.element(browser.getByText('On-site form draft saved')).toBeVisible()
  await router.navigate({ to: listRoute.to, params: { workspaceId } })
  await router.navigate({ to: editRoute.to, params: { workspaceId, onsiteFormId: detail.id } })
  await browser.getByText('Thank-you step', { exact: true }).first().click()
  await browser.getByRole('button', { name: 'Heading', exact: true }).nth(1).click()
  await expect
    .element(browser.getByRole('textbox', { name: 'Text' }))
    .toHaveValue('Watch your inbox')
})

async function selectBlock(label: string) {
  await browser.getByRole('group').getByRole('button', { name: label, exact: true }).first().click()
}

async function addBlock(type: string, label: string, slot: ReturnType<typeof browser.getByTestId>) {
  const item = browser.getByTestId(`drawer-item:${type}`).first()
  // Once the pointer is down Puck replaces the drawer item with a drag preview.
  // Move directly to the canvas so the driver never targets the hidden source again.
  await userEvent.pointer([
    { keys: '[MouseLeft>]', target: item },
    { target: slot, coords: { x: 32, y: 8 } },
    { target: slot, coords: { x: 34, y: 8 } },
    { keys: '[/MouseLeft]' },
  ])
  await selectBlock(label)
}

const stepNames = { capture: 'Capture step', success: 'Thank-you step' }

test('adds an image and actions to both steps and reopens their saved fields', async () => {
  await browser.viewport(1280, 900)
  const stored: SiteOnsiteFormDetail = {
    ...detail,
    definition: {
      segmentVersion: null,
      audience: 'everyone',
      content: popup({ heading: 'Signup' }),
    },
  }
  worker.use(
    getSiteBrandKitGetMockHandler(UNSAVED_BRAND_KIT),
    getSiteOnsiteFormsGetMockHandler(() => stored),
    http.put<{ workspaceId: string; onsiteFormId: string }, SiteOnsiteFormInput>(
      getSiteOnsiteFormsUpdateUrl(':workspaceId', ':onsiteFormId'),
      async ({ request }) => {
        const body = await request.json()
        stored.definition = { ...body.definition, segmentVersion: null }
        stored.revision += 1
        return HttpResponse.json(stored)
      },
    ),
  )
  const mount = async () =>
    renderWithRouter(
      <OnsiteFormEditorPage />,
      routeMount(editRoute, { workspaceId, onsiteFormId: detail.id }),
    )
  const { screen } = await mount()
  const frame = browser.frameLocator(browser.getByTitle('Form canvas'))
  const save = browser.getByRole('button', { name: 'Save draft' })

  async function authorStep(step: FormStep, label: string) {
    await browser.getByText(stepNames[step], { exact: true }).first().click()
    const canvas = frame.getByTestId(`dropzone:root:${step}`)
    await addBlock('Image', 'Image', canvas)
    await browser.getByRole('textbox', { name: 'Alternative text' }).fill(`${label} illustration`)
    await browser
      .getByRole('textbox', { name: 'Image URL' })
      .fill(`https://media.example/${step}.png`)
    await addBlock('UrlButton', 'Link button', canvas)
    await browser.getByRole('textbox', { name: 'Label', exact: true }).fill(`${label} details`)
    const destination = browser.getByRole('textbox', { name: 'Destination URL' })
    await destination.fill(`https://shop.example/${step}`)
    await addBlock('CloseButton', 'Close button', canvas)
    await browser.getByRole('textbox', { name: 'Label', exact: true }).fill(`Leave ${label}`)
    await expect.element(canvas.getByText(`${label} details`)).toBeVisible()
    await expect.element(canvas.getByText(`Leave ${label}`)).toBeVisible()
  }
  await authorStep('capture', 'Signup')
  const destination = browser.getByRole('textbox', { name: 'Destination URL' })
  await selectBlock('Link button')
  await destination.fill('javascript:void(0)')
  await save.click()
  await expect
    .element(browser.getByRole('alert'))
    .toHaveTextContent(
      'Enter an absolute HTTP or HTTPS URL without credentials in the Link button block on the capture step.',
    )
  await expect.element(destination).toBeInvalid()
  await destination.fill('https://shop.example/capture')
  await authorStep('success', 'Thank you')
  await save.click()
  await expect.element(browser.getByText('On-site form draft saved')).toBeVisible()
  await screen.unmount()
  await mount()
  async function expectSavedStep(step: FormStep, label: string) {
    await browser.getByText(stepNames[step], { exact: true }).first().click()
    const canvas = frame.getByTestId(`dropzone:root:${step}`)
    await expect
      .element(canvas.getByAltText(`${label} illustration`))
      .toHaveAttribute('src', `https://media.example/${step}.png`)
    await expect
      .element(canvas.getByText(`${label} details`, { exact: true }))
      .toHaveAttribute('href', `https://shop.example/${step}`)
    await expect.element(canvas.getByText(`Leave ${label}`, { exact: true })).toBeVisible()
  }
  await expectSavedStep('capture', 'Signup')
  await expectSavedStep('success', 'Thank you')
})

test('says what follows a submit as the design and the verified address setting are now', async () => {
  await browser.viewport(1280, 900)
  worker.use(
    getSiteBrandKitGetMockHandler(UNSAVED_BRAND_KIT),
    getSiteWorkspacesListMockHandler([workspace({ requireVerifiedAddress: true })]),
    getSiteOnsiteFormsGetMockHandler({
      ...detail,
      definition: { segmentVersion: null, audience: 'everyone', content: popup() },
    }),
  )
  const { router } = await renderWithRouter(
    <OnsiteFormEditorPage />,
    routeMount(editRoute, { workspaceId, onsiteFormId: detail.id }),
  )
  await expect
    .element(browser.getByRole('alert'))
    .toMatchTextContent('Add the “Check your inbox” block to it.')
  // The canvas is a document of its own, which names its frame once it has loaded.
  const canvas = browser.frameLocator(browser.getByTitle('Form canvas'))
  await expect.element(canvas.getByTestId('dropzone:root:capture')).toBeVisible()
  await expectAccessible()

  await browser.getByText('Thank-you step', { exact: true }).first().click()
  await addBlock('CheckInbox', 'Check your inbox', canvas.getByTestId('dropzone:root:success'))
  await expect
    .element(browser.getByText(/the thank-you step shows the “Check your inbox” block/))
    .toBeVisible()
  await expect.element(browser.getByRole('alert')).not.toBeInTheDocument()

  await browser.getByRole('link', { name: 'Verified address setting' }).click()
  await browser.getByRole('dialog').getByRole('button', { name: 'Leave' }).click()
  await expect
    .poll(() => router.state.location)
    .toMatchObject({
      pathname: routeMount(privacyRoute, { workspaceId }).initialPath,
      hash: 'verified-address',
    })
})

test('stands on the saved draft when the read after the save fails', async () => {
  await browser.viewport(1280, 900)
  const stored: SiteOnsiteFormDetail = {
    ...detail,
    definition: {
      segmentVersion: null,
      audience: 'everyone',
      content: popup({ heading: 'Signup' }),
    },
  }
  const read = inTurn(
    () => HttpResponse.json(stored),
    () => siteRefusal(503),
  )
  worker.use(
    getSiteBrandKitGetMockHandler(UNSAVED_BRAND_KIT),
    http.get(getSiteOnsiteFormsGetUrl(':workspaceId', ':onsiteFormId'), read),
    http.put<{ workspaceId: string; onsiteFormId: string }, SiteOnsiteFormInput>(
      getSiteOnsiteFormsUpdateUrl(':workspaceId', ':onsiteFormId'),
      async ({ request }) => {
        const body = await request.json()
        return HttpResponse.json({
          ...stored,
          definition: { ...body.definition, segmentVersion: null },
          revision: stored.revision + 1,
        })
      },
    ),
  )
  await renderWithRouter(
    <OnsiteFormEditorPage />,
    routeMount(editRoute, { workspaceId, onsiteFormId: detail.id }),
  )
  const save = browser.getByRole('button', { name: 'Save draft' })
  await expect.element(save).toBeDisabled()

  await selectBlock('Heading')
  await browser.getByRole('textbox', { name: 'Text' }).fill('Join the list')
  await save.click()
  await expect.element(browser.getByText('On-site form draft saved')).toBeVisible()

  await expect.element(save).toBeDisabled()
})

test('opens and copies a saved draft preview after a temporary link request fails', async () => {
  await browser.viewport(1280, 900)
  const definition = {
    audience: 'everyone' as const,
    content: popup({ heading: 'A saved heading', thanks: 'A saved thank-you' }),
  }
  const revisions: number[] = []
  const reply = inTurn(revisionChanged, () => HttpResponse.json({ token: 'temporary-token' }))
  const copy = vi.spyOn(navigator.clipboard, 'writeText').mockResolvedValue(undefined)
  worker.use(
    getSiteOnsiteFormsGetMockHandler({
      ...detail,
      revision: 7,
      definition: { ...definition, segmentVersion: null },
    }),
    http.post<{ workspaceId: string; onsiteFormId: string }, RevisionInput>(
      getSiteOnsiteFormsPreviewUrl(':workspaceId', ':onsiteFormId'),
      async ({ request }) => {
        const body = await request.json()
        revisions.push(body.revision)
        return reply()
      },
    ),
  )
  try {
    await renderWithRouter(
      <OnsiteFormEditorPage />,
      routeMount(editRoute, { workspaceId, onsiteFormId: detail.id }),
    )
    await browser.getByText('Thank-you step', { exact: true }).first().click()
    await browser.getByRole('button', { name: 'Heading', exact: true }).nth(1).click()
    const text = browser.getByRole('textbox', { name: 'Text' })
    await expect.element(text).toHaveValue('A saved thank-you')
    await text.fill('An unsaved thank-you')
    await expect.element(browser.getByRole('button', { name: 'Save draft' })).toBeEnabled()
    await browser.getByRole('button', { name: 'Preview saved draft' }).click()
    const dialog = browser.getByRole('dialog', { name: 'Preview saved draft' })
    const address = dialog.getByRole('textbox', { name: 'Page URL' })
    const create = dialog.getByRole('button', { name: 'Create preview link' })
    await address.fill('https://shop.example/offers?coupon=summer#details')
    await create.click()
    await expect.element(dialog.getByText('Could not create the preview link.')).toBeVisible()
    await expect.element(dialog.getByRole('link', { name: 'Open preview' })).not.toBeInTheDocument()
    await create.click()
    const expected =
      'https://shop.example/offers?coupon=summer#details&sph_form_preview=temporary-token'
    await expect
      .element(dialog.getByRole('link', { name: 'Open preview' }))
      .toHaveAttribute('href', expected)
    await dialog.getByRole('button', { name: 'Copy preview link' }).click()
    expect(copy).toHaveBeenCalledWith(expected)
    expect(revisions).toEqual([7, 7])
  } finally {
    copy.mockRestore()
  }
})

test('saves and reopens Display rules while keeping the existing Segment', async () => {
  const stored: SiteOnsiteFormDetail = {
    ...detail,
    definition: {
      segmentVersion: null,
      audience: 'inSegment',
      segmentId: '451',
      content: popup(),
    },
  }
  const saves: SiteOnsiteFormInput[] = []
  const saveDraft = (body: SiteOnsiteFormInput) => {
    stored.definition = { ...body.definition, segmentVersion: null }
    stored.revision += 1
    return HttpResponse.json(stored)
  }
  const saveAnswer = inTurn(
    () => () =>
      siteRefusal(400, {
        fields: { 'definition.schedule': 'The form’s display schedule must end after it starts.' },
      }),
    () => saveDraft,
    () => saveDraft,
  )
  worker.use(
    getSiteOnsiteFormsGetMockHandler(() => stored),
    http.put<{ workspaceId: string; onsiteFormId: string }, SiteOnsiteFormInput>(
      getSiteOnsiteFormsUpdateUrl(':workspaceId', ':onsiteFormId'),
      async ({ request }) => {
        const body = await request.json()
        saves.push(body)
        return saveAnswer()(body)
      },
    ),
  )
  const { screen } = await renderWithRouter(
    <OnsiteFormEditorPage />,
    routeMount(editRoute, { workspaceId, onsiteFormId: detail.id }),
  )
  await browser.getByText('Display rules', { exact: true }).click()
  await expect.element(browser.getByRole('combobox', { name: 'Audience' })).toHaveValue('inSegment')
  const triggers = browser.getByRole('group', { name: 'Show on any of' })
  const conditions = browser.getByRole('group', { name: 'Only if all of' })
  await triggers.getByRole('spinbutton', { name: 'Delay (seconds)' }).fill('12')
  await triggers.getByRole('spinbutton', { name: 'Scroll depth (%)' }).fill('35')
  const exit = triggers.getByRole('checkbox', { name: 'Exit intent' })
  await expect.element(exit).toHaveAccessibleDescription('Fires on a desktop only')
  await exit.click()
  await conditions.getByRole('spinbutton', { name: 'Pages this visit' }).fill('3')
  await triggers.getByRole('textbox', { name: 'Event on this page' }).fill('added_to_cart')
  await browser.getByRole('checkbox', { name: 'Open directly on phones' }).click()
  await browser.getByRole('combobox', { name: 'Include page URLs' }).selectOptions('startsWith')
  await browser
    .getByRole('textbox', { name: 'Include page URL value' })
    .fill('https://shop.example/')
  await browser.getByRole('combobox', { name: 'Exclude page URLs' }).selectOptions('wildcard')
  await browser.getByRole('textbox', { name: 'Exclude page URL value' }).fill('*/checkout*')
  await browser.getByRole('combobox', { name: 'Device' }).selectOptions('desktop')
  await browser.getByRole('combobox', { name: 'Visit' }).selectOptions('returning')
  await browser.getByRole('textbox', { name: 'UTM source' }).fill('newsletter')
  await browser.getByRole('combobox', { name: 'Entry referrer' }).selectOptions('contains')
  await browser.getByRole('textbox', { name: 'Entry referrer value' }).fill('example.com')
  await browser.getByRole('combobox', { name: 'On-site priority' }).selectOptions('high')
  await browser.getByRole('spinbutton', { name: 'Days before showing again' }).fill('14')
  await browser.getByRole('checkbox', { name: 'Schedule display' }).click()
  await browser.getByRole('textbox', { name: 'Starts at' }).fill('2027-01-10T09:30')
  const end = browser.getByRole('textbox', { name: 'Ends at' })
  await end.fill('2027-01-09')
  await browser.getByRole('button', { name: 'Save draft' }).click()
  await expect
    .element(browser.getByRole('alert'))
    .toHaveTextContent('The form’s display schedule must end after it starts.')
  await expect.element(end).toBeInvalid()
  await end.fill('2027-01-12')
  await browser.getByRole('button', { name: 'Save draft' }).click()
  await expect
    .poll(() => saves.at(-1)?.definition)
    .toMatchObject({
      audience: 'inSegment',
      segmentId: '451',
      delaySeconds: 12,
      scrollPercent: 35,
      exitIntent: true,
      minPages: 3,
      event: 'added_to_cart',
      showPopupDirectly: true,
      urlInclude: { operator: 'startsWith', value: 'https://shop.example/' },
      urlExclude: { operator: 'wildcard', value: '*/checkout*' },
      device: 'desktop',
      visitor: 'returning',
      entryCampaign: { source: 'newsletter' },
      entryReferrer: { operator: 'contains', value: 'example.com' },
      priority: 'high',
      closeFrequencyDays: 14,
      schedule: { startsAt: '2027-01-10T09:30', endsAt: '2027-01-12' },
    })
  await expect.element(browser.getByText('On-site form draft saved')).toBeVisible()
  await screen.unmount()
  await renderWithRouter(
    <OnsiteFormEditorPage />,
    routeMount(editRoute, { workspaceId, onsiteFormId: detail.id }),
  )
  await browser.getByText('Display rules', { exact: true }).click()
  await expect.element(browser.getByRole('spinbutton', { name: 'Delay (seconds)' })).toHaveValue(12)
  await expect.element(browser.getByRole('checkbox', { name: 'Exit intent' })).toBeChecked()
  await expect
    .element(browser.getByRole('combobox', { name: 'Exclude page URLs' }))
    .toHaveValue('wildcard')
  await expect
    .element(browser.getByRole('textbox', { name: 'Starts at' }))
    .toHaveValue('2027-01-10T09:30')
  await expect.element(browser.getByRole('combobox', { name: 'Audience' })).toHaveValue('inSegment')

  await browser.getByRole('radio', { name: 'On selector click' }).click()
  await browser.getByRole('textbox', { name: 'CSS selector' }).fill('[data-open-newsletter]')
  await browser.getByRole('button', { name: 'Save draft' }).click()
  await expect
    .poll(() => saves.at(-1)?.definition)
    .toMatchObject({
      manual: true,
      clickSelector: '[data-open-newsletter]',
      minPages: 3,
      audience: 'inSegment',
      segmentId: '451',
    })
  // Pages seen is a condition, kept whatever opens the form.
  await expect.element(browser.getByRole('spinbutton', { name: 'Pages this visit' })).toHaveValue(3)
  expect(saves.at(-1)?.definition).not.toHaveProperty('delaySeconds')
  expect(saves.at(-1)?.definition).not.toHaveProperty('event')
})

test('shows the Segment version the live version pinned beside a draft and marks a newer one', async () => {
  const stored: SiteOnsiteFormDetail = {
    ...detail,
    liveSegment: { segmentId: '451', segmentVersion: 2 },
    definition: {
      segmentVersion: null,
      audience: 'inSegment',
      segmentId: '451',
      content: popup(),
    },
  }
  const saves: SiteOnsiteFormInput[] = []
  worker.use(
    getSiteOnsiteFormsGetMockHandler(() => stored),
    http.get<{ workspaceId: string; segmentId: string }>(
      getSiteSegmentsGetUrl(':workspaceId', ':segmentId'),
      () =>
        HttpResponse.json({
          id: '451',
          archivedAt: null,
          authors: [],
          condition: EMPTY_CONDITION,
          revision: 1,
          name: 'Members',
          version: 4,
          createdAt: '2026-09-01T00:00:00Z',
          updatedAt: '2026-10-01T00:00:00Z',
        }),
    ),
    http.put<{ workspaceId: string; onsiteFormId: string }, SiteOnsiteFormInput>(
      getSiteOnsiteFormsUpdateUrl(':workspaceId', ':onsiteFormId'),
      recording(saves, () => HttpResponse.json(stored)),
    ),
  )
  await renderWithRouter(
    <OnsiteFormEditorPage />,
    routeMount(editRoute, { workspaceId, onsiteFormId: detail.id }),
  )
  await browser.getByText('Display rules', { exact: true }).click()

  await expect
    .element(browser.getByText('Reads version 2 of the Segment, pinned at Publish'))
    .toBeVisible()
  await expect
    .element(browser.getByText('The Segment has a newer version, 4. Publishing adopts it.'))
    .toBeVisible()
  await browser.getByRole('spinbutton', { name: 'Delay (seconds)' }).fill('12')
  await browser.getByRole('button', { name: 'Save draft' }).click()
  await expect.poll(() => saves.at(-1)?.definition).toMatchObject({ segmentId: '451' })
  expect(saves.at(-1)?.definition).not.toHaveProperty('segmentVersion')
})

test('a Display rule switched on without its value blocks the save with its message', async () => {
  const stored: SiteOnsiteFormDetail = {
    ...detail,
    definition: { audience: 'everyone', content: popup(), segmentVersion: null },
  }
  const saves: SiteOnsiteFormInput[] = []
  worker.use(
    getSiteOnsiteFormsGetMockHandler(() => stored),
    http.put<{ workspaceId: string; onsiteFormId: string }, SiteOnsiteFormInput>(
      getSiteOnsiteFormsUpdateUrl(':workspaceId', ':onsiteFormId'),
      recording(saves, () => HttpResponse.json(stored)),
    ),
  )
  await renderWithRouter(
    <OnsiteFormEditorPage />,
    routeMount(editRoute, { workspaceId, onsiteFormId: detail.id }),
  )
  await browser.getByText('Display rules', { exact: true }).click()
  await browser.getByRole('radio', { name: 'On selector click' }).click()
  await browser.getByRole('textbox', { name: 'CSS selector' }).fill('   ')
  await browser.getByRole('combobox', { name: 'Include page URLs' }).selectOptions('startsWith')
  await browser.getByRole('checkbox', { name: 'Schedule display' }).click()
  await browser.getByRole('button', { name: 'Save draft' }).click()

  await expect
    .element(browser.getByText('Enter a CSS selector for the click trigger.'))
    .toBeVisible()
  await expect
    .element(browser.getByText('Enter a value for each selected URL or referrer rule.'))
    .toBeVisible()
  await expect
    .element(browser.getByText('Enter both a start and an end for scheduled display.').first())
    .toBeVisible()
  expect(saves).toEqual([])
})

test('adds a banner in a bar, which the editor asks for no email, button or thank-you step', async () => {
  await browser.viewport(1280, 900)
  const creates: SiteOnsiteFormCreateInput[] = []
  const saves: SiteOnsiteFormInput[] = []
  const stored: SiteOnsiteFormDetail = { ...detail, format: 'bar', purpose: 'notice' }
  worker.use(
    getSiteBrandKitGetMockHandler(UNSAVED_BRAND_KIT),
    http.get<{ workspaceId: string }>(getSiteOnsiteFormsListUrl(':workspaceId'), () =>
      HttpResponse.json(page([])),
    ),
    getSiteOnsiteFormsGetMockHandler(() => stored),
    http.post<{ workspaceId: string }, SiteOnsiteFormCreateInput>(
      getSiteOnsiteFormsCreateUrl(':workspaceId'),
      async ({ request }) => {
        const body = await request.json()
        creates.push(body)
        stored.definition = { ...body.definition, segmentVersion: null }
        return HttpResponse.json(stored)
      },
    ),
    http.put<{ workspaceId: string; onsiteFormId: string }, SiteOnsiteFormInput>(
      getSiteOnsiteFormsUpdateUrl(':workspaceId', ':onsiteFormId'),
      async ({ request }) => {
        const body = await request.json()
        saves.push(body)
        stored.definition = { ...body.definition, segmentVersion: null }
        return HttpResponse.json({ ...stored, revision: detail.revision + 1 })
      },
    ),
  )
  await renderWithRouter(<OnsiteFormsListPage />, {
    ...routeMount(listRoute, { workspaceId }),
    destinations: [
      { route: newRoute, ui: <NewOnsiteFormModal /> },
      { route: editRoute, ui: <OnsiteFormEditorPage /> },
    ],
  })
  await browser.getByRole('link', { name: 'Add on-site form' }).first().click()
  const create = browser.getByRole('dialog', { name: 'Create on-site form' })
  await create.getByRole('radio', { name: 'Banner' }).click()
  await expect.element(create.getByRole('radio', { name: 'Popup' })).not.toBeInTheDocument()
  await create.getByRole('radio', { name: 'Bar' }).click()
  await create.getByRole('textbox', { name: 'Name' }).fill('Sale')
  await expectAccessible()
  await create.getByRole('button', { name: 'Continue' }).click()

  await expect.element(browser.getByRole('heading', { name: /^Edit / })).toBeVisible()
  expect(creates[0]).toMatchObject({
    format: 'bar',
    definition: { content: { root: { props: { success: [] } } } },
  })
  await expect
    .element(browser.getByRole('radio', { name: 'Thank-you step' }))
    .not.toBeInTheDocument()
  // The canvas is a document of its own, which names its frame once it has loaded.
  const canvas = browser.frameLocator(browser.getByTitle('Form canvas'))
  await expect.element(canvas.getByText('Announcement')).toBeVisible()
  await expectAccessible()
  await selectBlock('Link button')
  await browser.getByRole('textbox', { name: 'Destination URL' }).fill('https://shop.example/sale')
  await browser.getByRole('button', { name: 'Save draft' }).click()
  await expect
    .poll(() => saves.at(-1)?.definition.content)
    .toMatchObject({
      root: {
        props: {
          capture: [{ type: 'Heading' }, { type: 'UrlButton' }],
          success: [],
        },
      },
    })
})

test('asks an embedded form for its Placement and offers it no trigger', async () => {
  await browser.viewport(1280, 900)
  const stored: SiteOnsiteFormDetail = {
    ...detail,
    format: 'embedded',
    definition: {
      segmentVersion: null,
      audience: 'everyone',
      placement: 'newsletter',
      content: popup({ heading: 'Signup' }),
    },
  }
  worker.use(getSiteOnsiteFormsGetMockHandler(() => stored))
  await renderWithRouter(
    <OnsiteFormEditorPage />,
    routeMount(editRoute, { workspaceId, onsiteFormId: detail.id }),
  )
  await expect.element(browser.getByRole('button', { name: 'Save draft' })).toBeDisabled()
  await browser.getByRole('button', { name: 'Display rules' }).click()
  await expect
    .element(browser.getByRole('textbox', { name: 'Placement name' }))
    .toHaveValue('newsletter')
  await expect
    .element(browser.getByRole('spinbutton', { name: 'Delay (seconds)' }))
    .not.toBeInTheDocument()
  await browser.getByRole('textbox', { name: 'Placement name' }).fill('')
  await browser.getByRole('button', { name: 'Save draft' }).click()
  await expect.element(browser.getByRole('textbox', { name: 'Placement name' })).toBeInvalid()
})

test('Add and the editor pass the accessibility check on a phone', async () => {
  await browser.viewport(390, 844)
  const stored: SiteOnsiteFormDetail = {
    ...detail,
    format: 'bar',
    purpose: 'notice',
    definition: {
      segmentVersion: null,
      audience: 'everyone',
      content: popup({ heading: 'Autumn sale' }),
    },
  }
  worker.use(
    getSiteBrandKitGetMockHandler(UNSAVED_BRAND_KIT),
    http.get<{ workspaceId: string }>(getSiteOnsiteFormsListUrl(':workspaceId'), () =>
      HttpResponse.json(page([])),
    ),
    getSiteOnsiteFormsGetMockHandler(() => stored),
  )
  const { screen } = await renderWithRouter(
    <NewOnsiteFormModal />,
    routeMount(newRoute, { workspaceId }),
  )
  const create = browser.getByRole('dialog', { name: 'Create on-site form' })
  await expect.element(create.getByRole('radio', { name: 'Banner' })).toBeVisible()
  await expectAccessible()
  await screen.unmount()

  await renderWithRouter(
    <OnsiteFormEditorPage />,
    routeMount(editRoute, { workspaceId, onsiteFormId: detail.id }),
  )
  const canvas = browser.frameLocator(browser.getByTitle('Form canvas'))
  await expect.element(canvas.getByText('Autumn sale')).toBeVisible()
  await expectAccessible()
})
