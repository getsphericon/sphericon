import type { ChannelStateChannel } from '../generated/site-orval/models.ts'

// Whether an opt-out recorded by hand on each Channel may name a source narrower than everything
// (a Topic, an Automation): only email may (ADR 0277). One entry per Channel of the contract, so a
// Channel it gains fails the type until it is decided.
export const takesNarrowSource: Record<ChannelStateChannel, boolean> = {
  email: true,
  sms: false,
  telegram: false,
  whatsapp: false,
}

// Whether an opt-out of broadcasts is kept on each Channel: on email and Telegram; on SMS a person
// stops everything.
export const keepsBroadcasts: Record<ChannelStateChannel, boolean> = {
  email: true,
  sms: false,
  telegram: true,
  whatsapp: false,
}
