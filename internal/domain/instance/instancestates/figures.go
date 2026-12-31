package instancestates

import (
	"cmp"
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/apitoken"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/visitor"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/handedover"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// figures are the facts about the whole Instance a Telemetry report summarizes (ADR 0032), read from
// core tables only: never from an Edition's Usage snapshot, which the core alone does not have.
// The counts are exact; the report rounds them (buildReport), and nothing here names a Workspace
// or a person.
type figures struct {
	// State is the Instance state row: its Instance id and when the Instance first started.
	State *ent.InstanceState
	// Workspaces is the number of live Workspaces.
	Workspaces int
	// Contacts is the number of Contacts with an email address in live Workspaces.
	Contacts int
	// Emails counts the email messages since the start of the window. The Telemetry report carries
	// only the accepted ones (ADR 0032).
	Emails EmailFigures
	// UsedBroadcasts is whether a Broadcast was sent since the start of the window.
	UsedBroadcasts bool
	// AutomationsActive is whether an Automation is active.
	AutomationsActive bool
	// UsedTracker is whether a Visitor was seen since the start of the window.
	UsedTracker bool
	// UsedExternalAPI is whether an API token was used since the start of the window.
	UsedExternalAPI bool
	// WebhooksConfigured is whether a Webhook endpoint exists.
	WebhooksConfigured bool
	// Channels is the Channels of the kept Integrations, each once.
	Channels []channels.Channel
	// PostgresMajor is the major version of the database server.
	PostgresMajor int
}

// readFigures reads the figures of the whole Instance as of now: "recent" figures start at the
// start of the window, now less reportWindow. It creates the Instance state row on the first
// start, like Ensure. The Telemetry report reads it.
func (m *Telemetry) readFigures(ctx context.Context, now time.Time) (figures, error) {
	since := now.Add(-reportWindow)
	client := m.ent
	row, err := ensureRow(ctx, m.ent)
	if err != nil {
		return figures{}, err
	}
	var q figureQueries
	f := figures{State: row}
	f.Workspaces = q.count(client.Workspace.Query().Where(workspaces.Live()).Count(ctx))
	// Erasure deletes the Contact row (GLOSSARY: there is no softer delete), so an erased
	// Contact is already gone, and those of a Workspace in its deletion window are left out; anonymous tracker Contacts have no email and are left out.
	f.Contacts = q.count(client.Contact.Query().
		Where(contact.EmailNotNil(), contact.EmailNEQ(""), contact.HasWorkspaceWith(workspaces.Live())).Count(ctx))
	emails, err := m.emailFigures(ctx, now)
	q.err = cmp.Or(q.err, err)
	f.Emails = emails
	f.UsedBroadcasts = q.exists(client.Broadcast.Query().
		Where(broadcast.SendStateEQ(sendstate.Sent), broadcast.SentAtGTE(since)).Exist(ctx))
	f.AutomationsActive = q.exists(client.Automation.Query().Where(automation.ActivityStateEQ(definitionstate.ActivityStateActive)).Exist(ctx))
	f.UsedTracker = q.exists(client.Visitor.Query().Where(visitor.LastSeenAtGTE(since)).Exist(ctx))
	f.UsedExternalAPI = q.exists(client.APIToken.Query().Where(apitoken.LastUsedAtGTE(since)).Exist(ctx))
	f.WebhooksConfigured = q.exists(client.WebhookEndpoint.Query().Exist(ctx))
	// The Channels in use are those of kept Integrations: a deleted one is not set up (ADR 0099).
	var inUse []channels.Channel
	err = client.Integration.Query().Where(integration.DiscardedAtIsNil()).Unique(true).Select(integration.FieldChannel).Scan(ctx, &inUse)
	if err != nil {
		return figures{}, err
	}
	if q.err != nil {
		return figures{}, q.err
	}
	f.PostgresMajor, err = postgres.ServerMajor(ctx, client)
	if err != nil {
		return figures{}, err
	}
	f.Channels = inUse
	return f, nil
}

// emailFigures counts the email messages of the window that ends at now: those a provider accepted,
// Captured ones excluded (ADR 0248), and those that ended Unconfirmed, Captured ones excluded too
// (ADR 0245).
func (m *Telemetry) emailFigures(ctx context.Context, now time.Time) (EmailFigures, error) {
	since := now.Add(-reportWindow)
	accepted, err := m.countEmail(ctx, handedover.Counted(), since, now)
	if err != nil {
		return EmailFigures{}, err
	}
	unconfirmed, err := m.countEmail(ctx, outboundmessage.And(outboundmessage.DeliveryStateEQ(deliverystate.Unconfirmed), outboundmessage.Captured(false)), since, now)
	if err != nil {
		return EmailFigures{}, err
	}
	return EmailFigures{Accepted: accepted, Unconfirmed: unconfirmed}, nil
}

// countEmail counts the email messages matching rule whose sent_at is in the window from since to
// until. sent_at is stamped when a message ends, Unconfirmed included, so one window column serves
// both counts (the rule of the Usage's emails_sent, ADR 0248).
func (m *Telemetry) countEmail(ctx context.Context, rule predicate.OutboundMessage, since, until time.Time) (int, error) {
	return m.ent.OutboundMessage.Query().Where(
		outboundmessage.ChannelEQ(channels.Email), rule, outboundmessage.SentAtGTE(since), outboundmessage.SentAtLTE(until),
	).Count(ctx)
}

// EmailFigures are the exact counts of email messages of the last 30 days that the Staff console
// shows beside each other: those a provider accepted, and those that ended Unconfirmed, which
// are never counted as accepted (GLOSSARY: Unconfirmed).
type EmailFigures struct {
	Accepted    int
	Unconfirmed int
}

// EmailFigures reads the exact email counts of the Telemetry report's window, ending now: the
// counts the report is built from, so the Staff console and the report never disagree.
func (m *Telemetry) EmailFigures(ctx context.Context) (EmailFigures, error) {
	return m.emailFigures(ctx, m.now())
}

// figureQueries keeps the first error of a run of reads, so readFigures reads top to bottom.
type figureQueries struct{ err error }

func (q *figureQueries) count(n int, err error) int {
	q.err = cmp.Or(q.err, err)
	return n
}

func (q *figureQueries) exists(ok bool, err error) bool {
	q.err = cmp.Or(q.err, err)
	return ok
}
