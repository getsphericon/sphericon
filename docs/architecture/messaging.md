# Outbound calls and email rendering

[Architecture](../architecture.md) → Outbound calls and email rendering

The Instance selects embedded or gRPC execution for each Provider. When the local executor
has no free slot, the worker defers the send before handing it off. This consumes no provider
quota and says nothing about the provider's rate limit. After handoff, an ambiguous result
cannot safely trigger a second send through another executor.

Email via `internal/infra/messaging`
(per-workspace providers: smtp/ses). Both providers send the bytes of
`messaging.BuildSignedMessage`: wneessen/go-mail builds the MIME message unsigned, and
emersion/go-msgauth DKIM-signs its bytes with the key the Outbound send obtained from
`sendingdomains` for its effective From
(ADR 0010), relaxed header and body canonicalization, the one-click headers in the signed set
on marketing mail (ADR 0012). The selected Workspace executor sends those bytes through the shared SMTP or SES adapter.
Plain SMTP supplies no delivery, bounce or complaint feedback. SES sends raw MIME through SES v2
and reads quota, configuration sets, domain identity settings and verified feedback through the
same executor. An SES Connection holds the authorization shared by its sending integrations.
The Instance marks its own mail unsigned and uses the embedded adapter for SMTP and SES. The Test inbox captures messages locally.

## Retry decisions

**Retries of an outbound call**: whether a failed call to a third party waits, retries or gives up
is decided once, by `httpcall.Policy.Decide` (ADR 0039), from the send error, the attempt
(`jobrun.Attempt`) and the clock. A 429 waits for its `Retry-After` without spending an
attempt until the retry horizon has passed. A 503 spends its attempt as any failure, whatever its `Retry-After` says. An HTTP step and a Rule's HTTP Action are one-off
calls (`httpcall.OneOff`): they retry only what another attempt can fix. A Webhook delivery is a
subscription (`httpcall.Subscription`): it retries any failure until its attempts run out. Each
caller keeps only its own side effects: the failure it records, and the snooze, cancellation or
retry its job turns the decision into.

A job makes such a call through `httpcall.Receivers.Call` (ADR 0416), the one gate of a replica. It holds
back the calls to a receiver that asked for a pause, with a 429 or a 503 with `Retry-After`
(`webhook.PauseAsked`, ADR 0418), and those beyond half of the queue's workers, and returns
an `httpcall.HeldError` for a call it did not make, which `Policy.Decide` turns into a wait. A caller
records nothing for it, unless the call is given up at the retry horizon: then it records the refusal.

A Webhook delivery's wait is a state of its row (`wait_state`, ADR 0418), moved by the one table in
`webhookendpoints/waiting.go`: `waiting` from `Subscriptions.Keep`, which queues its job in the same transaction,
`parked` when its job finds the endpoint disabled, and null once it had its turn or was given up. What
ends a pause, an enable or a new URL, queues `webhookendpoints.RequeueArgs`: its job takes the sleeping jobs back from
the queue, parks their deliveries and gives all that is parked a job again, the oldest first (`requeue.go`). The retry
horizon of a delivery runs from when it was kept, not from when its job was queued.

## Automation HTTP Steps

**Automation HTTP Steps**: `automations.StepExecution.ExecuteHTTP` (`internal/domain/orchestration/automations`) selects the Enrollment's pinned Step,
checks its lifecycle and position, opens and renders its stored call, and executes it through
the protected HTTP adapter under the Enrollment's exit fence. Success advances and queues the
next Step in one transaction; final failure records the Enrollment's failure. The one-off
call's decision becomes mutually exclusive retry, cancellation or wait decisions (a call given up
on its last attempt is a final retry, which the queue ends as exhausted; any other give-up
cancels); the River worker only establishes Workspace scope and translates those decisions. A rate-limit
wait spends no ordinary attempt. The stable external request identity is preserved, but a call
accepted before a failed advancement may be repeated. A failure of ours around the call (a stored
secret that does not open, a failed write) is retried, and on the last attempt ends the Enrollment too.

## Rule HTTP Actions

**Rule HTTP Actions**: `rules.Module.ExecuteHTTP` selects the pending Action of a Firing,
opens its secrets, renders its Contact and Event, executes the protected call and records the
result. The module holds the protected HTTP adapter and the Instance clock from `rules.New`, as
the Step execution does from `automations.NewStepExecution`; each call receives only ordinary attempt data
(`jobrun.Attempt`) and returns a retry or wait decision without River types. The River
worker scopes to the Workspace its args name and translates that decision. A final
failure belongs to the Action's result; it does not cancel the Firing's other Actions or adopt
Enrollment lifecycle rules. The call retains its stable request identity and existing delivery
guarantees: a request accepted before a failed result write may be repeated.

## Broadcast send jobs

**Broadcast send jobs** (ADR 0107, ADR 0111): `broadcasts.Delivery.RunQueued` runs a plan job
and `DeliverRecipient` one attempt at a recipient's job (`broadcasts.Attempt`, the number and
the limit). The module decides what the run comes to, as a `broadcasts.Outcome` without River
types: a job superseded by a reschedule or stale (unscheduled, sent, failed or cancelled meanwhile) is done,
a hold, a Deferral or a live claim waits the time it asks for, any other failure spends an
attempt, and on the last attempt a failed recipient is given up so the Broadcast settles. The
River workers scope to the Workspace their args name, hand over the attempt and turn the outcome
into a snooze or an error; the synchronous adapter runs every send as its last attempt.

The queue holds jobs for a few Recipients of each sending account (the Connection, else the
Integration), not for the whole audience ([ADR 0398](../adr/0398-the-queue-holds-a-few-recipient-jobs-of-each-sending-account.md)).
The rest wait in the **backlog**, their Recipient rows: `queue_at` says a Recipient has no job and
from when it may have one. An account has four **places**, or half a second of its Provider limit, at
most 50 (ADR 0409). A job that ends fills the free places, and a periodic job does
every 10 seconds. The rule of which job holds a place and whose turn it is is
`internal/domain/orchestration/stateless/places`; the account, its lock, the count of its jobs and what
its calls carry are `internal/domain/orchestration/sendingplaces`.

The sends of Automations have places of their own by the same rule
([ADR 0419](../adr/0419-an-automations-sends-wait-on-their-enrollments-and-the-queue-holds-a-few-of-each-account.md)).
Their backlog is the Enrollment rows: the write that moves an Enrollment onto a Step that sends sets its
`queue_at`, and a fill queues the longest waiting of the account (`automations`, `backlog.go`). Every
other Step has its job at once.

What a failed send means for its job is one decision, `outboundmessages.Module.AfterFailure`, which a
Broadcast's recipient (with its own holds and Deferrals), a confirmation email and a Preference page
link (both through `outboundmessages.SendQueued`) and the Step of an Automation
(`automations.StepExecution.RunQueued`) share. A give-up that meets a live claim waits out
the lease, on the last attempt too. One that fails spends the attempt like any other error, after a
refusal too, so only a failure on the last attempt leaves its message pending. An attempt a shutdown
interrupts is no failure and runs again.

A Step of any kind given up ends its Enrollment `failed`, since no other job stands behind it. A send
Step gives its message up first, and an Enrollment whose message was handed to the provider moves on
(ADR 0245). An Enrollment that ends between two attempts leaves its message to the next one, which
sends nothing and gives the message up. So does every send job whose Contact was erased between two
attempts (ADR 0021).

A Cancel (ADR 0150) stops what has not started: a recipient of a cancelled Broadcast with no
Outbound message gets none, from the plan or from a send job, and on no attempt is it given up as
failed. The job asks at the claim too: the Request carries `Stopped`, which Outbound send asks once
its new claim is written, so a claim that raced the move is withdrawn (`outboundmessages.Withdrawn`,
the row deleted) and one written before it goes out; a failure recorded for a recipient asks the
same (`outboundmessages.Failure.Stopped`), a claim left behind after the move by an attempt that died
is withdrawn instead of taken over, and a plan asks once its rows are written, scheduling none. The figures derive the rest: a cancelled
Broadcast's recipients without a message are `cancelled`, and no row is written for them.

## Email rendering

A message on email is written in BlockNote (`@blocknote/*`, pinned exactly) as a document of Email
blocks, BlockNote's `Block[]`, stored with the message's style and preview text (ADR 0218).
`libs/email-editor/emailblocksrender` checks a document and a style against the JSON Schemas of the Email
blocks, the ones `email_schema` gives an agent, with `santhosh-tekuri/jsonschema` (`Check`, every
violation under its path with its reason in words, nothing repaired; the Brand kit holds its
message fields to the style's schema with `CheckStyle`) and renders them to email HTML in Go,
with no JavaScript runtime (`Render`): a 600 px table layout, every style inline, light only, the
preview text as the hidden preheader, Liquid left for the send. `emailrender.Build` is the one
save entry of Templates, Broadcasts, Automation steps and the Preview: it renders the body in the
request that saves, and the send path never renders a document. The golden document
(`libs/email-editor/emailblocksrender/testdata/golden.json`) holds every Email block and style; a change of
the render fails its golden HTML, which `mise run test -- ./libs/email-editor/emailblocksrender -update`
rewrites after the new render is read in a browser.

## Tracker bundle

The tracker snippet (`/t.js`) is the `@sphericon/analytics` IIFE bundle, built and embedded:
`mise run build:tracker` copies `packages/analytics/dist/t.js`, with `display.js` and `solver.js`, into
`internal/server/assets/`. The copies are committed, and `mise run check:tracker` fails when they are stale.

## Gmail Feedback-ID

The Provider declares how to handle Feedback-ID in the email use schema
(`x-feedback-id`, ADR 0130). With `header` the app signs its own header on Workspace
mail sent through a verified Sending domain. The System sender has no Workspace
signing key. Its relay must DKIM-sign Notices and Test sends routed through it
and include `Feedback-ID` in the signature's `h=` list when present. With
`inputs` the app supplies `feedbackIdA` and, for Workspace mail, `feedbackIdB`
in the request settings. Any other declaration or none leaves the header to the relay.
The opaque identifiers are scoped to the Instance signing secret. Rotation starts
new identifiers for Gmail's counts.

Live acceptance is pending for every SMTP relay and for SES. Before relying on
the figures, check one delivered message per Provider for a single header, the
expected identifiers and a valid DKIM signature that covers it.
