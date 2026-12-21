import { useLocalStorage } from '@mantine/hooks'

// The last accepted address, shared across tabs. It only controls the notice (ADR 0030).
// Mantine's setter does not remove the key on `undefined`: a caller that clears it uses `remove`.
export function useSignUpNotice() {
  return useLocalStorage<string | undefined>({
    key: 'sphericon-sign-up-notice',
    defaultValue: undefined,
    getInitialValueInEffect: false,
  })
}
