# Receiving Email Replies

The app receives no email. A reply goes to the `Reply-To` of the message, the Sending domain's default or the one a
Transactional request names, and so to the team's own mailbox. There is no forwarding of replies, no reply Event, no
Automation that ends on a reply, no `mailto:` in `List-Unsubscribe` and no feedback loop report read from mail.

## Why this is out of scope

- **The team already gets its replies**, in the mailbox where it answers them.
- **Large marketing platforms do the same.** Braze does not accept inbound email, and nothing in the documentation of
  Klaviyo, Customer.io, Iterable or Loops was found that receives a reply to a marketing email. Stopping on a reply belongs
  to sales outreach tools, which read the sender's own mailbox.
- **It asks much of the customer**: a subdomain with an MX record at one provider, an inbound route there and a confirmed
  mailbox to forward to.
- **Part of it would not work well.** RFC 3834 tells auto-responders not to answer to `Reply-To`, so many out-of-office
  answers would never arrive. Amazon SES bounces a message over 150 KB on its SNS action.
- **`mailto:` is optional.** RFC 8058 requires the https address, which every marketing email carries.
- **Complaints come through the provider.** Amazon SES and SendGrid document that they take part in feedback loops and pass
  the complaints on. Whether Mailgun and Postmark get Yahoo's reports for a domain the app signs was not confirmed, and
  plain SMTP passes none.

Revisit when customers ask for an Automation that stops on a reply. Start then from the reply alone, without `mailto:` and
feedback loops.

## Prior requests

- #4447: "Spec: email replies arrive through the provider's inbound route (ADR 0131)"
