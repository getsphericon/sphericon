import { createFileRoute } from '@tanstack/react-router'

import { getSiteLegalDocumentsGetQueryOptions } from '../generated/site-orval/site-legal-documents/site-legal-documents.ts'
import { i18n } from '../i18n.ts'
import { pageHead } from '../utils/pageHead.ts'
import { preload } from '../utils/preload.ts'

// The public page of a Sign-up item's Legal document (ADR 0062): no sign-in.
export const Route = createFileRoute('/legal/$key')({
  // Fetched while the link is hovered; a failure is left to the page, which shows it inline. An
  // unknown key is an answer, not a fault, so it is not retried, as on the page.
  loader: async ({ context, params }) => {
    await preload(context.queryClient, {
      ...getSiteLegalDocumentsGetQueryOptions(params.key),
      retry: false,
    })
  },
  head: (context) =>
    pageHead(
      context,
      i18n.t(($) => $.pageTitles.legal),
    ),
})
