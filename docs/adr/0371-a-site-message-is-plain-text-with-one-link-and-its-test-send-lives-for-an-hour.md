---
status: accepted
build: [3822, 3827, 3832, 3841]
---

# A Site message is plain text with one link, and its Test send lives for an hour

Amends [[0256-a-test-send-and-the-preview-show-the-real-mail]] (a Test send on `site` is stored and goes to a
Contact), [[0320-a-site-message-is-one-outbound-message-with-a-display-and-an-inbox-item]] (the link and the button
are one address), [[0322-a-site-message-keeps-one-state-for-every-device-and-ends-for-good]] (when a Test send ends)
and [[0369-a-site-reads-the-inbox-through-one-subscription-of-the-browser-sdk]] (an item's text and its link).

## Context

One set of fields feeds a Display the SDK draws and an Inbox item the site draws as plain text (ADRs 0320, 0369).
What the author may write in them, what is sent when a value is missing, and what a test on the real site leaves
behind is decided in getsphericon/sphericon#3048.

Products split on each. On-page text goes from plain blocks to HTML, and no product read documents one field that is
formatted on the page and plain in the inbox. A missing value renders empty in Braze, OneSignal, Knock and Courier,
and stops the message in Customer.io and SuprSend. A test is an ordinary message in Knock, Novu and SuprSend, while a
Braze card's ends in about five minutes. Where they split, this takes the simpler choice.

## Decisions

### Content

- **The text is plain in both Presentations.** Line breaks are kept; there is no bold, no link inside the text and no
  HTML. How a Display looks is its style's.
- **One link, whose button is a label.** A message has at most one address. With a label it is a button; without one
  the whole message is the link. A message with no address is only read.
- **Liquid works in what the person reads and follows**: the title, the text, the label, the image's alternative text,
  and the addresses of the link and the image. It does not in the Placement, the Page rules, the On-site priority or
  the Expiry, which are the same for everyone.
- **An image is an Image of the Workspace's library or any `https` address**, as in an email.
- **No Template.** The message is written in its Broadcast or Automation step, as on every Channel but email (ADR 0078).

### Before the send

- **Schedule and Publish refuse** a message with no title, with no Presentation, with an `embedded` Display that names
  no Placement, with a label and no address, or with an address that is malformed as written. A draft saves with any of
  them. The text, the image and the link are optional.
- **An image with no alternative text is a warning**, never a refusal. Without one the image is given to a screen
  reader as decoration; the title, which every message has, names the link.

### At the send

- **A missing value renders empty and the message is sent**, as on every Channel. The author writes a `default` and
  sees a gap in the Preview.
- **A title that renders empty, or a template that does not render, fails that one message**, as an SMS text that
  renders empty does.
- **An address that renders empty or is not allowed is left out**: the message is sent without its link and button, or
  without its image.

### A Test send

- **It goes to one Contact the author picks, as a real message**: rendered with that Contact's own data, in the
  Presentations the Broadcast has, on whatever site and device the Contact is signed in.
- **It ends an hour after it was sent**, whatever Expiry the Broadcast has, and its content is deleted as any other's
  (ADR 0366).
- **On the site it is no exception.** Tracker consent, the Page rules, the triggers and the On-site priority apply, a
  close, a removal and an End event work, and it counts among the Inbox's unread. A message of a higher priority can
  keep it off the page, as it would the real one.
- **It counts nowhere.** It makes no Event, so it starts nothing, and it is in no report, no history of the Contact and
  no Frequency cap. Its link opens the real address. Its opt-out link records nothing, and the page says it was a test.
  It skips Send-eligibility, as every Test send does.

## Considered options

- **Formatting in the Display, dropped in the Inbox item.** The two would say the same thing differently, and a link
  inside the text would vanish from one of them.
- **Two buttons with an address each**, as Braze and Novu have. Neither a cart offer nor an announcement needed the
  second.
- **Do not send when a value is missing**, as Customer.io does. `site` would be the one Channel with that rule.
- **Fail a message whose link renders empty.** An announcement still says what it has to without its link.
- **Require alternative text.** No product found does, and a decorative image has none.
- **A Test send as an ordinary message**, kept until its Expiry and counted. A test would sit in a person's Inbox for a
  month and in the Broadcast's figures for good.
- **Five minutes.** Too short to look at it on a laptop and then on a phone.
- **A Test send that ignores the priority and the Page rules.** The author would see it where the real one never shows.

## Consequences

- A Test send is the one on any Channel that is stored: it is marked as a test, and every report, count and history
  leaves it out.
- A Contact picked by mistake sees the test on the real site for up to an hour.
- To test, the author needs a Contact of their own and a sign-in on the site as that Contact.
- A Contact with no value for a merge tag in the address gets the message without its link, and nothing tells the
  author at the send.
