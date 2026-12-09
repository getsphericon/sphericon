import { useLocalStorageState } from 'ahooks'

// The last accepted address, shared across tabs. It only controls the notice (ADR 0030).
export function useSignUpNotice() {
  return useLocalStorageState<string | undefined>('sphericon-sign-up-notice', {
    listenStorageChange: true,
  })
}
