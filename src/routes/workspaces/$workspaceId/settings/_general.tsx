import { createFileRoute } from '@tanstack/react-router'

// The general settings page, as the layout its dialogs are drawn over (ADR 0348).
export const Route = createFileRoute('/workspaces/$workspaceId/settings/_general')({})
