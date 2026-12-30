# A send step is on one Channel, and a skip moves on

The Automation step is the one surface where every Channel meets (the map issue, getsphericon/sphericon#916). An
Automation version held one email Integration for all its steps, its send step was an email, and a Suppression
or a hard bounce ended the Enrollment: with one Channel, a run that kept walking past skipped emails would send
nothing.

## Decisions

- **The step's kind fixes its Channel.** There is one send step per Channel (email, SMS, WhatsApp, Telegram, web
  push, mobile push), each with its Channel's Message content (ADR 0078). Every product in the multichannel
  research does the same; which Channel a Contact gets is a choice of path
  ([[0124-an-automation-chooses-a-path-by-condition-by-weight-or-by-an-awaited-event]]).
- **The Integration is the step's, not the version's.** Each send step names its Integration, or takes its
  Channel's default. A hold on an Integration (ADR 0079) stops only the Enrollments waiting at a step that sends
  through it.
- **A skipped send moves on.** When a send step's message is Skipped — no Destination on the Channel, an
  opt-out, a Suppression — the Enrollment goes on to the next step and the skip is recorded and reported. An
  opt-out counts whatever it is of (the Automation, its Topic, all marketing on the Channel) and whether it came
  before the Enrollment or during it. A STOP on SMS is an opt-out from SMS (ADR 0077), so the sequence's emails
  continue.
- **An Enrollment ends on an opt-out only when the author asks for it**, by an exit Event that matches it. One
  opt-out ends it by itself: the link in a Telegram message of the Automation that leaves that Automation.
- **Publish checks every send step.** Publish is refused while any send step's route cannot send,
  per its Channel and Integration, or while a WhatsApp step's template is not approved; a later
  pause holds that step (ADR 0079).
- **Channel events trigger as any Event.** `telegram.bound`, `web_push.bound`, `sms.received` and
  the other System events of ADR 0254 serve as a Trigger, an exit event or a goal event with no
  change.

## Considered options

- **A Suppression or a hard bounce ends the Enrollment.** We did this and dropped it: it would end an
  email-then-SMS sequence for every Contact with no phone.
- **An opt-out of the Automation or its Topic ends the Enrollment.** We did this and dropped it: an opt-out of
  all marketing did not, so an author could not rely on one meaning, and it stopped the steps on other Channels
  too.

## Consequences

- An Enrollment can walk a sequence whose every message was skipped; the Automation report shows
  the skips instead of the Enrollment ending early.
