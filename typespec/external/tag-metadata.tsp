// The sections of the /api reference: the one place that orders the tags and says what each holds.
// A tag an operation names and this list lacks reaches the document without a description, which
// `mise run check:openapi` refuses (`tag-description`, vacuum.external.yaml). main.tsp applies the
// list with `@tagMetadata`: an `@@tagMetadata` here would run once for every file that declares the
// namespace, and fail (microsoft/typespec#12920).
namespace Sphericon;

const referenceTags = #[
  #{
    name: "Organization People",
    description: "The people of an Organization, with an Organization token: list them, invite them into its Workspaces, change their Role below owner and deactivate them everywhere.",
  },
  #{
    name: "Organization Workspaces",
    description: "The Workspaces of an Organization, with an Organization token: list them, create one with its first API token and rename one. It reads none of their data.",
  },
  #{
    name: "Contacts",
    description: "The people of a Workspace, each one record, known or still anonymous. Create, update and batch-write them, and answer a person's request for a copy or an erasure of their data.",
  },
  #{
    name: "Tags",
    description: "Labels on Contacts. A Contact has a Tag or does not; a Tag holds no value. It is created the first time it is applied.",
  },
  #{
    name: "Custom fields",
    description: "The typed attributes a Workspace keeps on its Contacts beyond the core ones. A field is created when a write first names it; here you list, rename and retype them.",
  },
  #{
    name: "Segments",
    description: "Named, reusable Conditions that say which Contacts match. Nobody is added to a Segment by hand: who is in it follows the data. A change of the Condition adds a version.",
  },
  #{
    name: "Consent",
    description: "What a person allowed at an address: Confirmations, Unsubscribes, Suppressions and Engagement tracking consents. Record what you collected yourself, and look an address up before you send.",
  },
  #{
    name: "Telegram",
    description: "Start links that bind a Contact to the Telegram chat that opens them.",
  },
  #{
    name: "WhatsApp",
    description: "Start links by which a person opts in on WhatsApp and gives their number to a Contact.",
  },
  #{
    name: "Events",
    description: "What people do, recorded as it happens: an action, a time and properties. Events start Automations, fire Rules and are tested by Segments.",
  },
  #{
    name: "Rules",
    description: "Immediate reactions to an Event: when its Condition holds, the Rule's Actions run at once and in order. A Rule sends no message to a Contact; an Automation does.",
  },
  #{
    name: "Automations",
    description: "Sequences of steps a Contact walks after an Event or on a date. An edit changes the draft, and publishing makes it live.",
  },
  #{
    name: "Enrollments",
    description: "The passage of one Contact through an Automation, from entry to outcome, with its timeline.",
  },
  #{
    name: "Broadcasts",
    description: "One-time sends to an audience on one Channel: email, SMS, Telegram or WhatsApp. Write a draft, choose its Segment, review it, then schedule it.",
  },
  #{
    name: "Broadcast series",
    description: "Recurring Broadcasts made from a feed: at each occurrence of its schedule a series sends the feed's new items as an ordinary Broadcast. Each series sends on one Channel, at that Channel's address.",
  },
  #{
    name: "Topics",
    description: "The subjects of marketing a person can leave as a whole, such as \"Promotions\". Leaving one stops every Automation and Broadcast that belongs to it.",
  },
  #{
    name: "Ad spend",
    description: "What was spent on ads, by campaign and day. A row sent again for the same account, campaign and day replaces the one before.",
  },
  #{
    name: "Workspace Results",
    description: "The Workspace's Results list: up to 20 names, each over the Events it counts, in the order they matter. Reports credit each such Event to the message of the person's last click.",
  },
  #{
    name: "Templates",
    description: "Reusable email content. A Broadcast or an Automation step takes a copy, so a later edit of the Template does not change it; a transactional email renders the Template as it is when sent.",
  },
  #{
    name: "Brand Kit",
    description: "The style, logo and footer a new message starts with. Read-only here.",
  },
  #{
    name: "Images",
    description: "The pictures an email shows, each stored by the Instance and served at a permanent public address.",
  },
  #{
    name: "Emails",
    description: "Transactional emails, such as a receipt or a password reset, sent to one address from a Template. Also the schema of an email's document, and a lint that checks a message before it is sent.",
  },
  #{
    name: "Messages",
    description: "What the Workspace sent, or decided not to send, and what became of it.",
  },
  #{
    name: "Captured Messages",
    description: "The messages a Test inbox kept instead of delivering, with their headers, content and links. Use them to test a send end to end.",
  },
  #{
    name: "Sending domains",
    description: "The domains a Workspace's email is sent from, each verified by DNS records, with their complaint and bounce rates.",
  },
  #{
    name: "Tracking domains",
    description: "The Workspace's own hostname for the links in its messages and for browser tracking, in place of the Instance's.",
  },
  #{
    name: "Integrations",
    description: "The routes messages go out through, each for one Channel: an account at an email or SMS provider, a Telegram bot, a WhatsApp number, or the built-in Test inbox, which delivers nothing.",
  },
  #{
    name: "Connections",
    description: "A Workspace's authorized accounts at Providers, and what each brings in: the import of its records and the subscriptions to its live events.",
  },
  #{
    name: "Providers",
    description: "The services and protocols this Instance can connect to.",
  },
  #{
    name: "Business event deliveries",
    description: "What a connected service sent through a Connection, such as a paid order, each with how its processing went. Retry one that failed.",
  },
  #{
    name: "Webhooks",
    description: "Your HTTP endpoints that receive signed deliveries of the events they select. Test an endpoint, rotate its secret or send a delivery again.",
  },
  #{
    name: "Webhook attempts",
    description: "The delivery log of a Webhook endpoint: each request made to it and the answer it gave. Kept for a limited time.",
  },
  #{
    name: "Workspace",
    description: "The Workspace the token acts in: its settings, its sending rules and its Control group report.",
  },
  #{
    name: "Analytics",
    description: "How the whole Workspace did over a period: Contacts, revenue and the results of each Channel, with the period before it to compare with.",
  },
  #{
    name: "Attention",
    description: "What in the Workspace needs a person to act now, the most urgent first.",
  },
  #{
    name: "Audit",
    description: "The Workspace's Audit log: who changed its configuration or access, what they changed and when.",
  },
  #{
    name: "Me",
    description: "The API token a call is made with: its name and its scopes.",
  },
  #{
    name: "Tokens",
    description: "The API tokens of the Workspace. A secret is shown once, when its token is created.",
  }
];
