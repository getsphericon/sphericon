import { createFileRoute } from '@tanstack/react-router'

// Needs attention: what in the Workspace needs a member's action now, a page of its own (ADR 0209).
export const Route = createFileRoute('/workspaces/$workspaceId/attention')()
