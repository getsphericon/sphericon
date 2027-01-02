// Package entityaccess enforces rule 5 of REVIEW.md for reads and writes (ADR 0102, ADR 0194).
//
// Reads follow the dependency order, including query builders, edge loads and references to the
// generated entity packages (read.go). The Workspace row is the tenant root; the Workspace erase
// may use its scoped delete builders for Edition tables.
//
// Only the owner writes a table (ADR 0102): `owners` names, for each ent entity, the package that
// owns its table, and a write to the entity from any other package of the module is a finding. A
// write to an entity the map does not name is a finding too, so a new entity names its owner in the
// change that adds it (a test checks the map against ent/schema). What a call does is the generator's
// to say, not a name's: the manifest of roles of the ent package (ent/template/roles.tmpl, read
// through entx) gives every method the analyzer asks about its role and every type its kind and
// entity. A write is a call of a method whose role starts a write (a create, an update, a delete, an
// upsert, a move of the soft-delete mixins or of a Versioned definition's store), counted once
// per receiver chain: `Create().OnConflictColumns(...)` is one write. A generic function instantiated
// with a type whose kind builds a write (`stepOf[*scoped.TagScopedDelete]`) writes that type's entity
// where it is instantiated. The moves of `scoped.VersionedStore` carry on a write already started: the
// store is the owner's <N>VersionedStore, bound by the owner (counted there) and handed to the lifecycle in
// internal/domain/orchestration/versioneddefinition.
//
// Apart from those, a selector of a Workspace-owned entity on an *ent.Client or an *ent.Tx is
// refused in every package and file, test code included (rawclient.go, ADR 0242). The rest below
// reads product code only. Generated code (ent/) and test code are not read: test files and the test
// harness (internal/testhelper, which only tests import).
//
// The Workspace erase (ADR 0110) is the one writer of a Workspace-owned table besides its owner: the
// rows of a Workspace past its deletion window have no rule of an owner left to keep, so
// internal/usecase/workspacedeletion deletes them directly. It may only remove, and only through the
// scoped wrappers, which exist for the Workspace-owned entities alone: a method of a wrapper that
// starts a scoped delete (Delete, Purge and their OneID forms), or a generic function instantiated
// with a scoped delete builder.
//
// An entry point is a driver of the statement of the tiers (tools/analyzers/tier): a handler of any
// surface, an MCP tool, a job or an event subscriber, a command. It receives input and calls a domain
// module or a use case; it owns no table, so every write there is a finding, worded for the entry
// point. The HTTP handlers (tier.IsHandler) do not read through ent either: a call of a method whose
// role starts a read (Get, a Query method, the scoped client's Workspace) is a finding there, and the
// read goes into the module that owns the entity. The other entry points may
// read. Nor does such a handler open a transaction (a method of the events bus that hands a callback
// the transaction's client or a scope on it, the Within… methods): the module does. The wiring (the router in internal/server included) is no entry point: a write there is any
// other package's, refused unless the package owns the table.
package entityaccess

import (
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/getsphericon/sphericon/tools/analyzers/analysisx"
	"github.com/getsphericon/sphericon/tools/analyzers/entx"
	"github.com/getsphericon/sphericon/tools/analyzers/rule"
	"github.com/getsphericon/sphericon/tools/analyzers/tier"
)

// eventsPath is the package of the events bus, whose Within… methods open a transaction (opensTx).
const eventsPath = tier.Module + "internal/infra/events"

// segmentsPath is the package of the segments module, which owns several tables.
const segmentsPath = "internal/domain/contacts/segments"

// automationsPath is the package of the automations module, which owns several tables.
const automationsPath = "internal/domain/orchestration/automations"

// broadcastsPath is the package of the broadcasts module, which owns several tables.
const broadcastsPath = "internal/domain/orchestration/broadcasts"

// ordersPath owns Orders, their financial inputs and their movements.
const ordersPath = "internal/domain/contacts/orders"

// rulesPath is the package of the rules module, which owns several tables.
const rulesPath = "internal/domain/orchestration/rules"

const onsiteFormsPath = "internal/domain/orchestration/onsiteforms"

// seriesPath owns the Broadcast series, what each has seen of its feed and what its occurrences came to.
const seriesPath = "internal/domain/orchestration/series"

// workspaceResultsPath owns the Results list and the Result credits.
const workspaceResultsPath = "internal/domain/orchestration/workspaceresults"

// notifiesPath is the package of the notifies module, which owns the Notify table.
const notifiesPath = "internal/domain/orchestration/notifies"

// attentionObservationPath owns the Needs attention observation the webhooks diff.
const attentionObservationPath = "internal/domain/insights/attentionobservation"

// webhookEndpointsPath owns webhook subscriptions and delivery.
const webhookEndpointsPath = "internal/domain/orchestration/webhookendpoints"

// workspacesPath is the package of the workspaces module, which owns the Workspace and the settings
// beside it.
const workspacesPath = "internal/domain/identity/workspaces"

// connectionsPath is the module of the Connections and of their streams, topics and Sync runs.
const connectionsPath = "internal/domain/sending/connections"

// adSpendPath owns the rows of ad spend, the entries made by hand and the loads of files.
const adSpendPath = "internal/domain/sending/adspend"

// owners names, for each ent entity, the package that owns its table: the only one that writes it
// (ADR 0102). A domain module owns the tables of its domain; the infrastructure owns the few that
// belong to no domain (the Events of the bus, the Login throttle's attempts, the schema state the
// migrations keep); a hook package owns the log it keeps; the Enterprise Edition owns its own.
var owners = map[string]string{
	"APIToken":                      "internal/domain/identity/apitokens",
	"AdAudience":                    "internal/domain/sending/adaudiences",
	"AdSpend":                       adSpendPath,
	"AdSpendEntry":                  adSpendPath,
	"AdSpendLoad":                   adSpendPath,
	"AdSpendReading":                "internal/domain/sending/adspendreadings",
	"AuditEntry":                    "ee/domain/insights/auditentries",
	"AuthAttempt":                   "internal/infra/throttle",
	"Automation":                    automationsPath,
	"AutomationAuthor":              automationsPath,
	"AutomationRun":                 automationsPath,
	"AutomationSkippedEntry":        automationsPath,
	"AutomationOccurrenceCursor":    automationsPath,
	"AutomationStepRecord":          automationsPath,
	"AutomationVersion":             automationsPath,
	"Binding":                       "internal/domain/contacts/bindings",
	"BootstrapSpend":                "internal/domain/identity/apitokens",
	"BrandKit":                      "internal/domain/content/brandkits",
	"Broadcast":                     broadcastsPath,
	"BroadcastAuthor":               broadcastsPath,
	"BroadcastRecipient":            broadcastsPath,
	"BroadcastSeries":               seriesPath,
	"BroadcastSeriesAuthor":         seriesPath,
	"BroadcastSeriesCursor":         seriesPath,
	"BroadcastSeriesOccurrence":     seriesPath,
	"BroadcastSeriesSeenItem":       seriesPath,
	"BroadcastSeriesVersion":        seriesPath,
	"BroadcastVariant":              broadcastsPath,
	"CapturedMessage":               "internal/domain/sending/capturedmessages",
	"Confirmation":                  "internal/domain/contacts/confirmations",
	"ConsentRecord":                 "internal/domain/identity/consentrecords",
	"ConsentStamp":                  "internal/domain/contacts/consentstamps",
	"Connection":                    connectionsPath,
	"ConnectionImportStream":        connectionsPath,
	"ConnectionSubscriber":          "internal/domain/sending/connectionsubscribers",
	"ConnectionSyncRun":             connectionsPath,
	"ConnectionLimiter":             "internal/domain/sending/providerlimit",
	"IntegrationLimiter":            "internal/domain/sending/providerlimit",
	"ConnectionProviderState":       connectionsPath,
	"ConnectionSystemState":         connectionsPath,
	"ConnectionTopicSubscription":   connectionsPath,
	"ProviderOAuthAttempt":          connectionsPath,
	"Contact":                       "internal/domain/contacts/contacts",
	"ContactDate":                   "internal/domain/contacts/contacts",
	"ContactImport":                 "internal/domain/contacts/contactimports",
	"ContactImportChunk":            "internal/domain/contacts/contactimports",
	"ContactImportReportRow":        "internal/domain/contacts/contactimports",
	"ContactSource":                 "internal/domain/contacts/contactsources",
	"ContactTag":                    "internal/domain/contacts/contacts",
	"ControlGroupPeriod":            "internal/domain/contacts/eligibility",
	"CustomField":                   "internal/domain/contacts/contacts",
	"DealTurn":                      ordersPath,
	"DefaultSendCap":                "internal/domain/identity/suspension",
	"DownloadLink":                  "internal/domain/identity/downloadlinks",
	"EmailChangeRecovery":           "internal/domain/identity/users",
	"EmailTemplate":                 "internal/domain/content/emailtemplates",
	"EmailTemplateAuthor":           "internal/domain/content/emailtemplates",
	"EmailTemplateTransactionalUse": "internal/domain/content/emailtemplates",
	"EngagementTrackingConsent":     "internal/domain/contacts/engagementtracking",
	"Event":                         "internal/infra/events",
	"EventSource":                   "internal/domain/contacts/eventsources",
	"EventSourceIdentify":           "internal/domain/contacts/eventsources",
	"EventSourceInput":              "internal/domain/contacts/eventsources",
	"EventSourceKey":                "internal/domain/contacts/eventsources",
	"EventJournalEntry":             "internal/infra/events",
	"TrackingAttempt":               "internal/infra/trackingattempts",
	"EventReceipt":                  "internal/infra/events",
	"FrequencyCap":                  "internal/domain/sending/frequencycap",
	"AnalyticsRemoval":              "internal/domain/insights/analyticsstore",
	"FrequencyCount":                "internal/domain/sending/frequencycap",
	"TemplateHold":                  "internal/domain/sending/templateholds",
	"HeldOrderEvent":                ordersPath,
	"Hold":                          "internal/domain/sending/holds",
	"IdempotencyKey":                "internal/domain/identity/idempotencykeys",
	"IdentitySecret":                "internal/domain/contacts/identitytokens",
	"Image":                         "internal/domain/content/images",
	"InstanceAuditEntry":            "internal/domain/instance/instanceauditentries",
	"InstanceState":                 "internal/domain/instance/instancestates",
	"Integration":                   "internal/domain/sending/integrations",
	"WhatsAppUserKey":               "internal/domain/contacts/whatsappkeys",
	"IntegrationProviderState":      "internal/domain/sending/integrations",
	"IntegrationKeyRotation":        "internal/domain/sending/integrations",
	"Invitation":                    "internal/domain/identity/invitations",
	"InvitationWorkspace":           "internal/domain/identity/invitations",
	"InvitedAddress":                "internal/domain/identity/invitations",
	"JoinDomain":                    "internal/domain/identity/joindomains",
	"KnownHost":                     "internal/domain/sending/knownhosts",
	"JoinLink":                      "internal/domain/identity/joinlinks",
	"Membership":                    "internal/domain/identity/memberships",
	"Organization":                  "internal/domain/identity/organizations",
	"OrganizationDeletionBlock":     "internal/domain/identity/organizations",
	"OrganizationHold":              "internal/domain/sending/holds",
	"OrganizationAuditEntry":        "internal/domain/identity/organizationaudit",
	"OrganizationIdempotencyKey":    "internal/domain/identity/idempotencykeys",
	"OrganizationRole":              "internal/domain/identity/organizations",
	"OrganizationStanding":          "internal/domain/identity/organizationfeed",
	"OrganizationToken":             "internal/domain/identity/organizationtokens",
	"OAuthClient":                   "internal/domain/identity/oauthclients",
	"OAuthCode":                     "internal/domain/identity/oauthclients",
	"OrganizationOAuthCode":         "internal/domain/identity/oauthclients",
	"OrganizationOAuthRefreshToken": "internal/domain/identity/organizationtokens",
	"OAuthRefreshToken":             "internal/domain/identity/apitokens",
	"OnsiteForm":                    onsiteFormsPath,
	"OnsiteFormVersion":             onsiteFormsPath,
	"OnsiteFormDailyFigures":        onsiteFormsPath,
	"OnsiteFormDailyStepFigures":    onsiteFormsPath,
	"OnsiteFormAuthor":              onsiteFormsPath,
	"Order":                         ordersPath,
	"ResultCredit":                  workspaceResultsPath,
	"ResultRecount":                 workspaceResultsPath,
	"OrderFact":                     ordersPath,
	"OrderFactIdentity":             ordersPath,
	"OrderReport":                   ordersPath,
	"OrderMovement":                 ordersPath,
	"OutboundMessage":               "internal/domain/sending/outboundmessages",
	"Passkey":                       "internal/domain/identity/passkeys",
	"PasskeyChallenge":              "internal/domain/identity/passkeys",
	"PendingSignup":                 "internal/domain/identity/users",
	"PrivateRelayRange":             "internal/domain/sending/privaterelayranges",
	"RecipientDomain":               "internal/domain/sending/mailboxproviders",
	"RecoveryCode":                  "internal/domain/identity/secondfactors",
	"Rule":                          rulesPath,
	"RuleAuthor":                    rulesPath,
	"RuleFiring":                    rulesPath,
	"Notify":                        notifiesPath,
	"RuleVersion":                   rulesPath,
	"RuleVersionTrigger":            rulesPath,
	"SchemaState":                   "internal/infra/db",
	"SecondFactor":                  "internal/domain/identity/secondfactors",
	"Segment":                       segmentsPath,
	"SegmentAuthor":                 segmentsPath,
	"SegmentVersion":                segmentsPath,
	"SegmentErasure":                "internal/domain/contacts/bulkerasure",
	"SegmentErasureCandidate":       "internal/domain/contacts/bulkerasure",
	"SendCapLimiter":                "internal/domain/sending/providerlimit",
	"SendingDomain":                 "internal/domain/sending/sendingdomains",
	"SendingDomainEnvelope":         "internal/domain/sending/sendingdomains",
	"SendingWindow":                 "internal/domain/sending/sendingwindow",
	"ServiceCredential":             "ee/domain/identity/servicecredentials",
	"SignupItem":                    "internal/domain/identity/signupitems",
	"SignupItemVersion":             "internal/domain/identity/signupitems",
	"SignupSurveyResponse":          "internal/domain/identity/signupsurveyresponses",
	"SignUpSetting":                 "internal/domain/identity/signupswitch",
	"StaffInvitation":               "internal/domain/identity/staffmembers",
	"StaffMember":                   "internal/domain/identity/staffmembers",
	"StartToken":                    "internal/domain/contacts/bindings",
	"BusinessEventDelivery":         "internal/domain/sending/businesseventdeliveries",
	"Suppression":                   "internal/domain/contacts/suppressions",
	"Tag":                           "internal/domain/contacts/tags",
	"Topic":                         "internal/domain/contacts/topics",
	"TestSendReceipt":               "internal/domain/sending/outboundmessages",
	"TrackedLink":                   "internal/domain/sending/outboundmessages",
	"TrackingDomain":                "internal/domain/sending/trackingdomains",
	"TrackingHostChange":            "internal/domain/sending/trackinghostchanges",
	"Unsubscribe":                   "internal/domain/contacts/unsubscribes",
	"Usage":                         "ee/domain/insights/usages",
	"User":                          "internal/domain/identity/users",
	"UserIdentity":                  "internal/domain/identity/users",
	"UserTombstone":                 "internal/domain/identity/usertombstones",
	"Visitor":                       "internal/domain/contacts/visitors",
	"WarehouseFeed":                 "internal/domain/insights/warehousefeeds",
	"WarehouseFeedTable":            "internal/domain/insights/warehousefeeds",
	"AttentionBaseline":             attentionObservationPath,
	"AttentionItem":                 attentionObservationPath,
	"WebhookEndpoint":               webhookEndpointsPath,
	"WebhookAttempt":                webhookEndpointsPath,
	"WebhookDelivery":               webhookEndpointsPath,
	"WebhookEndpointHealth":         webhookEndpointsPath,
	"WebhookEndpointExcludedToken":  webhookEndpointsPath,
	"Workspace":                     workspacesPath,
	"WorkspaceStanding":             workspacesPath,
	"WorkspaceResult":               workspaceResultsPath,
}

// Owners returns a copy of the ownership map: each ent entity and the package that owns its table.
func Owners() map[string]string { return maps.Clone(owners) }

// eraser is the Workspace erase, which removes a Workspace-owned table's rows whoever owns it (ADR 0110).
const eraser = "internal/usecase/workspacedeletion"

// Analyzer reports writes outside the owner and reads outside the dependency order.
var Analyzer = &analysis.Analyzer{
	Name:      "entityaccess",
	Doc:       "checks writes to ent tables against their owners and reads against the dependency order",
	Requires:  []*analysis.Analyzer{inspect.Analyzer},
	FactTypes: []analysis.Fact{(*entx.WorkspaceOwned)(nil)},
	Run:       run,
}

// checker holds what a package's findings depend on: its path, whether it is an entry point and
// whether it is an API surface's handlers.
type checker struct {
	pass      *analysis.Pass
	path      string
	entry     bool
	reads     bool
	erase     bool
	checked   map[string]bool
	diagnosed map[readSite]bool
}

func run(pass *analysis.Pass) (any, error) {
	entx.ExportWorkspaceOwned(pass)
	path := pass.Pkg.Path()
	if !strings.HasPrefix(path, tier.Module) {
		return nil, nil
	}
	insp, err := analysisx.Inspector(pass)
	if err != nil {
		return nil, err
	}
	checker{pass: pass, path: path}.rawClient(insp)
	if tier.IsTestOrGenerated(path) {
		return nil, nil
	}
	c := checker{
		pass: pass, path: path, entry: tier.IsDriver(path), reads: tier.IsHandler(path), erase: tier.In(path, eraser),
		checked: make(map[string]bool), diagnosed: make(map[readSite]bool),
	}
	skip := analysisx.SkippedFiles(pass)
	for fileCur, file := range analysisx.Files(insp) {
		if skip(file.Pos()) {
			continue
		}
		for cur := range fileCur.Preorder((*ast.CallExpr)(nil), (*ast.Ident)(nil)) {
			switch n := cur.Node().(type) {
			case *ast.CallExpr:
				c.call(n)
				c.readBuilder(cur, pass.TypesInfo.TypeOf(n))
			case *ast.Ident:
				c.readIdent(cur, n)
				if instance, ok := pass.TypesInfo.Instances[n]; ok {
					c.instance(n, instance)
				}
			}
		}
	}
	return nil, nil
}

func (c checker) call(call *ast.CallExpr) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return
	}
	if c.reads && opensTx(c.pass.TypesInfo, sel) {
		c.report(call.Pos(),
			"a handler opens a transaction ("+sel.Sel.Name+" on the events bus) and holds logic a domain module owns",
			"move the transaction and what runs in it into the domain module and call that module from here")
		return
	}
	fn, named, ok := entx.Method(c.pass.TypesInfo, sel)
	if !ok {
		return
	}
	role := entx.RoleOf(named, sel.Sel.Name)
	if c.reads && role == entx.Read {
		what := entx.EntityOf(named)
		if what == "" {
			what = named.Obj().Name()
		}
		c.report(call.Pos(),
			"a handler reads through ent ("+sel.Sel.Name+" on "+what+") instead of asking a domain module",
			"give the domain module that owns the read a function for it (a Get or the operation's own read) and call that from here")
		return
	}
	if role != entx.Start || chainStartsWrite(c.pass.TypesInfo, sel.X) {
		return
	}
	if c.erase && entx.KindOf(named) == entx.Wrapper && entx.ResultKind(fn) == entx.ScopedDelete {
		return
	}
	entity := entx.EntityOf(named)
	c.write(call.Pos(), sel.Sel.Name+" on "+entity, entity)
}

// instance reads an instantiation of a generic function or type: a type argument that is an ent
// write builder makes it a write of that builder's entity.
func (c checker) instance(id *ast.Ident, inst types.Instance) {
	for t := range inst.TypeArgs.Types() {
		named, ok := entx.Named(t)
		if !ok {
			continue
		}
		kind := entx.KindOf(named)
		if !kind.Builds() {
			continue
		}
		if c.erase && kind == entx.ScopedDelete {
			return
		}
		c.write(id.Pos(), id.Name+" with "+named.Obj().Name(), entx.EntityOf(named))
		return
	}
}

// write reports a write to entity, worded by what is: how it writes, made by the package checked.
func (c checker) write(pos token.Pos, what, entity string) {
	if c.entry {
		c.report(pos,
			"an entry point writes through ent ("+what+") and holds logic a domain module owns",
			"move the write into the domain module that owns "+entity+" and call that module from here")
		return
	}
	owner, ok := owners[entity]
	if !ok {
		c.report(pos,
			"a write to "+entity+" ("+what+"), an entity the ownership map names no owner of",
			"add "+entity+" to owners in tools/analyzers/entityaccess with the domain module that owns its table")
		return
	}
	if tier.In(c.path, owner) {
		return
	}
	pkg := strings.TrimPrefix(c.path, tier.Module)
	c.report(pos,
		pkg+" writes "+entity+" ("+what+"), a table "+owner+" owns",
		"give "+owner+" a function that makes the write and call it from here (ADR 0102: only the owner writes a table)")
}

func (c checker) report(pos token.Pos, what, fix string) {
	rule.Report(c.pass, pos, 5, what, fix)
}

// opensTx reports whether the selector names a method of the events bus that opens a transaction:
// one that takes a callback handed a type of the ent package (the transaction's client, a scope on
// it or the Workspace lock's scope), whatever the method is called.
func opensTx(info *types.Info, sel *ast.SelectorExpr) bool {
	fn, ok := info.Uses[sel.Sel].(*types.Func)
	if !ok || fn.Signature().Recv() == nil || fn.Pkg() == nil || fn.Pkg().Path() != eventsPath {
		return false
	}
	for p := range fn.Signature().Params().Variables() {
		callback, ok := p.Type().Underlying().(*types.Signature)
		if !ok {
			continue
		}
		for q := range callback.Params().Variables() {
			if _, ok := entx.Named(q.Type()); ok {
				return true
			}
		}
	}
	return false
}

// chainStartsWrite reports whether the receiver chain already holds a call that starts a write, so
// that `Create().OnConflict...` and `VersionedStore().CompareAndSwap(...)` are one finding each, and an upsert on
// a builder variable is another.
func chainStartsWrite(info *types.Info, e ast.Expr) bool {
	for sel := range entx.Chain(e) {
		if _, named, ok := entx.Method(info, sel); ok && entx.RoleOf(named, sel.Sel.Name) == entx.Start {
			return true
		}
	}
	return false
}
