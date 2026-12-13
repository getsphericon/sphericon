import { lazy, Suspense } from 'react'
import type { ComponentProps } from 'react'

import { BlockSkeleton } from '../Skeletons.tsx'

// The text editor's code is its own chunk: it loads when a Telegram message is first edited.
const TelegramTextEditor = lazy(async () =>
  import('../TelegramTextEditor.tsx').then((m) => ({ default: m.TelegramTextEditor })),
)

// TelegramTextLoader is TelegramTextEditor loaded with its chunk, a skeleton in its place until
// then. It is a file of its own so the content fields (TelegramContentEditor), a field group and
// no component, do not declare a component beside it.
export function TelegramTextLoader(props: ComponentProps<typeof TelegramTextEditor>) {
  return (
    <Suspense fallback={<BlockSkeleton />}>
      <TelegramTextEditor {...props} />
    </Suspense>
  )
}
