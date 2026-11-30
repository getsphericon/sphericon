// Package needsattentionreport is the use case of the Needs attention report (GLOSSARY, ADR 0102),
// which reads what in a Workspace Needs attention: what needs a member's action now, what has stopped its mail, what slows it or puts it at risk,
// and what failed without a retry. It is the overview's first block, shown only while it holds
// an item. The report reads current facts from their owners. Those facts
// live on the Sending domains, Integrations, Broadcasts, Automation runs and Webhook endpoints,
// and Observe remembers the blocked items for subscribed Webhook endpoints (ADR 0187). The
// send path's Preflight determines whether each Automation can send.
//
// A Workspace suspension and a Staff hold are not items: the layout shows them on every page.
package needsattentionreport

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/sendingdomain"
	"github.com/getsphericon/sphericon/ent/sendingdomainenvelope"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/insights/abusewarning"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/domainname"
	"github.com/getsphericon/sphericon/internal/kernel/holdreason"
	"github.com/getsphericon/sphericon/internal/kernel/providers"
)

// Kind is what an item is about.
type Kind string

const (
	// KindSendingDomainVerificationLost: a re-check found a verified Sending domain's DKIM record
	// gone, and its mail is held.
	KindSendingDomainVerificationLost Kind = "sendingDomainVerificationLost"
	// KindSendingDomainEnvelopeBroken: an SES custom MAIL FROM failed its last check.
	KindSendingDomainEnvelopeBroken Kind = "sendingDomainEnvelopeBroken"
	// KindIntegrationProviderStopped: the provider has stopped the Integration's account, and
	// every send through it is held (ADR 0067).
	KindIntegrationProviderStopped Kind = "integrationProviderStopped"
	// KindIntegrationProviderRefused: a send found the provider refusing the Integration's
	// credentials or account, and every send through it is held until it is saved again.
	KindIntegrationProviderRefused Kind = "integrationProviderRefused"
	// KindBroadcastHeld: a Broadcast whose sending is held for a reason a member can fix.
	KindBroadcastHeld Kind = "broadcastHeld"
	// KindAutomationCannotSend: an active Automation whose live version has an email step that a
	// send would hold now, for a reason of its own source.
	KindAutomationCannotSend Kind = "automationCannotSend"
	// KindDeliverabilityWarning: a Sending domain is in the abuse detector's warning tier.
	KindDeliverabilityWarning Kind = "deliverabilityWarning"
	// KindSendCapSpent: the Workspace sent its Send cap over the last 24 hours, and sending is
	// deferred until it refills.
	KindSendCapSpent Kind = "sendCapSpent"
	// KindScheduledBroadcastOverSendCap: a Broadcast scheduled within the next 24 hours that the
	// Workspace's Send cap will not let out in full when it starts, together with the Broadcasts
	// scheduled before it, so it is deferred (ADR 0067).
	KindScheduledBroadcastOverSendCap Kind = "scheduledBroadcastOverSendCap"
	// KindProviderLimitSpent: an Integration sent its Provider limit over the last 24 hours.
	KindProviderLimitSpent Kind = "providerLimitSpent"
	// KindIntegrationProviderProbation: the provider has the Integration's account under review.
	KindIntegrationProviderProbation Kind = "integrationProviderProbation"
	// KindIntegrationProviderSandbox: the provider's sandbox sends only to verified addresses.
	KindIntegrationProviderSandbox Kind = "integrationProviderSandbox"
	// KindEnrollmentsFailed: runs of an Automation failed in the last week.
	KindEnrollmentsFailed Kind = "enrollmentsFailed"
	// KindBroadcastFailed: a Broadcast failed in the last week.
	KindBroadcastFailed Kind = "broadcastFailed"
	// KindWebhookDisabled: a Webhook endpoint disabled itself after failing deliveries.
	KindWebhookDisabled Kind = "webhookDisabled"
	// KindSendingDomainNotBulkReady: a verified Sending domain's last check found no published
	// DMARC record, which bulk mail needs (ADR 0012); it still sends.
	KindSendingDomainNotBulkReady Kind = "sendingDomainNotBulkReady"
	// KindPostalAddressMissing: the Workspace has an email Integration and no postal address, so its
	// marketing email cannot be armed (ADR 0156).
	KindPostalAddressMissing Kind = "postalAddressMissing"
)

// Severity orders the items: what stops mail, then what slows it or puts it at risk, then what
// failed and was not retried or what bulk mail needs set up.
type Severity string

const (
	SeverityBlocked  Severity = "blocked"
	SeverityDegraded Severity = "degraded"
	SeverityNotice   Severity = "notice"
)

// severities is the order of the list, most urgent first.
var severities = []Severity{SeverityBlocked, SeverityDegraded, SeverityNotice}

// recent is how far back a failure that is not retried stays an item.
const recent = 7 * 24 * time.Hour

// ObjectType identifies the resource referred to by a report item.
type ObjectType string

const (
	ObjectSendingDomain         ObjectType = "sendingDomain"
	ObjectSendingDomainEnvelope ObjectType = "sendingDomainEnvelope"
	ObjectIntegration           ObjectType = "integration"
	ObjectBroadcast             ObjectType = "broadcast"
	ObjectAutomation            ObjectType = "automation"
	ObjectWebhookEndpoint       ObjectType = "webhookEndpoint"
)

// Subject is the object an item is about.
type Subject struct {
	Type ObjectType
	ID   int64
	Name string
}

// Item is one thing that needs a member's action.
type Item struct {
	Kind     Kind
	Severity Severity
	// Subject is the object the item is about; nil for the Workspace's own Send cap and postal
	// address.
	Subject *Subject
	// Count is how many the item stands for: failed runs of an Automation, the estimated audience
	// of a Broadcast over the Send cap, 1 for the rest.
	Count int
	// Since is when the problem began, when that is known.
	Since *time.Time
	// HoldReason is why a held Broadcast is held (the Broadcast's own hold reason), or what a send
	// of an Automation that cannot send would be held for now.
	HoldReason *holdreason.Reason
	// Abuse is the rate behind a deliverability warning.
	Abuse *abusewarning.Warning
	// EstimatedCompletionAt is when the Send cap is expected to have let a Broadcast over it out.
	EstimatedCompletionAt *time.Time
}

// severity orders an item by its kind, except for a broken envelope whose urgency comes from SES's MX failure policy.
func (i Item) severity() Severity {
	switch i.Kind {
	case KindSendingDomainEnvelopeBroken:
		return i.Severity
	case KindSendingDomainVerificationLost, KindIntegrationProviderStopped, KindIntegrationProviderRefused,
		KindBroadcastHeld, KindAutomationCannotSend:
		return SeverityBlocked
	case KindDeliverabilityWarning, KindSendCapSpent, KindScheduledBroadcastOverSendCap, KindProviderLimitSpent,
		KindIntegrationProviderProbation, KindIntegrationProviderSandbox:
		return SeverityDegraded
	case KindEnrollmentsFailed, KindBroadcastFailed, KindWebhookDisabled, KindSendingDomainNotBulkReady,
		KindPostalAddressMissing:
		return SeverityNotice
	}
	panic("needsattentionreport: no severity for kind " + string(i.Kind))
}

// UseCase reads the items and observes changes for subscribed Webhook endpoints.
type UseCase struct {
	holds       *holds.Holds
	endpoints   *webhookendpoints.Module
	bus         *events.Bus
	now         func() time.Time
	watch       abusewarning.Watch
	out         *outboundmessages.Module
	broadcasts  *broadcasts.Module
	automations *automations.Module
	limits      *providerlimit.Module
}

// New is the use case: watch is the abuse detector's warning tier, nil where the detector does not
// run, out is the send path, whose Preflight says whether an Automation's email step could send
// now and whose SendCapStatus says which Send cap applies (ADR 0067), catalogue counts what the
// Broadcasts draw from the Send cap, senders reads the active Automations that send, limits reads
// the Provider limit's 24-hour usage, and now is the Instance clock. The observer reads Workspace standing from holds and records observations
// with endpoints in a transaction of the bus.
func New(watch abusewarning.Watch, out *outboundmessages.Module, catalogue *broadcasts.Module, senders *automations.Module, limits *providerlimit.Module, standing *holds.Holds, endpoints *webhookendpoints.Module, bus *events.Bus, now func() time.Time) *UseCase {
	return &UseCase{holds: standing, endpoints: endpoints, bus: bus, now: now, watch: watch, out: out, broadcasts: catalogue, automations: senders, limits: limits}
}

// Items is what needs attention in the Workspace behind s, most urgent first and, within a
// severity, the oldest first.
func (m *UseCase) Items(ctx context.Context, s *ent.Scoped) ([]Item, error) {
	now := m.now()
	readers := []func(context.Context, *ent.Scoped, time.Time) ([]Item, error){
		domainsLost,
		brokenEnvelopes,
		m.integrations,
		heldBroadcasts,
		m.automationsCannotSend,
		m.deliverability,
		m.sendCap,
		failedRuns,
		failedBroadcasts,
		disabledWebhooks,
		domainsNotBulkReady,
		postalAddressMissing,
	}
	var items []Item
	for _, read := range readers {
		got, err := read(ctx, s, now)
		if err != nil {
			return nil, err
		}
		items = append(items, got...)
	}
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

func domainsLost(ctx context.Context, s *ent.Scoped, _ time.Time) ([]Item, error) {
	domains, err := s.SendingDomain().Query().
		Where(sendingdomain.VerificationLostAtNotNil()).
		All(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]Item, 0, len(domains))
	for _, d := range domains {
		items = append(items, Item{
			Kind: KindSendingDomainVerificationLost, Count: 1,
			Subject: &Subject{Type: ObjectSendingDomain, ID: d.ID, Name: d.Domain}, Since: d.VerificationLostAt,
		})
	}
	return items, nil
}

var severityOnMXFailure = map[providers.MXFailureBehavior]Severity{
	providers.MXFailureFallBack: SeverityDegraded,
	providers.MXFailureReject:   SeverityBlocked,
}

// brokenEnvelopes reads the last check of each kept SES envelope. A timeout reading a record
// leaves its presence unknown, so only a confirmed absence or a provider failure makes an item.
func brokenEnvelopes(ctx context.Context, s *ent.Scoped, _ time.Time) ([]Item, error) {
	envelopes, err := s.SendingDomainEnvelope().Query().
		Where(sendingdomainenvelope.StateEQ(sendingdomainenvelope.StateCustom),
			sendingdomainenvelope.HasSendingDomainWith(sendingdomain.DiscardedAtIsNil()),
			sendingdomainenvelope.HasIntegrationWith(integration.ProviderEQ(providers.SES), integration.DiscardedAtIsNil()),
			sendingdomainenvelope.Or(
				sendingdomainenvelope.MailFromStatusIn(providers.MailFromFailed, providers.MailFromTemporaryFailure),
				sendingdomainenvelope.MailFromMxStatusEQ(domainname.RecordMissing),
				sendingdomainenvelope.MailFromSpfStatusEQ(domainname.RecordMissing),
			)).
		WithIntegration().Order(ent.Asc(sendingdomainenvelope.FieldID)).All(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]Item, 0, len(envelopes))
	for _, envelope := range envelopes {
		severity := severityOnMXFailure[*envelope.MailFromOnMxFailure]
		items = append(items, Item{Kind: KindSendingDomainEnvelopeBroken, Severity: severity, Count: 1,
			Subject: &Subject{Type: ObjectSendingDomainEnvelope, ID: envelope.ID, Name: *envelope.MailFromDomain + " (" + envelope.Edges.Integration.Name + ")"},
		})
	}
	return items, nil
}

// integrations reads the standing of every enabled Integration as the provider last reported
// it, and whether it sent its Provider limit over the last 24 hours.
func (m *UseCase) integrations(ctx context.Context, s *ent.Scoped, _ time.Time) ([]Item, error) {
	integs, err := s.Integration().Query().Where(integration.Enabled(true)).WithProviderState().All(ctx)
	if err != nil {
		return nil, err
	}
	usage, err := m.limits.Usage(ctx, s)
	if err != nil {
		return nil, err
	}
	var items []Item
	for _, integ := range integs {
		subject := &Subject{Type: ObjectIntegration, ID: integ.ID, Name: integ.Name}
		eff := providerlimit.EffectiveOf(integ)
		if refused := providerlimit.Refused(integ); refused != nil {
			items = append(items, Item{Kind: KindIntegrationProviderRefused, Count: 1, Subject: subject, Since: refused})
		}
		switch eff.Enforcement {
		case providers.EnforcementShutdown:
			items = append(items, Item{Kind: KindIntegrationProviderStopped, Count: 1, Subject: subject})
		case providers.EnforcementProbation:
			items = append(items, Item{Kind: KindIntegrationProviderProbation, Count: 1, Subject: subject})
		case providers.EnforcementNone:
		}
		if eff.Sandbox {
			items = append(items, Item{Kind: KindIntegrationProviderSandbox, Count: 1, Subject: subject})
		}
		if limit := eff.PerDay.Limit; limit != nil && usage[integ.ID] >= *limit {
			items = append(items, Item{Kind: KindProviderLimitSpent, Count: 1, Subject: subject})
		}
	}
	return items, nil
}

// heldBroadcasts reads the Broadcasts still to send whose sending is held by a check of their own
// source; a failed Broadcast keeps the reason it was held for, and is a failure, not a hold. A
// Workspace-level hold (a suspension, a Staff hold, a pending deletion) is left out: the layout
// shows it on every page.
func heldBroadcasts(ctx context.Context, s *ent.Scoped, _ time.Time) ([]Item, error) {
	held, err := s.Broadcast().Query().
		Where(
			broadcast.StatusIn(broadcast.StatusScheduled, broadcast.StatusSending),
			broadcast.HoldReasonIn(sourceHolds...),
		).
		Order(ent.Asc(broadcast.FieldID)).
		Select(broadcast.FieldID, broadcast.FieldName, broadcast.FieldHoldReason).
		All(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]Item, 0, len(held))
	for _, b := range held {
		items = append(items, Item{
			Kind: KindBroadcastHeld, Count: 1,
			Subject: &Subject{Type: ObjectBroadcast, ID: b.ID, Name: b.Name}, HoldReason: b.HoldReason,
		})
	}
	return items, nil
}

// sourceHolds are the holds of an object's own source that make an item; a Workspace-level hold
// (a suspension, a Staff hold, a pending deletion) is left out: the layout shows it on every page.
var sourceHolds = holdreason.Source()

// automationsCannotSend reads the active Automations whose live version has a send step that a
// send would hold now for a reason of its own source: whatever Send would hold, the item shows,
// once per Automation, with the reason of its first such step. A send step has no From of its own,
// so the answer depends only on the step's Channel and the Integration it names (or that Channel's
// default), and the send path is asked once per such pair, not once per step. Nothing stores when
// a route began to hold, so the item has no since.
func (m *UseCase) automationsCannotSend(ctx context.Context, s *ent.Scoped, _ time.Time) ([]Item, error) {
	senders, err := m.automations.Senders(ctx, s)
	if err != nil {
		return nil, err
	}
	// The answer of each Channel and Integration choice; the default is under 0, which no row has.
	type choice struct {
		ch          channels.Channel
		integration int64
	}
	holdOf := map[choice]holdreason.Reason{}
	var items []Item
	for _, a := range senders {
		steps := automations.SendSteps(a.Edges.LiveVersion)
		for i := range steps {
			st := &steps[i]
			key := choice{st.Channel(), lo.FromPtr(st.Step.Integration())}
			hold, asked := holdOf[key]
			if !asked {
				content, err := st.Content()
				if err != nil {
					return nil, err
				}
				if hold, err = m.out.Preflight(ctx, s, content, st.Step.Integration()); err != nil {
					return nil, err
				}
				holdOf[key] = hold
			}
			if !slices.Contains(sourceHolds, hold) {
				continue
			}
			items = append(items, Item{
				Kind: KindAutomationCannotSend, Count: 1,
				Subject: &Subject{Type: ObjectAutomation, ID: a.ID, Name: a.Name}, HoldReason: &hold,
			})
			break
		}
	}
	return items, nil
}

// deliverability is the Workspace's abuse warning, which the watch judges at the Instance clock it
// reads itself.
func (m *UseCase) deliverability(ctx context.Context, s *ent.Scoped, _ time.Time) ([]Item, error) {
	if m.watch == nil {
		return nil, nil
	}
	w, err := m.watch.Warning(ctx, s)
	if err != nil || w == nil {
		return nil, err
	}
	return []Item{{Kind: KindDeliverabilityWarning, Count: 1, Abuse: w}}, nil
}

// sendCap reads the Send cap that applies to the Workspace, as the send path enforces it: spent
// over the last 24 hours, and the scheduled Broadcasts it will not let out in full. Nothing
// applies where no Send cap does.
func (m *UseCase) sendCap(ctx context.Context, s *ent.Scoped, now time.Time) ([]Item, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return nil, err
	}
	st, err := m.out.SendCapStatus(ctx, s, ws)
	if err != nil || st == nil {
		return nil, err
	}
	var items []Item
	if st.Sent24h >= st.PerDay {
		items = append(items, Item{Kind: KindSendCapSpent, Count: 1})
	}
	over, err := m.scheduledOverSendCap(ctx, s, st.PerDay, now)
	if err != nil {
		return nil, err
	}
	return append(items, over...), nil
}

// postalAddressMissing reads whether the Workspace has an email Integration and no postal address:
// its marketing email cannot be scheduled, sent or published until a person sets one (ADR 0156). A
// Workspace that sends no email needs none. Nothing stores when the address went missing, so the
// item has no since.
func postalAddressMissing(ctx context.Context, s *ent.Scoped, _ time.Time) ([]Item, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return nil, err
	}
	has := workspaces.HasPostalAddress(ws)
	if has {
		return nil, nil
	}
	emails, err := s.Integration().Query().Where(integration.ChannelEQ(channels.Email)).Exist(ctx)
	if err != nil || !emails {
		return nil, err
	}
	return []Item{{Kind: KindPostalAddressMissing, Count: 1}}, nil
}

// overCapWindow is how far ahead a scheduled Broadcast is judged against the Send cap; one further
// ahead is judged by a later read.
const overCapWindow = 24 * time.Hour

// scheduledOverSendCap reads the scheduled Broadcasts, held ones aside, that start within the next
// 24 hours and that the Workspace's Send cap will not let out in full when they start. Each is
// judged by the bucket as it will be at its start (now, for one past due that has not started
// yet), the bucket the send path paces by: the wait is how long it then takes to let out the
// Broadcast's estimated audience, those of every one starting before it and the recipients the
// sending Broadcasts have left, since they all draw from the same bucket, and the Broadcast is an
// item when there is a wait, finishing at its start plus the wait. Taking the earlier audiences at
// its start leaves out what the bucket refills between their starts, so the read errs towards an
// item. perDay is the Send cap that applies.
func (m *UseCase) scheduledOverSendCap(ctx context.Context, s *ent.Scoped, perDay int, now time.Time) ([]Item, error) {
	scheduled, err := s.Broadcast().Query().
		Where(
			broadcast.StatusEQ(broadcast.StatusScheduled),
			broadcast.HoldReasonIsNil(),
			broadcast.ScheduledAtLTE(now.Add(overCapWindow)),
		).
		Order(ent.Asc(broadcast.FieldScheduledAt), ent.Asc(broadcast.FieldID)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	// What the sending Broadcasts still have to send goes out of the bucket before any of these.
	accumulated, err := m.broadcasts.PendingOfSending(ctx, s)
	if err != nil {
		return nil, err
	}
	var items []Item
	for _, b := range scheduled {
		audience, err := m.broadcasts.AudienceSize(ctx, s, b)
		if errors.Is(err, broadcasts.ErrNoAudience) {
			// Its plan fails it instead, a failure of its own: it draws nothing from the bucket.
			continue
		}
		if err != nil {
			return nil, err
		}
		accumulated += audience
		start := *b.ScheduledAt
		if start.Before(now) {
			start = now
		}
		wait, err := m.limits.SendCapDrain(ctx, s, providerlimit.DrainInput{SendCap: perDay, N: accumulated, At: start})
		if err != nil {
			return nil, err
		}
		if wait == 0 {
			continue
		}
		finish := start.Add(wait)
		items = append(items, Item{
			Kind: KindScheduledBroadcastOverSendCap, Count: audience,
			Subject: &Subject{Type: ObjectBroadcast, ID: b.ID, Name: b.Name}, EstimatedCompletionAt: &finish,
		})
	}
	return items, nil
}

// failedRuns reads, per kept Automation, the runs that failed in the last week, counted and dated
// by the first of them; an archived Automation asks for no attention (ADR 0099), as an archived
// Broadcast does not.
func failedRuns(ctx context.Context, s *ent.Scoped, now time.Time) ([]Item, error) {
	type failedGroup struct {
		AutomationID int64     `json:"automation_id"`
		Count        int       `json:"count"`
		Since        time.Time `json:"min"`
	}
	var groups []failedGroup
	err := s.AutomationRun().Query().
		Where(
			automationrun.StatusEQ(automationrun.StatusFailed),
			automationrun.EndedAtGTE(now.Add(-recent)),
			automationrun.HasAutomationWith(automation.ArchivedAtIsNil()),
		).
		GroupBy(automationrun.FieldAutomationID).
		Aggregate(ent.Count(), ent.Min(automationrun.FieldEndedAt)).
		Scan(ctx, &groups)
	if err != nil || len(groups) == 0 {
		return nil, err
	}
	ids := lo.Map(groups, func(g failedGroup, _ int) int64 { return g.AutomationID })
	kept, err := s.Automation().Query().
		Where(automation.IDIn(ids...)).
		Select(automation.FieldID, automation.FieldName).
		All(ctx)
	if err != nil {
		return nil, err
	}
	nameOf := make(map[int64]string, len(kept))
	for _, a := range kept {
		nameOf[a.ID] = a.Name
	}
	items := make([]Item, 0, len(groups))
	for _, g := range groups {
		name, ok := nameOf[g.AutomationID]
		if !ok {
			continue
		}
		since := g.Since
		items = append(items, Item{
			Kind: KindEnrollmentsFailed, Count: g.Count,
			Subject: &Subject{Type: ObjectAutomation, ID: g.AutomationID, Name: name}, Since: &since,
		})
	}
	return items, nil
}

func failedBroadcasts(ctx context.Context, s *ent.Scoped, now time.Time) ([]Item, error) {
	failed, err := s.Broadcast().Query().
		Where(broadcast.StatusEQ(broadcast.StatusFailed), broadcast.FailedAtGTE(now.Add(-recent))).
		Select(broadcast.FieldID, broadcast.FieldName, broadcast.FieldFailedAt).
		All(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]Item, 0, len(failed))
	for _, b := range failed {
		items = append(items, Item{
			Kind: KindBroadcastFailed, Count: 1,
			Subject: &Subject{Type: ObjectBroadcast, ID: b.ID, Name: b.Name}, Since: b.FailedAt,
		})
	}
	return items, nil
}

// domainsNotBulkReady reads the verified, kept Sending domains whose last DMARC lookup that
// answered found no record. A domain no DMARC lookup has answered for is not judged (its DKIM
// check says nothing of DMARC), and an unverified one is the loss item's or not yet sending.
func domainsNotBulkReady(ctx context.Context, s *ent.Scoped, _ time.Time) ([]Item, error) {
	domains, err := s.SendingDomain().Query().
		Where(sendingdomains.Verified(), sendingdomain.DmarcCheckedAtNotNil(), sendingdomain.DmarcFoundAtIsNil()).
		Order(ent.Asc(sendingdomain.FieldID)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]Item, 0, len(domains))
	for _, d := range domains {
		items = append(items, Item{
			Kind: KindSendingDomainNotBulkReady, Count: 1,
			Subject: &Subject{Type: ObjectSendingDomain, ID: d.ID, Name: d.Domain},
		})
	}
	return items, nil
}

func disabledWebhooks(ctx context.Context, s *ent.Scoped, _ time.Time) ([]Item, error) {
	hooks, err := s.WebhookEndpoint().Query().Where(webhookendpoint.DisabledAtNotNil()).All(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]Item, 0, len(hooks))
	for _, h := range hooks {
		items = append(items, Item{
			Kind: KindWebhookDisabled, Count: 1,
			Subject: &Subject{Type: ObjectWebhookEndpoint, ID: h.ID, Name: h.URL}, Since: h.DisabledAt,
		})
	}
	return items, nil
}
