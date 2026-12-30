# One Integration per Channel, and Destinations bound to their Integration

sphericon was made for email. Adding SMS, WhatsApp, Telegram, web push and mobile push showed two things the
email model never had to face: one provider account may serve several channels (Twilio, Bird and Vonage send SMS
and WhatsApp), and on most new channels an address only works through the connection that obtained it. The
research behind this was done for the map issue (getsphericon/sphericon#916).

## Decisions

- **Seven Channels:** `email`, `sms`, `whatsapp`, `telegram`, `web_push`, `mobile_push`, `site`. WhatsApp is
  its own Channel although its Destination is usually a phone number: its consent, its content (a
  template approved by Meta) and its address (a business-scoped user id may stand in for the
  number) all differ from SMS. Web push and mobile push are separate: a browser subscription and a
  user of an app are different addresses with different credentials. `site` shows a message on the
  customer's own site: its Destination is the Contact itself, sent through one Built-in provider
  Integration per Workspace ([[0320-a-site-message-is-one-outbound-message-with-a-display-and-an-inbox-item]]).
- **An Integration serves exactly one Channel.** A provider account used for SMS and WhatsApp is two
  Integrations, through one Connection that holds its credentials
  ([[0292-a-connection-can-serve-several-sending-integrations]]). The default per (Workspace, Channel), the Send
  route and the Ingest hook stay one per Integration; the Provider limit is the Connection's
  ([[0327-a-connection-owns-its-accounts-standing-and-its-provider-limit]]). A multi-channel Integration would
  split each of them inside one row.
- **A Destination may be bound to its Integration.** A Telegram chat is reachable only by the bot
  the person wrote to, a WhatsApp business-scoped user id only within one business portfolio, a web
  push subscription only with the key it was made for, a mobile push user only in one app. Such a
  Destination is reached through the Integration it was obtained through and no other; the
  Workspace's default Integration on such a Channel decides only where new Destinations are obtained.
  An email address and a phone number on SMS stay unbound.
- **Web push is a built-in provider.** There is no third party: the push services belong to the
  browsers and sphericon signs with a VAPID key pair it generates for the Integration. Replacing that
  key loses every subscription made with it.
- **Mobile push goes through an external push service** (OneSignal, Pusher Beams, WonderPush and the
  like), addressed by the Contact's `subject_id`, which the customer's app passes to the service's
  SDK as its external user id. sphericon stores no device token and ships no SDK; a Contact with no
  `subject_id` is skipped on the Channel. Sending to APNs or FCM directly is rejected for now: it
  makes sphericon the device registry, and its delivered and opened signals exist only if the app
  reports them back.
- **Both sides of a provider are a Go adapter** (ADR 0254, ADR 0293): how it is sent through, and how its
  callbacks become a closed set of facts. A declarative description of either is not built.
- **Prefer what an external service already does.** Where a provider or service already does a job
  (delivery, device registration, template review, retries), sphericon integrates with it rather
  than repeating it. Send-eligibility is the exception: providers block a STOP only per sender, some
  not at all, and the law puts the proof of consent on the sender, so consent and
  opt-outs stay sphericon's.

## Consequences

- A switch of the default Integration on a bound Channel does not move existing Destinations; a
  Workspace that replaces its Telegram bot or its VAPID key starts that audience over.
- Mobile push reaches only Contacts the customer's app has logged in to the push service with the
  same `subject_id`; delivered and opened depend on what that service reports.
- A provider the app does not ship implements the adapter interface or serves it over gRPC (ADR 0293).
