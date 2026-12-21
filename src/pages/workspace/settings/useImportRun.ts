import { useMutation } from '@tanstack/react-query'
import { useEffect, useRef, useState } from 'react'

interface PageProgress {
  complete: boolean
  failed: boolean
}

export function useImportRun<Input, Progress extends PageProgress>(
  readPage: (input: Input, first: boolean, signal: AbortSignal) => Promise<Progress>,
  onError: (error: Error) => void,
) {
  const request = useRef<AbortController>(null)
  const [latest, setLatest] = useState<Progress>()
  useEffect(() => () => request.current?.abort(), [])

  const run = useMutation({
    mutationFn: async (input: Input) => {
      const controller = new AbortController()
      request.current = controller
      setLatest(undefined)
      try {
        let first = true
        while (!controller.signal.aborted) {
          // oxlint-disable-next-line eslint/no-await-in-loop -- Each page advances the saved checkpoint.
          const page = await readPage(input, first, controller.signal)
          setLatest(page)
          if (page.complete || page.failed) {
            return page
          }
          first = false
        }
      } catch (error) {
        if (!controller.signal.aborted) {
          throw error
        }
      }
      return undefined
    },
    onError,
  })
  return {
    ...run,
    progress: run.isPending ? latest : undefined,
    pause: () => request.current?.abort(),
  }
}
