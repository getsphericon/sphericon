// Package needsattentionreport is the use case of the Needs attention report (GLOSSARY, ADR 0102),
// which reads what in a Workspace Needs attention: what needs a member's action now, what has stopped its mail, what slows it or puts it at risk,
// and what failed without a retry. It is the overview's first block, shown only while it holds
// an item. The report asks each owner what of its own needs attention: the Sending domains, the
// Integrations, the Event sources, the Broadcasts, the Automations (whose send steps the send path's Preflight
// judges), the Webhook endpoints, the send path's Send cap and postal address, and the abuse
// warning. It merges their answers into items, orders them by severity, and Observe remembers the
// blocked items for subscribed Webhook endpoints (ADR 0187).
//
// A Workspace suspension and a Staff hold are not items: the layout shows them on every page.
package needsattentionreport

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/samber/lo"
	"golang.org/x/sync/errgroup"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/insights/attentionobservation"
	"github.com/getsphericon/sphericon/internal/domain/insights/warehousefeeds"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/series"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/domain/sending/adspendreadings"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/mailboxprovider"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
	"github.com/getsphericon/sphericon/internal/vocabulary/templatestanding"
)

// Severity is what happens to sending now (ADR 0209), and orders the items: blocked, some mail does
// not go out at all; degraded, mail goes out later, in part or at risk; notice, sending is not hurt
// now (something failed or switched itself off).
type Severity string

const (
	SeverityBlocked  Severity = "blocked"
	SeverityDegraded Severity = "degraded"
	SeverityNotice   Severity = "notice"
)

// severities is the order of the list, most urgent first.
var severities = []Severity{SeverityBlocked, SeverityDegraded, SeverityNotice}

// recent is how far back a failure that is not retried stays an item.
const recent = automations.RecentWindow

// ObjectType identifies the resource referred to by a report item.
type ObjectType string

const (
	ObjectSendingDomain         ObjectType = "sendingDomain"
	ObjectSendingDomainEnvelope ObjectType = "sendingDomainEnvelope"
	ObjectIntegration           ObjectType = "integration"
	ObjectConnection            ObjectType = "connection"
	ObjectBroadcast             ObjectType = "broadcast"
	ObjectBroadcastSeries       ObjectType = "broadcastSeries"
	ObjectAutomation            ObjectType = "automation"
	ObjectWebhookEndpoint       ObjectType = "webhookEndpoint"
	ObjectEventSource           ObjectType = "eventSource"
)

// Subject is the object an item is about: a Connection for the standing of its account (ADR 0327).
// Channel is a Broadcast's, a Broadcast series' or an Integration's, whose pages open it. An Event source subject identifies the source and the affected input.
type Subject struct {
	Type      ObjectType
	ID        int64
	Name      string
	Channel   channels.Channel
	Platform  eventsources.Platform
	InputID   int64
	InputName string
}

// Bounces is what a Broadcast held for its bounces shows (ADR 0269): the messages that bounced hard,
// the messages sent and the Recipients not sent to yet.
type Bounces struct {
	HardBounces, Sent, Left int
}

// ContentRefusals are the figures of an SMS Broadcast held for its content (ADR 0290).
type ContentRefusals struct {
	Refused, Sent, Left int
}

// ProviderLimit is the Connection whose Provider limit will not let a scheduled Broadcast out in full.
type ProviderLimit struct {
	ConnectionID   int64
	ConnectionName string
	// PerDay is what Broadcasts may use of its maximum per 24 hours.
	PerDay int
}

// Item is one thing that needs a member's action.
type Item struct {
	Kind     Kind
	Severity Severity
	// Subject is the object the item is about; nil for the Workspace's own Send cap, postal
	// address, Consent statement and verified address rule; the observer publishes a missing postal address or statement as
	// about the Workspace (ADR 0209).
	Subject *Subject
	// AffectedAutomations are the quiet Triggers explained by a Quiet Event source input.
	AffectedAutomations []Subject
	// Count is how many the item stands for: failed runs of an Automation, the estimated audience
	// of a Broadcast over a limit, 1 for the rest.
	Count int
	// Since is when the problem began, when that is known.
	Since *time.Time
	// HoldReason is why a held Broadcast is held (the Broadcast's own hold reason), or what a send
	// of an Automation that cannot send would be held for now.
	HoldReason *holdreason.Reason
	// TemplateHold is where it stands when HoldReason is template_unavailable (ADR 0079), nil otherwise.
	TemplateHold *templatestanding.Standing
	// Bounces is the hard bounces of a Broadcast held for them, set on a KindBroadcastHeld item whose
	// reason is holdreason.HighBounces only (ADR 0269).
	Bounces         *Bounces
	ContentRefusals *ContentRefusals
	// StreamID and TopicID name the Import stream or topic the Connection's adapter no longer offers,
	// StreamName and TopicName as its manifest last did.
	StreamID   string
	StreamName string
	TopicID    string
	TopicName  string
	// Abuse is the rate behind a deliverability warning: the Sending domain, the rate and the counts.
	Abuse *reputation.Warning
	// EstimatedCompletionAt is when the limits are expected to have let a Broadcast over one of them out.
	EstimatedCompletionAt *time.Time
	// ProviderLimit is set on a KindScheduledBroadcastOverProviderLimit item only.
	ProviderLimit *ProviderLimit
	// MailboxProvider is who rejects the Sending domain's mail, StatusCode the most frequent code
	// of the rejections and ProviderAnswer the provider's latest one: set on a
	// KindMailboxProviderRejectsSendingDomain item only. The answer can quote the recipient's
	// address, so the frontend's read alone carries it.
	MailboxProvider *mailboxprovider.Provider
	StatusCode      *string
	ProviderAnswer  *string
}

// severityOnMXFailure is the severity of a broken envelope, by what the Provider does with mail while its
// MAIL FROM domain fails: falling back to the Provider's own domain slows it, rejecting it stops it.
var severityOnMXFailure = map[providers.MXFailureBehavior]Severity{
	providers.MXFailureFallBack: SeverityDegraded,
	providers.MXFailureReject:   SeverityBlocked,
}

// severitiesOf is the severities an item of the kind may have: one for every kind but a broken
// envelope, whose urgency comes from the Provider's MX failure policy (severityOnMXFailure).
func severitiesOf(kind Kind) []Severity {
	switch kind {
	case KindSendingDomainEnvelopeBroken:
		return lo.Uniq(lo.Values(severityOnMXFailure))
	case KindSendingDomainVerificationLost, KindConnectionSettingsUnusable, KindConnectionProviderStopped, KindConnectionProviderRefused,
		KindIntegrationProviderRefused,
		KindBroadcastHeld, KindAutomationCannotSend, KindPostalAddressMissing, KindConsentStatementMissing:
		return []Severity{SeverityBlocked}
	case KindDeliverabilityWarning, KindSendCapSpent, KindNotifyCapReached, KindScheduledBroadcastOverSendCap,
		KindScheduledBroadcastOverProviderLimit, KindProviderLimitSpent,
		KindConnectionProviderProbation, KindConnectionProviderSandbox, KindConnectionProviderSilent, KindSendingDomainNotBulkReady, KindIntegrationNoInboundAdapter,
		KindMailboxProviderRejectsSendingDomain, KindEventSourceQuiet, KindAutomationTriggerQuiet, KindIntegrationSilentIngestHook,
		KindIntegrationNumberlessMessages:
		return []Severity{SeverityDegraded}
	case KindEnrollmentsFailed, KindBroadcastFailed, KindBroadcastSeriesFeedUnreadable, KindWebhookDisabled, KindWebhookDeliveriesLate, KindConnectionImportStreamNotOffered,
		KindConnectionTopicNotOffered, KindWarehouseFeedFailing, KindAdSpendReadingFailing, KindAdSpendOverlap, KindVerifiedAddressRuleHeldBack:
		return []Severity{SeverityNotice}
	}
	panic("needsattentionreport: no severity for kind " + string(kind))
}

// severity is the item's severity: its kind's, or the one its reader gave it where the kind may
// have several.
func (i Item) severity() Severity {
	if of := severitiesOf(i.Kind); len(of) == 1 {
		return of[0]
	}
	return i.Severity
}

// UseCase reads the items and observes changes for subscribed Webhook endpoints.
type UseCase struct {
	holds        *holds.Holds
	endpoints    *webhookendpoints.Module
	observation  *attentionobservation.Module
	bus          *events.Bus
	now          func() time.Time
	out          *outboundmessages.Module
	broadcasts   *broadcasts.Module
	series       *series.Module
	automations  *automations.Module
	domains      *sendingdomains.Module
	integrations *integrations.Attention
	connections  *connections.Module
	notifies     *notifies.Module
	reputation   *reputation.Module
	eventSources *eventsources.Module
	feeds        *warehousefeeds.Module
	adSpend      *adspendreadings.Module
}

// AttentionReaders are the modules that report their own Needs attention signals and
// the Workspace standing used when observing changes.
type AttentionReaders struct {
	Reputation       *reputation.Module
	OutboundMessages *outboundmessages.Module
	Broadcasts       *broadcasts.Module
	Series           *series.Module
	Automations      *automations.Module
	SendingDomains   *sendingdomains.Module
	Integrations     *integrations.Attention
	Connections      *connections.Module
	Holds            *holds.Holds
	WebhookEndpoints *webhookendpoints.Module
	Notifies         *notifies.Module
	EventSources     *eventsources.Module
	WarehouseFeeds   *warehousefeeds.Module
	AdSpendReadings  *adspendreadings.Module
}

// New builds the report over its readers and the Instance clock. It records observations
// for subscribed Webhook endpoints in a transaction of the bus.
func New(readers AttentionReaders, observation *attentionobservation.Module, bus *events.Bus, now func() time.Time) *UseCase {
	return &UseCase{
		reputation:   readers.Reputation,
		out:          readers.OutboundMessages,
		broadcasts:   readers.Broadcasts,
		series:       readers.Series,
		automations:  readers.Automations,
		domains:      readers.SendingDomains,
		integrations: readers.Integrations,
		connections:  readers.Connections,
		holds:        readers.Holds,
		endpoints:    readers.WebhookEndpoints,
		notifies:     readers.Notifies,
		eventSources: readers.EventSources,
		feeds:        readers.WarehouseFeeds,
		adSpend:      readers.AdSpendReadings,
		observation:  observation,
		bus:          bus,
		now:          now,
	}
}

// Items is what needs attention in the Workspace behind s, most urgent first and, within a
// severity, the oldest first.
func (m *UseCase) Items(ctx context.Context, s *scoped.Scoped) ([]Item, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return nil, err
	}
	return m.items(ctx, s, ws, m.readers(), someTogether)
}

// at is what the readers of one report read against: the scope's Workspace row, read once for all
// of them, and the moment of the report, which dates the recent failures. The pacing against the
// maximums per 24 hours reads Outbound send's clock itself (broadcasts.Module.ScheduledOverLimits).
type at struct {
	ws  *ent.Workspace
	now time.Time
}

// reader reads the items of its kinds, and of no other.
type reader struct {
	read  func(context.Context, *scoped.Scoped, at) ([]Item, error)
	kinds []Kind
}

// mayBlock reports whether the reader can yield a blocked item: whether one of its kinds may be
// blocked.
func (r reader) mayBlock() bool {
	return slices.ContainsFunc(r.kinds, func(k Kind) bool { return slices.Contains(severitiesOf(k), SeverityBlocked) })
}

// readers is every reader of the report, each with the kinds it yields.
func (m *UseCase) readers() []reader {
	return []reader{
		{m.domainsLost, []Kind{KindSendingDomainVerificationLost}},
		{m.brokenEnvelopes, []Kind{KindSendingDomainEnvelopeBroken}},
		{m.connectionStandings, []Kind{KindConnectionSettingsUnusable, KindConnectionProviderRefused, KindConnectionProviderStopped,
			KindConnectionProviderProbation, KindConnectionProviderSandbox, KindConnectionProviderSilent}},
		{m.integrationsRefused, []Kind{KindIntegrationProviderRefused}},
		{m.notOffered, []Kind{KindConnectionImportStreamNotOffered, KindConnectionTopicNotOffered}},
		{m.providerLimitSpent, []Kind{KindProviderLimitSpent}},
		{m.integrationsWithoutInboundAdapter, []Kind{KindIntegrationNoInboundAdapter}},
		{m.integrationsWithSilentIngestHooks, []Kind{KindIntegrationSilentIngestHook}},
		{m.integrationsWithNumberlessMessages, []Kind{KindIntegrationNumberlessMessages}},
		{m.heldBroadcasts, []Kind{KindBroadcastHeld}},
		{m.automationsCannotSend, []Kind{KindAutomationCannotSend}},
		{m.deliverability, []Kind{KindDeliverabilityWarning}},
		{m.sendCap, []Kind{KindSendCapSpent}},
		{m.overLimits, []Kind{KindScheduledBroadcastOverSendCap, KindScheduledBroadcastOverProviderLimit}},
		{m.failedRuns, []Kind{KindEnrollmentsFailed}},
		{m.failedBroadcasts, []Kind{KindBroadcastFailed}},
		{m.unreadableSeriesFeeds, []Kind{KindBroadcastSeriesFeedUnreadable}},
		{m.disabledWebhooks, []Kind{KindWebhookDisabled}},
		{m.lateWebhookDeliveries, []Kind{KindWebhookDeliveriesLate}},
		{m.failingWarehouseFeeds, []Kind{KindWarehouseFeedFailing}},
		{m.troubledAdSpend, []Kind{KindAdSpendReadingFailing, KindAdSpendOverlap}},
		{m.domainsNotBulkReady, []Kind{KindSendingDomainNotBulkReady}},
		{m.postalAddressMissing, []Kind{KindPostalAddressMissing}},
		{m.consentStatementMissing, []Kind{KindConsentStatementMissing}},
		{m.verifiedAddressRuleHeldBack, []Kind{KindVerifiedAddressRuleHeldBack}},
		{m.notifyCap, []Kind{KindNotifyCapReached}},
		{m.providerRejections, []Kind{KindMailboxProviderRejectsSendingDomain}},
		{m.quietEventTraffic, []Kind{KindEventSourceQuiet, KindAutomationTriggerQuiet}},
	}
}

// How many readers run at a time. Each holds a connection of the pool the whole API shares, so one report
// takes a part of it and never all of it.
const (
	someTogether = 4
	oneAtATime   = 1
)

// items is the items the readers find in the Workspace behind s, whose row is ws, in the report's
// order. The readers run at most `limit` at a time, and the first error fails the read: someTogether for
// a request; the observer reads inside a transaction, whose one connection cannot serve readers
// together, and passes oneAtATime. The items keep the readers' order either way, which the stable
// sort below relies on.
func (m *UseCase) items(ctx context.Context, s *scoped.Scoped, ws *ent.Workspace, readers []reader, limit int) ([]Item, error) {
	report := at{ws: ws, now: m.now()}
	found := make([][]Item, len(readers))
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(limit)
	for i, r := range readers {
		g.Go(func() error {
			got, err := r.read(gctx, s, report)
			if err != nil {
				return err
			}
			for i := range got {
				kind := got[i].Kind
				if !slices.Contains(r.kinds, kind) {
					return fmt.Errorf("needsattentionreport: a reader of %v yielded an item of kind %s", r.kinds, kind)
				}
			}
			found[i] = got
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	items := slices.Concat(found...)
	for i := range items {
		items[i].Severity = items[i].severity()
	}
	slices.SortStableFunc(items, func(a, b Item) int {
		return cmp.Or(
			cmp.Compare(slices.Index(severities, a.Severity), slices.Index(severities, b.Severity)),
			compareSince(a.Since, b.Since),
		)
	})
	return items, nil
}

// compareSince puts the older problem first and one with no start last.
func compareSince(a, b *time.Time) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return 1
	case b == nil:
		return -1
	}
	return a.Compare(*b)
}

// unreadableSeriesFeeds reads the active Broadcast series whose feed cannot be read (ADR 0135).
func (m *UseCase) unreadableSeriesFeeds(ctx context.Context, s *scoped.Scoped, _ at) ([]Item, error) {
	rows, err := m.series.UnreadableFeeds(ctx, s)
	if err != nil {
		return nil, err
	}
	return lo.Map(rows, func(f series.UnreadableFeed, _ int) Item {
		return Item{
			Kind: KindBroadcastSeriesFeedUnreadable, Count: 1, Since: &f.Since,
			Subject: &Subject{Type: ObjectBroadcastSeries, ID: f.Series.ID, Name: f.Series.Name, Channel: f.Series.Channel},
		}
	}), nil
}

// domainsLost reads the Sending domains that lost their verification.
func (m *UseCase) domainsLost(ctx context.Context, s *scoped.Scoped, _ at) ([]Item, error) {
	domains, err := m.domains.VerificationLost(ctx, s)
	if err != nil {
		return nil, err
	}
	return lo.Map(domains, func(d *ent.SendingDomain, _ int) Item {
		return Item{
			Kind: KindSendingDomainVerificationLost, Count: 1,
			Subject: &Subject{Type: ObjectSendingDomain, ID: d.ID, Name: d.Domain}, Since: d.VerificationLostAt,
		}
	}), nil
}

// brokenEnvelopes reads the custom envelopes with a reported failure or missing record.
func (m *UseCase) brokenEnvelopes(ctx context.Context, s *scoped.Scoped, _ at) ([]Item, error) {
	envelopes, err := m.domains.BrokenEnvelopes(ctx, s)
	if err != nil {
		return nil, err
	}
	return lo.Map(envelopes, func(e sendingdomains.BrokenEnvelope, _ int) Item {
		return Item{
			Kind: KindSendingDomainEnvelopeBroken, Severity: severityOnMXFailure[e.OnMXFailure], Count: 1,
			Subject: &Subject{Type: ObjectSendingDomainEnvelope, ID: e.ID, Name: e.MailFromDomain + " (" + e.IntegrationName + ")"},
		}
	}), nil
}

// connectionStandings reads the standing of every Connection a live Integration sends through, as
// the provider last reported it: one item per Connection however many Integrations go through it,
// none per Integration (ADR 0327).
func (m *UseCase) connectionStandings(ctx context.Context, s *scoped.Scoped, _ at) ([]Item, error) {
	rows, err := m.connections.Standings(ctx, s)
	if err != nil {
		return nil, err
	}
	var items []Item
	for _, row := range rows {
		standing := providerlimit.StandingOf(row)
		subject := &Subject{Type: ObjectConnection, ID: row.ID, Name: row.Name}
		if standing.SettingsFault != "" {
			items = append(items, Item{Kind: KindConnectionSettingsUnusable, Count: 1, Subject: subject, Since: standing.SettingsStoppedAt})
		}
		if standing.RefusedAt != nil {
			items = append(items, Item{Kind: KindConnectionProviderRefused, Count: 1, Subject: subject, Since: standing.RefusedAt})
		}
		switch standing.Enforcement {
		case providers.EnforcementShutdown:
			items = append(items, Item{Kind: KindConnectionProviderStopped, Count: 1, Subject: subject})
		case providers.EnforcementProbation:
			items = append(items, Item{Kind: KindConnectionProviderProbation, Count: 1, Subject: subject})
		case providers.EnforcementNone:
		}
		if standing.Sandbox {
			items = append(items, Item{Kind: KindConnectionProviderSandbox, Count: 1, Subject: subject})
		}
		if standing.SilentSince != nil {
			items = append(items, Item{Kind: KindConnectionProviderSilent, Count: 1, Subject: subject, Since: standing.SilentSince})
		}
	}
	return items, nil
}

// integrationsRefused reads the live Integrations the provider refused on their own (ADR 0403): one
// item each, apart from the item of a refusal of their Connection.
func (m *UseCase) integrationsRefused(ctx context.Context, s *scoped.Scoped, _ at) ([]Item, error) {
	integs, err := m.integrations.Refused(ctx, s)
	if err != nil {
		return nil, err
	}
	items := integrationItems(integs, KindIntegrationProviderRefused)
	for i, integ := range integs {
		items[i].Since = integ.Edges.ProviderState.ProviderRefusedAt
	}
	return items, nil
}

// notOffered reads the streams and topics the adapter of their Connection no longer offers, each one
// item: the Connection's other uses go on (ADR 0349). Nothing stores since when.
func (m *UseCase) notOffered(ctx context.Context, s *scoped.Scoped, _ at) ([]Item, error) {
	stopped, err := m.connections.NotOffered(ctx, s)
	if err != nil {
		return nil, err
	}
	return lo.Map(stopped, func(n connections.NotOffered, _ int) Item {
		item := Item{
			Kind: KindConnectionImportStreamNotOffered, Count: 1,
			Subject: &Subject{Type: ObjectConnection, ID: n.Connection.ID, Name: n.Connection.Name},
		}
		if n.TopicID != "" {
			item.Kind, item.TopicID, item.TopicName = KindConnectionTopicNotOffered, n.TopicID, n.Name
		} else {
			item.StreamID, item.StreamName = n.StreamID, n.Name
		}
		return item
	}), nil
}

// providerLimitSpent reads the Connections that sent their Provider limit over the last 24 hours: one
// item per Connection however many Integrations go through it (ADR 0327).
func (m *UseCase) providerLimitSpent(ctx context.Context, s *scoped.Scoped, _ at) ([]Item, error) {
	spent, err := m.integrations.OverProviderLimit(ctx, s)
	if err != nil {
		return nil, err
	}
	return lo.Map(spent, func(c *ent.Connection, _ int) Item {
		return Item{Kind: KindProviderLimitSpent, Count: 1, Subject: &Subject{Type: ObjectConnection, ID: c.ID, Name: c.Name}}
	}), nil
}

// integrationsWithoutInboundAdapter reads the enabled email Integrations with no Inbound adapter: their mail goes
// out, but no bounce or complaint of it comes back (ADR 0232). Nothing stores since when.
func (m *UseCase) integrationsWithoutInboundAdapter(ctx context.Context, s *scoped.Scoped, _ at) ([]Item, error) {
	integs, err := m.integrations.WithoutInboundAdapter(ctx, s)
	if err != nil {
		return nil, err
	}
	return integrationItems(integs, KindIntegrationNoInboundAdapter), nil
}

// integrationsWithSilentIngestHooks reads the enabled email Integrations whose configured source
// reports deliveries and has stopped sending notices.
func (m *UseCase) integrationsWithSilentIngestHooks(ctx context.Context, s *scoped.Scoped, _ at) ([]Item, error) {
	integs, err := m.integrations.SilentIngestHooks(ctx, s)
	if err != nil {
		return nil, err
	}
	return integrationItems(integs, KindIntegrationSilentIngestHook), nil
}

// integrationsWithNumberlessMessages reads the WhatsApp Integrations whose webhooks lose the number
// of a known person (ADR 0155).
func (m *UseCase) integrationsWithNumberlessMessages(ctx context.Context, s *scoped.Scoped, _ at) ([]Item, error) {
	integs, err := m.integrations.NumberlessMessages(ctx, s)
	if err != nil {
		return nil, err
	}
	return integrationItems(integs, KindIntegrationNumberlessMessages), nil
}

func integrationItems(integs []*ent.Integration, kind Kind) []Item {
	return lo.Map(integs, func(i *ent.Integration, _ int) Item {
		return Item{
			Kind: kind, Count: 1,
			Subject: &Subject{Type: ObjectIntegration, ID: i.ID, Name: i.Name, Channel: i.Channel},
		}
	})
}

// heldBroadcasts reads the Broadcasts held by a check of their own source. A Workspace-level hold
// (a suspension, a Staff hold, a pending deletion) is left out: the layout shows it on every page.
func (m *UseCase) heldBroadcasts(ctx context.Context, s *scoped.Scoped, _ at) ([]Item, error) {
	held, err := m.broadcasts.Held(ctx, s)
	if err != nil {
		return nil, err
	}
	inReview := lo.FilterMap(held, func(b *ent.Broadcast, _ int) (int64, bool) { return b.ID, waitsForReview(b) })
	stats, err := m.broadcasts.StatsOf(ctx, s, inReview...)
	if err != nil {
		return nil, err
	}
	templates, err := m.broadcasts.TemplateHolds(ctx, s, held...)
	if err != nil {
		return nil, err
	}
	items := make([]Item, 0, len(held))
	for _, b := range held {
		item := Item{
			Kind: KindBroadcastHeld, Count: 1,
			Subject: &Subject{Type: ObjectBroadcast, ID: b.ID, Name: b.Name, Channel: b.Channel}, HoldReason: b.HoldReason,
		}
		if standing, ok := templates[b.ID]; ok {
			item.TemplateHold = &standing
		}
		if waitsForReview(b) {
			st := stats[b.ID]
			if *b.HoldReason == holdreason.ContentRefused {
				item.Since = b.ContentHeldAt
				item.ContentRefusals = &ContentRefusals{Refused: st.ContentRefused, Sent: st.Sent, Left: st.Pending}
			} else {
				item.Since = b.BounceHeldAt
				item.Bounces = &Bounces{HardBounces: st.HardBounced, Sent: st.Sent, Left: st.Pending}
			}
		}
		items = append(items, item)
	}
	return items, nil
}

// waitsForReview reports whether the Broadcast is held until a review.
func waitsForReview(b *ent.Broadcast) bool {
	return b.HoldReason != nil && holdreason.IsReview(*b.HoldReason)
}

// automationsCannotSend reads the active Automations a send step of which would be held now for a
// reason of its own source. Nothing stores when a route began to hold, so the item has no since.
func (m *UseCase) automationsCannotSend(ctx context.Context, s *scoped.Scoped, report at) ([]Item, error) {
	unsendable, err := m.automations.CannotSend(ctx, s, report.ws)
	if err != nil {
		return nil, err
	}
	return lo.Map(unsendable, func(u automations.Unsendable, _ int) Item {
		return Item{
			Kind: KindAutomationCannotSend, Count: 1,
			Subject: &Subject{Type: ObjectAutomation, ID: u.Automation.ID, Name: u.Automation.Name}, HoldReason: &u.Hold, TemplateHold: lo.EmptyableToPtr(u.TemplateHold),
		}
	}), nil
}

// deliverability reads the Sending domains over a limit of the deliverability warning (ADR 0273),
// each one item: its rate and the counts behind it, over the last 7 days, in every install. A
// Workspace that is exempt from the detector, suspended or deleted has none: the layout shows a
// suspension, and the owners of the others are not warned. Nothing dates it: the window does not
// say when it began.
func (m *UseCase) deliverability(ctx context.Context, s *scoped.Scoped, report at) ([]Item, error) {
	if !workspaces.IsAbuseWatched(report.ws) {
		return nil, nil
	}
	warnings, err := m.reputation.Warnings(ctx, s)
	if err != nil {
		return nil, err
	}
	return lo.Map(warnings, func(w reputation.Warning, _ int) Item {
		return Item{Kind: KindDeliverabilityWarning, Count: 1, Abuse: &w}
	}), nil
}

// sendCap reads whether the Send cap that applies to the Workspace, as the send path enforces it, is
// spent over the last 24 hours. Nothing applies where no Send cap does.
func (m *UseCase) sendCap(ctx context.Context, s *scoped.Scoped, report at) ([]Item, error) {
	st, err := m.out.SendCapStatus(ctx, s, report.ws)
	if err != nil || st == nil || !st.Spent() {
		return nil, err
	}
	return []Item{{Kind: KindSendCapSpent, Count: 1}}, nil
}

// overLimits reads the scheduled Broadcasts a maximum per 24 hours will not let out in full, each one
// item of the limit that ends it later: the Send cap, or the Provider limit of its Connection.
func (m *UseCase) overLimits(ctx context.Context, s *scoped.Scoped, report at) ([]Item, error) {
	over, err := m.broadcasts.ScheduledOverLimits(ctx, s, m.out.SendCapOf(report.ws))
	if err != nil {
		return nil, err
	}
	return lo.Map(over, func(o broadcasts.OverLimit, _ int) Item {
		item := Item{
			Kind: KindScheduledBroadcastOverSendCap, Count: o.Audience,
			Subject: &Subject{Type: ObjectBroadcast, ID: o.Broadcast.ID, Name: o.Broadcast.Name, Channel: o.Broadcast.Channel}, EstimatedCompletionAt: &o.FinishAt,
		}
		if o.Limit == broadcasts.LimitProviderLimit {
			item.Kind = KindScheduledBroadcastOverProviderLimit
			item.ProviderLimit = &ProviderLimit{ConnectionID: o.Connection.ID, ConnectionName: o.Connection.Name, PerDay: o.PerDay}
		}
		return item
	}), nil
}

// postalAddressMissing reads whether the Workspace's marketing email lacks the postal address it
// needs (ADR 0156). Nothing stores when the address went missing, so the item has no since.
func (m *UseCase) postalAddressMissing(ctx context.Context, s *scoped.Scoped, report at) ([]Item, error) {
	missing, err := m.out.PostalAddressMissing(ctx, s, report.ws)
	if err != nil || !missing {
		return nil, err
	}
	return []Item{{Kind: KindPostalAddressMissing, Count: 1}}, nil
}

// consentStatementMissing reads whether the Workspace's marketing email lacks the Consent statement
// it needs (ADR 0268), by the rule the refusal uses. Nothing stores when it became required, so the
// item has no since.
func (m *UseCase) consentStatementMissing(ctx context.Context, s *scoped.Scoped, report at) ([]Item, error) {
	missing, err := m.out.ConsentStatementMissing(ctx, s, report.ws)
	if err != nil || !missing {
		return nil, err
	}
	return []Item{{Kind: KindConsentStatementMissing, Count: 1}}, nil
}

// verifiedAddressRuleHeldBack reads whether an upgrade left the Workspace's verified address rule off and
// nobody has decided on it since (ADR 0428). A Workspace that turned the rule off itself has no such mark.
// With the rule on nothing is left to decide: the release before turns it on without clearing the mark.
func (m *UseCase) verifiedAddressRuleHeldBack(_ context.Context, _ *scoped.Scoped, report at) ([]Item, error) {
	if report.ws.RequireVerifiedAddress || report.ws.VerifiedAddressRuleHeldBackAt == nil {
		return nil, nil
	}
	return []Item{{Kind: KindVerifiedAddressRuleHeldBack, Count: 1, Since: report.ws.VerifiedAddressRuleHeldBackAt}}, nil
}

// failedRuns reads, per kept Automation, the runs that failed recently, counted and dated by the
// first of them.
func (m *UseCase) failedRuns(ctx context.Context, s *scoped.Scoped, report at) ([]Item, error) {
	failed, err := m.automations.FailedRunsSince(ctx, s, report.now.Add(-recent))
	if err != nil {
		return nil, err
	}
	return lo.Map(failed, func(f automations.FailedRuns, _ int) Item {
		return Item{
			Kind: KindEnrollmentsFailed, Count: f.Count,
			Subject: &Subject{Type: ObjectAutomation, ID: f.Automation.ID, Name: f.Automation.Name}, Since: &f.Since,
		}
	}), nil
}

// failedBroadcasts reads the Broadcasts that failed recently, each since it failed.
func (m *UseCase) failedBroadcasts(ctx context.Context, s *scoped.Scoped, report at) ([]Item, error) {
	failed, err := m.broadcasts.FailedSince(ctx, s, report.now.Add(-recent))
	if err != nil {
		return nil, err
	}
	return lo.Map(failed, func(b *ent.Broadcast, _ int) Item {
		return Item{
			Kind: KindBroadcastFailed, Count: 1,
			Subject: &Subject{Type: ObjectBroadcast, ID: b.ID, Name: b.Name, Channel: b.Channel}, Since: b.FailedAt,
		}
	}), nil
}

// domainsNotBulkReady reads the verified Sending domains with no DMARC record.
func (m *UseCase) domainsNotBulkReady(ctx context.Context, s *scoped.Scoped, _ at) ([]Item, error) {
	domains, err := m.domains.NotBulkReady(ctx, s)
	if err != nil {
		return nil, err
	}
	return lo.Map(domains, func(d *ent.SendingDomain, _ int) Item {
		return Item{
			Kind: KindSendingDomainNotBulkReady, Count: 1,
			Subject: &Subject{Type: ObjectSendingDomain, ID: d.ID, Name: d.Domain},
		}
	}), nil
}

// disabledWebhooks reads the Webhook endpoints that are turned off, each since it was.
func (m *UseCase) disabledWebhooks(ctx context.Context, s *scoped.Scoped, _ at) ([]Item, error) {
	hooks, err := m.endpoints.Disabled(ctx, s)
	if err != nil {
		return nil, err
	}
	return lo.Map(hooks, func(h *ent.WebhookEndpoint, _ int) Item {
		return Item{
			Kind: KindWebhookDisabled, Count: 1,
			Subject: &Subject{Type: ObjectWebhookEndpoint, ID: h.ID, Name: h.URL}, Since: h.DisabledAt,
		}
	}), nil
}

// lateAfter is how long a Webhook delivery waits for its turn before its endpoint is an item, which
// leaves its owner two days before it is given up (ADR 0418).
const lateAfter = 24 * time.Hour

// lateWebhookDeliveries reads the enabled Webhook endpoints whose deliveries wait too long.
func (m *UseCase) lateWebhookDeliveries(ctx context.Context, s *scoped.Scoped, report at) ([]Item, error) {
	late, err := m.endpoints.Late(ctx, s, report.now.Add(-lateAfter))
	if err != nil {
		return nil, err
	}
	return lo.Map(late, func(l webhookendpoints.Late, _ int) Item {
		return Item{
			Kind: KindWebhookDeliveriesLate, Count: 1,
			Subject: &Subject{Type: ObjectWebhookEndpoint, ID: l.Endpoint.ID, Name: l.Endpoint.URL}, Since: &l.Since,
		}
	}), nil
}

// failingWarehouseFeeds reads the Warehouse feeds that stopped or keep failing.
func (m *UseCase) failingWarehouseFeeds(ctx context.Context, s *scoped.Scoped, _ at) ([]Item, error) {
	failing, err := m.feeds.ListFailing(ctx, s)
	if err != nil {
		return nil, err
	}
	return lo.Map(failing, func(f warehousefeeds.Failing, _ int) Item {
		return Item{
			Kind: KindWarehouseFeedFailing, Count: 1,
			Subject: &Subject{Type: ObjectConnection, ID: f.ConnectionID, Name: f.Name}, Since: &f.Since,
		}
	}), nil
}

// troubledAdSpend reads the readings of ad spend that fail, and those that wait for a choice.
func (m *UseCase) troubledAdSpend(ctx context.Context, s *scoped.Scoped, _ at) ([]Item, error) {
	troubled, err := m.adSpend.ListTroubled(ctx, s)
	if err != nil {
		return nil, err
	}
	return lo.Map(troubled, func(r adspendreadings.Troubled, _ int) Item {
		kind := KindAdSpendReadingFailing
		if r.Waits {
			kind = KindAdSpendOverlap
		}
		return Item{Kind: kind, Count: 1, Subject: &Subject{Type: ObjectConnection, ID: r.ConnectionID, Name: r.Name}, Since: &r.Since}
	}), nil
}

// notifyCap is the Workspace's hourly cap of Notifies, reached while a Notify skipped for it lies in
// the last hour: an item about the Workspace (ADR 0125).
func (m *UseCase) notifyCap(ctx context.Context, s *scoped.Scoped, _ at) ([]Item, error) {
	since, err := m.notifies.CapReachedSince(ctx, s)
	if err != nil || since == nil {
		return nil, err
	}
	return []Item{{Kind: KindNotifyCapReached, Count: 1, Since: since}}, nil
}

// providerRejections reads, per kept Sending domain and Mailbox provider, whether the provider
// rejects the domain's mail: an item about the domain, which carries the number of rejections, the
// provider, the most frequent code and its latest answer. A recipient domain not yet looked up is at
// no provider until the job has run. Nothing dates it: the window does not say when it began. The
// window is the recent one, which outlasts a week between two Broadcasts, and the limits are
// reputation's, which the Staff list reads too (ADR 0273).
func (m *UseCase) providerRejections(ctx context.Context, s *scoped.Scoped, report at) ([]Item, error) {
	rejections, err := m.reputation.RejectedBy(ctx, s, reputation.Trailing(recent, report.now), reputation.RejectsMail)
	if err != nil {
		return nil, err
	}
	return lo.Map(rejections, func(r reputation.Rejections, _ int) Item {
		return Item{
			Kind: KindMailboxProviderRejectsSendingDomain, Count: r.Count,
			Subject:         &Subject{Type: ObjectSendingDomain, ID: r.Domain.ID, Name: r.Domain.Domain},
			MailboxProvider: &r.Provider, StatusCode: lo.EmptyableToPtr(r.Code), ProviderAnswer: lo.EmptyableToPtr(r.Answer),
		}
	}), nil
}

// quietEventTraffic reads Quiet Event source inputs and quiet Triggers together so each input
// explains the quiet Triggers that depended only on currently quiet inputs.
func (m *UseCase) quietEventTraffic(ctx context.Context, s *scoped.Scoped, _ at) ([]Item, error) {
	quiet, err := m.eventSources.Quiet(ctx, s)
	if err != nil {
		return nil, err
	}
	items := make([]Item, 0, len(quiet))
	inputIndex := make(map[int64]int, len(quiet))
	for i := range quiet {
		e := &quiet[i]
		inputIndex[e.InputID] = len(items)
		items = append(items, Item{
			Kind: KindEventSourceQuiet, Count: 1,
			Subject: &Subject{Type: ObjectEventSource, ID: e.ID, Platform: e.Platform, InputID: e.InputID, InputName: e.InputName}, Since: e.LastDeliveredAt,
		})
	}
	triggers, err := m.automations.QuietTriggers(ctx, s)
	if err != nil {
		return nil, err
	}
	var inputsOf map[int64][]int64
	if len(inputIndex) > 0 {
		if inputsOf, err = m.automations.TriggerEventSourceInputs(ctx, s, triggers); err != nil {
			return nil, err
		}
	}
	for _, t := range triggers {
		a := t.Automation
		subject := Subject{Type: ObjectAutomation, ID: a.ID, Name: a.Name}
		inputs := inputsOf[a.ID]
		explained := len(inputs) > 0 && lo.EveryBy(inputs, func(id int64) bool {
			_, ok := inputIndex[id]
			return ok
		})
		if explained {
			for _, inputID := range inputs {
				item := &items[inputIndex[inputID]]
				item.AffectedAutomations = append(item.AffectedAutomations, subject)
			}
			continue
		}
		items = append(items, Item{Kind: KindAutomationTriggerQuiet, Count: 1, Subject: &subject, Since: &t.Since})
	}
	return items, nil
}
