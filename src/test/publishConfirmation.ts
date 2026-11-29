import type { renderWithRouter } from './renderWithRouter.tsx'

type Screen = Awaited<ReturnType<typeof renderWithRouter>>['screen']

// Publish of an Automation or a Rule asks first, with the review of its draft (ADR 0132): confirm
// the open confirmation titled `title`. Its own Publish button, not the page's.
export async function confirmPublish(screen: Screen, title: string) {
  await screen.getByRole('dialog', { name: title }).getByRole('button', { name: 'Publish' }).click()
}
