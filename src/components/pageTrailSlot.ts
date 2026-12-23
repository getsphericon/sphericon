import { createContext } from 'react'

// The place in the shell's header for the path to the page (ADR 0353). DashboardShell gives it;
// where there is none, or an editor covers the header, PageHeader keeps the path over its title.
export const PageTrailSlot = createContext<HTMLElement | null>(null)
