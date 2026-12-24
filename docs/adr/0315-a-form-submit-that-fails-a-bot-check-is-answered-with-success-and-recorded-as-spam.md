---
status: accepted
build: [3270, 3271, 3272]
---

# A Form submit that fails a bot check is answered with success and recorded as spam

Amends ADRs 0088 and 0095. Proof-of-work (ADR 0088) makes each submit cost a bot time but does not
stop one: a victim's address typed into public forms many times slows the bot, not the mail that
address receives. Spamhaus asks for a honeypot beside a captcha, M3AAWG's sender practices for a
minimum fill time and for watching one address across forms, and open source senders answer a caught
bot with a fake success.

## Decisions

- **A honeypot and a minimum fill time.** Every form carries a field a person never sees, and the
  server refuses a submit sent sooner after the form was shown than a person can fill it. The
  threshold is set by the implementation and checked against real fillings.
- **A caught submit gets the success step and records nothing else.** No Contact, no Event, no Rule
  and no Confirmation; a bot learns nothing to tune against. Its answers are checked first, as anyone's:
  an address that is refused or questioned gets that answer, caught or not, and counts nothing. The daily
  rollup of ADR 0095 counts a caught submit as `spam`, so an author sees the pressure on a form.
- **The Confirmation cap per address also holds across the Instance.** Beside the cap per Workspace,
  one address receives a bounded number of Confirmations a day from every Workspace of the Instance
  together (of the requests the next bullet names), so many Workspaces cannot be used to bomb one person. The number is the implementation's,
  above one Workspace's cap.
- **That cap holds the requests anyone can make for an address:** a Form submit, the request of a
  Member, the API or MCP, and one made from a Preference page link the external API made (ADR 0278).
  A request made with a signed link from a message of the Workspace, from the page of an
  expired confirmation link or from a Preference page (its fresh link, on email and Telegram, and its
  return from _everything_), is held to the Workspace's cap alone and neither reads nor takes the
  Instance's: the link came with the person's own mail, and other Workspaces must not be able to
  spend what the person asks for with it. The protection is partial on purpose. Forms and several
  Workspaces can still spend the cap, so a new subscription elsewhere can wait a day, and whoever
  holds signed links of many Workspaces for one Destination gets each Workspace's cap from each.
- **No manual block list** by IP or device: the limits above and ADR 0088's collect limits cover it,
  and a shared office address would block a whole network.
