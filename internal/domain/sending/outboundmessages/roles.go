package outboundmessages

import (
	"cmp"
	"time"

	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/frequencycap"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/domain/sending/trackingdomains"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
)

// Routing resolves the Integration and its Channel's sender and records provider refusal.
type Routing struct {
	senders        Senders
	bots           TelegramBots
	phones         PhoneSenders
	integrations   *integrations.Module
	sendingDomains *sendingdomains.Module
	standing       *integrations.Standing
}

// NewRouting builds send routes. A nil bots or phones means those Channels have no sender.
func NewRouting(senders Senders, bots TelegramBots, phones PhoneSenders, sendersModule *integrations.Module, domains *sendingdomains.Module, standing *integrations.Standing) *Routing {
	return &Routing{senders: senders, bots: bots, phones: phones, integrations: sendersModule, sendingDomains: domains, standing: standing}
}

// Links chooses the host of message links and instruments tracked links.
type Links struct {
	startLinks      *integrations.StartLinks
	tracker         *messagetoken.Tracker
	trackingDomains *trackingdomains.Module
}

// NewLinks builds message links. A nil tracker disables tracked links and marketing sends.
func NewLinks(tracker *messagetoken.Tracker, domains *trackingdomains.Module, startLinks *integrations.StartLinks) *Links {
	return &Links{tracker: tracker, trackingDomains: domains, startLinks: startLinks}
}

// Claims supplies the transaction, lease and capacity for claiming and handing over messages.
type Claims struct {
	bus      *events.Bus
	caps     *frequencycap.Module
	limits   *providerlimit.Module
	buckets  *providerlimit.Buckets
	sendCaps providerlimit.SendCaps
	lease    time.Duration
	now      func() time.Time
	wait     SlotWait
}

// Config controls claim leases and whether Workspace Send caps apply.
type Config struct {
	SendCaps providerlimit.SendCaps
	// Lease is how long a pending claim blocks other attempts. Zero uses DefaultLease.
	Lease time.Duration
	// Wait waits for a send's slot under a rate per second. Nil waits on the process's clock.
	Wait SlotWait
}

// NewClaims builds the capacity and claim policy at the Instance clock.
func NewClaims(bus *events.Bus, caps *frequencycap.Module, limits *providerlimit.Module, cfg Config, now func() time.Time) *Claims {
	wait := cfg.Wait
	if wait == nil {
		wait = sleep
	}
	return &Claims{
		bus: bus, caps: caps, limits: limits, buckets: providerlimit.NewBuckets(bus.WithinAuditTx, now),
		sendCaps: cfg.SendCaps, lease: cmp.Or(cfg.Lease, DefaultLease), now: now, wait: wait,
	}
}

// Recipients checks the suitability and tracking consent of each Destination.
type Recipients struct {
	eligibility *eligibility.Module
	contacts    *contacts.Module
	chats       *bindings.Chats
	consents    *engagementtracking.Module
}

// NewRecipients builds the recipient checks and address resolution.
func NewRecipients(people *contacts.Module, chats *bindings.Chats, consents *engagementtracking.Module) *Recipients {
	return &Recipients{eligibility: eligibility.New(), contacts: people, chats: chats, consents: consents}
}

// TestDelivery delivers test emails and manages their provider receipts.
type TestDelivery struct {
	system     messaging.EmailSender
	testBudget TestSendBudget
	users      *users.Module
	testNow    func() time.Time
}

// NewTestDelivery builds test delivery. A nil system disables fallback to the System sender,
// and a nil budget leaves that sender uncapped.
func NewTestDelivery(system messaging.EmailSender, budget TestSendBudget, accounts *users.Module, now func() time.Time) *TestDelivery {
	return &TestDelivery{system: system, testBudget: budget, users: accounts, testNow: now}
}

// WorkspacePolicy governs Workspace holds and whether marketing email may be armed.
type WorkspacePolicy struct {
	holds                          *holds.Holds
	workspaces                     *workspaces.Module
	consentAsked                   workspaces.ConsentAsked
	lockTwoFactorOnMarketingArming bool
}

// NewWorkspacePolicy builds the Workspace checks that apply to Outbound send.
func NewWorkspacePolicy(restrictions *holds.Holds, spaces *workspaces.Module, consentAsked workspaces.ConsentAsked, lockTwoFactorOnMarketingArming bool) *WorkspacePolicy {
	return &WorkspacePolicy{
		holds: restrictions, workspaces: spaces, consentAsked: consentAsked,
		lockTwoFactorOnMarketingArming: lockTwoFactorOnMarketingArming,
	}
}
