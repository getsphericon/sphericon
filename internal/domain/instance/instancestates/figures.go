package instancestates

import (
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/apitoken"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/connection"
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
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// figures are the facts about the whole Instance a Telemetry report summarizes (ADR 0032), read from
// core tables only: never from an Enterprise Usage snapshot, which a plain install does not have.
// The counts are exact; the report rounds them (buildReport), and nothing here names a Workspace
// or a person.
type figures struct {
	// State is the Instance state row: its Instance id and when the Instance first started.
	State *ent.InstanceState
	// Workspaces is the number of live Workspaces.
	Workspaces int
	// Contacts is the number of Contacts with an email address in live Workspaces.
	Contacts int
	// EmailsSent is the number of email messages a provider accepted since the start of the window,
	// Captured ones excluded (ADR 0248).
	EmailsSent int
	// EmailsUnconfirmed is the number of email messages that ended Unconfirmed since the start of the
	// window, Captured ones excluded (ADR 0245). The Telemetry report does not carry it (ADR 0032).
	EmailsUnconfirmed int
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
	// Providers is the providers of the kept Integrations, each once.
	Providers []providers.Provider
	// PostgresMajor is the major version of the database server.
	PostgresMajor int
}

// readFigures reads the figures of the whole Instance as of now: "recent" figures start at the
// start of the window, now less reportWindow. It creates the Instance state row on the first
// start, like Ensure. The Telemetry report and the Staff console's email figures both read it.
func (m *Module) readFigures(ctx context.Context, now time.Time) (figures, error) {
	since := now.Add(-reportWindow)
	client := m.ent
	row, err := m.Ensure(ctx)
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
	f.EmailsSent = q.count(m.countEmail(ctx, handedover.Counted(), since, now))
	f.EmailsUnconfirmed = q.count(m.countEmail(ctx, outboundmessage.And(outboundmessage.DeliveryStateEQ(deliverystate.Unconfirmed), outboundmessage.Captured(false)), since, now))
	f.UsedBroadcasts = q.exists(client.Broadcast.Query().
		Where(broadcast.SendStateEQ(sendstate.Sent), broadcast.SentAtGTE(since)).Exist(ctx))
	f.AutomationsActive = q.exists(client.Automation.Query().Where(automation.ActivityStateEQ(definitionstate.ActivityStateActive)).Exist(ctx))
	f.UsedTracker = q.exists(client.Visitor.Query().Where(visitor.LastSeenAtGTE(since)).Exist(ctx))
	f.UsedExternalAPI = q.exists(client.ApiToken.Query().Where(apitoken.LastUsedAtGTE(since)).Exist(ctx))
	f.WebhooksConfigured = q.exists(client.WebhookEndpoint.Query().Exist(ctx))
	// The providers in use are those of kept Integrations: a deleted one is not set up (ADR 0099).
	var inUse []providers.Provider
	err = client.Integration.Query().Where(integration.DiscardedAtIsNil()).Unique(true).Select(integration.FieldProvider).Scan(ctx, &inUse)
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
	f.Providers = append(f.Providers, inUse...)
	// A generic email sender is reported as the kind of its account: SES, or an SMTP relay for any
	// other Provider, which sends through one.
	var accounts []providers.ID
	err = client.Connection.Query().
		Where(connection.HasIntegrationsWith(integration.DiscardedAtIsNil(), integration.ChannelEQ(channels.Email))).
		Unique(true).Select(connection.FieldProviderID).Scan(ctx, &accounts)
	if err != nil {
		return figures{}, err
	}
	for _, account := range accounts {
		kind := providers.SMTP
		if named, ok := account.Named(); ok && named == providers.SES {
			kind = providers.SES
		}
		if !slices.Contains(f.Providers, kind) {
			f.Providers = append(f.Providers, kind)
		}
	}
	return f, nil
}

// countEmail counts the email messages matching rule whose sent_at is in the window from since to
// until. sent_at is stamped when a message ends, Unconfirmed included, so one window column serves
// both counts (the rule of the Usage's emails_sent, ADR 0248).
func (m *Module) countEmail(ctx context.Context, rule predicate.OutboundMessage, since, until time.Time) (int, error) {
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
// figures the report is built from, so the console and the report never disagree.
func (m *Module) EmailFigures(ctx context.Context) (EmailFigures, error) {
	f, err := m.readFigures(ctx, m.now())
	if err != nil {
		return EmailFigures{}, err
	}
	return EmailFigures{Accepted: f.EmailsSent, Unconfirmed: f.EmailsUnconfirmed}, nil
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
