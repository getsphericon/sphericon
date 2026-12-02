// A gate a mocked handler holds its requests at: the test learns when the first one arrived, acts
// while it is pending, then releases it. Once released, the gate holds nothing.
export function requestGate() {
  const received = Promise.withResolvers<undefined>()
  const release = Promise.withResolvers<undefined>()
  return {
    received: received.promise,
    release: () => {
      release.resolve(undefined)
    },
    // Awaited by the handler before it answers.
    hold: async () => {
      received.resolve(undefined)
      await release.promise
    },
  }
}
