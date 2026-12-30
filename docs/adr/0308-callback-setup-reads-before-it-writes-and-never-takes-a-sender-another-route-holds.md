---
build: [3122, 3138, 3139, 3140, 3141, 3142, 3143, 3180, 3152, 3181]
---

# Callback setup reads before it writes and never takes a sender another route holds

> Builds on [[0292-a-connection-can-serve-several-sending-integrations]] (exclusive resources).

## Context

An SMS sender reports delivery and receives replies, STOP among them, only once the Provider posts its
callbacks to the Integration's Ingest hook. Some Provider APIs let the app set that address on the
sender; others take it only in their own console. The app knew one Provider by its id and called it,
read its numbers with a client of its own to recover a lost reply, and exposed a repair route named
after it. Every other Provider got the manual path, whatever its API allowed.

None of the products we compare with sets the address through the Provider's API: they show a URL to
paste, or pass a status URL on each message and take no replies. Doing it for the user is worth keeping;
doing it for one Provider in the core is not.

## Decisions

- **An unconfirmed change at the Provider is checked before it is made again**, on every Channel. When the answer to
  a change is lost, the app cannot tell whether it was made, and repeating it blind can discard incoming updates.
  Where the Provider lets the app read the result, the server reads it by itself, and a confirmed change lets setup
  go on. Where it does not, the change stays unconfirmed, and the saved account offers an explicit repair. Nothing
  makes the change again by itself, and no time that passes resolves an unknown result.
- **The adapter declares Callback setup.** `CAPABILITY_SMS_CALLBACK_SETUP` in its manifest says it can
  both point a sender's callbacks at a URL (`ConfigureSMSCallback`) and read where they point
  (`ReadSMSCallback`). The integrations registry refuses an adapter that declares one without
  implementing both. The app decides by the capability, never by a Provider id.
- **A read is what the Provider has, not a verdict.** It returns the address set where
  `ConfigureSMSCallback` sets it and whether something else holds the sender's route (an application,
  a service above the number, a fallback address). `UNSUPPORTED` from an adapter that declares the
  capability means this sender has no callback to set, as an alphanumeric sender ID has none: the sender
  connects with no Callback setup. The app judges ours, free or held.
- **Read before writing again.** After a lost reply the app reads. Its own address confirms the change;
  anything else, or a failed read, leaves the setup unconfirmed, which is stored as `manual`.
  Repeating the write blind could take a sender that changed hands meanwhile.
- **Repair takes only a free sender.** The explicit repair applies the address when the read shows no
  address and nothing holding the route. A sender pointed elsewhere stays as it is, whoever pointed it:
  the user frees it at the Provider, or pastes the hook URL. The repair records what it finds, changed or
  not: its own address already set makes the sender `registered`. One repair operation serves every sender
  setup, SMS and Telegram alike; the domain picks the path by the sender's Channel.
- **The hook key of a setup attempt is derived, so a retry can recognise it.** HKDF over the attempt's
  seed, the Provider id, the values of the account schema's `x-identity` fields (ADR 0307) and the
  sender. A Connection's identity never changes (ADR 0292), so the key stays bound to one account and one
  sender without the app naming either field.
- **A sender's Callback setup is one of three states**: `registered` (the app set the address),
  `manual` (the app has not confirmed that it set it, because the adapter cannot, the Provider would not
  let it or did not answer: the hook URL is shown to paste)
  and `none` (the sender has no callback). It replaces a boolean that could not tell the last two apart.
- **A new hook key moves the address first.** Regenerating the key points every registered sender at the
  new URL before the key changes; a refusal keeps the old key. No intent is recorded: the key is new and
  random, and the user can regenerate again.
- **Only what says the sender cannot send refuses its save**: credentials the Provider does not accept,
  or a sender the account does not have. Any other refusal of the address leaves the sender `manual`. A
  Provider with no place to paste a URL refuses the save, since nobody could finish the setup by hand.
- **Refusals speak of the Provider by its display name**, from the manifest. What a field of one
  Provider means belongs to its documentation page, not to the core's messages.

## Considered options

- **Compare-and-set inside `ConfigureSMSCallback`** (set only when free or already ours). It moves the
  rule about other people's routes into every adapter, and a lost reply still needs a read without a
  write.
- **A manifest field with the events and scope a registration covers.** What a registration covers
  differs by sender within one Provider, and delivery reports already travel with each message; scope
  waits for the first Provider that registers account-wide (Bird, Infobip).
- **Overwriting on repair.** It would take a number another system answers, and the user would learn it
  from the replies that stopped arriving there.
