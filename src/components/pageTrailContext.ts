import { createContext } from 'react'
import type { ReactElement } from 'react'

export interface PageTrailShell {
  // The place in the shell's header for the path to the page. Where an editor covers the header
  // there is none, and PageHeader keeps the path over its title.
  slot: HTMLElement | null
  // The first link of every path: the page the shell's other pages are under.
  home?: ReactElement | undefined
}

// What the shell gives to the path to the page (ADR 0353, ADR 0395). DashboardShell provides it; a
// page outside a shell (sign-in, a public page) has none.
export const PageTrailContext = createContext<PageTrailShell | null>(null)
