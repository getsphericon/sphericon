namespace Sphericon;

/** What a Needs attention item is about */
enum AttentionKind {
  /** A re-check found a verified Sending domain's DKIM record gone: its mail is held */
  sendingDomainVerificationLost,

  /** The Provider reports a custom MAIL FROM failure or its DNS records are missing. The MX failure policy determines severity. */
  sendingDomainEnvelopeBroken,

  /** The provider has stopped the Connection's account: every send through it, by every Integration of the Connection, is held (ADR 0067, ADR 0327). The item is about the Connection. */
  connectionProviderStopped,

  /** The provider refused the Connection's credentials at send time (a revoked bot token): every send through it, by every Integration of the Connection, is held until the Connection gets working ones (ADR 0327). The item is about the Connection. */
  connectionProviderRefused,

  /** The provider refused one Integration alone, at a check or a send (ADR 0403): a blocked number or account of it, its payment, or a number not connected. Every send through that Integration is held until it is saved again; the other Integrations of its Connection keep sending. The item is about the Integration. */
  integrationProviderRefused,

  /** The app cannot use the stored settings of the Connection (ADR 0349): every send through it, by every Integration of the Connection, is held until the Connection gets a new authorization. The item is about the Connection. */
  connectionSettingsUnusable,

  /** An Import stream the Connection has configured or run is one its adapter no longer offers, or no longer offers in the sync mode saved (ADR 0349): it is not read, by a Member or by the schedule, and its settings and position are kept until an adapter offers it again. The rest of the Connection works. The item is about the Connection; `streamId` names the stream. */
  connectionImportStreamNotOffered,

  /** A topic the Connection is subscribed to is one its adapter no longer offers (ADR 0349): the subscription is kept, and works again once an adapter offers the topic. The rest of the Connection works. The item is about the Connection; `topicId` names the topic. */
  connectionTopicNotOffered,

  /** A Broadcast is held by a check of its own: no Integration can send it, its Sending domain is
   * not verified, or its provider stopped the account. `holdReason` says which. */
  broadcastHeld,

  /** An active Automation whose live version has an email step that cannot send now, for the same
   * reasons a Broadcast is held: no Integration can send it, the Sending domain of its From is not
   * verified, or its provider stopped the account. `holdReason` says which. */
  automationCannotSend,

  /** A Sending domain is over a limit of the deliverability warning (ADR 0273), in every install */
  deliverabilityWarning,

  /** The Workspace sent its Send cap over the last 24 hours: sending is deferred until it refills */
  sendCapSpent,

  /** A Connection sent its Provider limit over the last 24 hours: one item per Connection however many Integrations go through it. The item is about the Connection. */
  providerLimitSpent,

  /** A Broadcast scheduled within the next 24 hours that the Workspace's Send cap will not let out
   * in full when it starts, together with the Broadcasts scheduled before it: it is deferred (ADR 0067)
   * and finishes at `estimatedCompletionAt`. `count` is its estimated audience. */
  scheduledBroadcastOverSendCap,

  /** A Broadcast scheduled within the next 24 hours that the Provider limit per 24 hours of the
   * Connection it goes through will not let out in full when it starts, with what goes out through
   * that Connection before it: it waits and finishes at `estimatedCompletionAt`. `count` is its
   * estimated audience, `providerLimit` the Connection and what it lets out. A Broadcast both limits
   * hold back has one item, of this kind or `scheduledBroadcastOverSendCap`, for the limit that ends
   * it later. */
  scheduledBroadcastOverProviderLimit,

  /** The provider has the Connection's account under review; it still sends. The item is about the Connection. */
  connectionProviderProbation,

  /** The provider keeps the Connection's account in its sandbox: it sends only to verified addresses. The item is about the Connection. */
  connectionProviderSandbox,

  /** The provider has not answered the Connection's account for an hour or more while something
   * waited for it: what waits goes out by itself once it answers. The item leaves when a send is
   * answered, or once nothing has waited for a while. It is about the Connection, and `since` is
   * when the silence began (ADR 0327). */
  connectionProviderSilent,

  /** Runs of an Automation failed in the last 7 days; `count` says how many */
  enrollmentsFailed,

  /** A Broadcast failed in the last 7 days */
  broadcastFailed,

  /** The feed of an active Broadcast series cannot be read: its occurrences are skipped until it can
   * (ADR 0135). `since` is when the first read failed, and the item leaves when the feed reads again. */
  broadcastSeriesFeedUnreadable,

  /** A Webhook endpoint is disabled, whether its deliveries turned it off or a member did */
  webhookDisabled,

  /** An enabled Webhook endpoint has a delivery that has waited for its turn for more than 24 hours.
   * One still waiting 72 hours after its event is given up. `since` is when the oldest of them was
   * kept (ADR 0418). */
  webhookDeliveriesLate,

  /** A Warehouse feed has a table whose loads stopped until its Connection is authorized again, or
   * failed for the last 3 hours. The customer's database keeps what it has and lacks what was written
   * since. The item is about the Connection, and `since` is when the first of the failures that go on
   * was (ADR 0417). */
  warehouseFeedFailing,

  /** The ad spend of a Connection is not read (ADR 0427): someone has to act, or it failed for the last 3
   * hours. What was read before stays. The item is about the Connection, and `since` is when it first
   * failed. */
  adSpendReadingFailing,

  /** A Connection met ad spend that a person gave before for the same campaigns and days, and reads no
   * further until a Member chooses to replace it or to add the two up (ADR 0427). The item is about the
   * Connection. */
  adSpendOverlap,

  /** A verified Sending domain whose last DMARC lookup found no published record: it is not
   * bulk-ready (ADR 0012), and Gmail and Yahoo reject or spam-folder bulk mail from it */
  sendingDomainNotBulkReady,

  /** An enabled email Integration has no Inbound adapter: its mail goes out, but no bounce or complaint of it
   * comes back, so none is suppressed or counted in the Complaint rate (ADR 0232) */
  integrationNoInboundAdapter,

  /** An enabled email Integration that reports deliveries sent at least 20 emails from seven days ago
   * through 24 hours ago, but received no Delivery notice in the last seven days. Callbacks may not
   * be arriving, or the provider may have delivery events disabled. */
  integrationSilentIngestHook,

  /** A WhatsApp Integration received, in the last seven days, a message without the number of a person
   * known by their WhatsApp user id: the contact book of the business portfolio is off, and webhooks
   * lose the number (ADR 0155) */
  integrationNumberlessMessages,

  /** The Workspace has an email Integration and no postal address: marketing email cannot be
   * scheduled, sent or published until one is set in the Workspace settings (ADR 0156) */
  postalAddressMissing,

  /** The Workspace has an email Integration and must still state that its list consented: on a
   * `saas` Instance marketing email cannot be scheduled, sent or published until a person with the right to update the Workspace states it in
   * the Workspace settings (ADR 0268). Neither `/api` nor MCP can state it. */
  consentStatementMissing,

  /** The upgrade that turned the verified address rule on left it off in this Workspace: a live On-site
   * form asked for an email and no confirmation email was set up on a verified domain (ADR 0428). `since` is when. A person
   * sets that email up and turns the rule on, or keeps it off, in the Workspace settings. */
  verifiedAddressRuleHeldBack,

  /** A Notify of the Workspace was skipped in the last hour because the Workspace reached its
   * hourly cap of Notifies (ADR 0125): its Members were not mailed. The item is about the
   * Workspace and ends an hour after the last skip. */
  notifyCapReached,

  /** A Mailbox provider rejects a Sending domain's mail: over the last 7 days the domain has at
   * least 20 Sender rejections from recipient domains at that provider, and they are at least 10%
   * of what it sent there (ADR 0267). The addresses are not suppressed. The item is about the
   * Sending domain; `mailboxProvider`, `count` (the rejections) and `statusCode` (the most
   * frequent) say the rest, and it has no `since`. It is never sent to a Webhook endpoint. */
  mailboxProviderRejectsSendingDomain,

  /** An enabled, unarchived Event source input with a valid Key last delivered from 24 hours
   * through seven days ago, inclusive. `since` is the time of its last delivery. */
  eventSourceQuiet,

  /** A live Automation's Event Trigger matched nothing in the last seven days after matching at
   * least ten Events in the preceding 28 days, including entries it skipped (ADR 0164). */
  automationTriggerQuiet,
}

/**
 * What happens to sending now; the list orders items by it, most urgent first. A closed set:
 * `blocked` (some mail does not go out at all), `degraded` (mail goes out later, in part or at
 * risk) and `notice` (sending is not hurt now: something failed or switched itself off).
 */
enum AttentionSeverity {
  /** Some mail does not go out at all */
  blocked,

  /** Mail goes out later, in part or at risk */
  degraded,

  /** Sending is not hurt now: something failed or switched itself off */
  notice,
}
