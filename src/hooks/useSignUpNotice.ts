import { useLocalStorageState } from 'ahooks'

interface SignUpNotice {
  email: string
  sentAt: number
}

// The last accepted submission, shared across tabs. It only controls the notice (ADR 0030).
export function useSignUpNotice() {
  return useLocalStorageState<SignUpNotice | undefined>('sphericon-sign-up-notice', {
    listenStorageChange: true,
  })
}
