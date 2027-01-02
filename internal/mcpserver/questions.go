package mcpserver

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/samber/lo"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	apiauth "github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/contenthosts"
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// approvalRule is how an operation that sends asks a person (ADR 0365).
type approvalRule struct {
	// question words what the person approves. An error is why the call could not send at all: the
	// agent gets it and nobody is asked.
	question func(ctx context.Context, c *call) (question, error)
	// oneAddress is set for a message to one address, which a Persistent approval covers.
	oneAddress bool
	// beyondOneAddress, when set, reports a call that goes to more than that address, which a Persistent
	// approval does not cover.
	beyondOneAddress func(args map[string]any) bool
	// free, when set, reports a call that needs no Approval.
	free func(ctx context.Context, args map[string]any) bool
	// whenHeld is set when the module that owns the write says whether it needs one (kernel/approval).
	whenHeld bool
}

// approvalRules are the operations that ask, by the contract's operationId. A send-class operation
// that is not here asks in general words (approvalOf), so a new one is never sent unasked.
var approvalRules = map[string]*approvalRule{
	"EmailBroadcasts_schedule":    {question: scheduleQuestion("email", "/email-broadcasts/", pagelinks.WorkspacesWorkspaceIdEmailBroadcastsBroadcastIdEdit)},
	"SmsBroadcasts_schedule":      {question: scheduleQuestion("SMS", "/sms-broadcasts/", pagelinks.WorkspacesWorkspaceIdSmsBroadcastsBroadcastIdEdit)},
	"TelegramBroadcasts_schedule": {question: scheduleQuestion("Telegram", "/telegram-broadcasts/", pagelinks.WorkspacesWorkspaceIdTelegramBroadcastsBroadcastIdEdit)},
	"WhatsappBroadcasts_schedule": {question: scheduleQuestion("WhatsApp", "/whatsapp-broadcasts/", pagelinks.WorkspacesWorkspaceIdWhatsappBroadcastsBroadcastIdEdit)},
	"Automations_publish":         {question: publishAutomationQuestion},
	"Rules_publish":               {question: publishRuleQuestion},
	// A series sends on its own from then on, so its question is a Publish's with a Broadcast's facts.
	"EmailBroadcastSeries_publish":    {question: publishSeriesQuestion("email", "/email-broadcast-series/", pagelinks.WorkspacesWorkspaceIdEmailBroadcastSeriesBroadcastSeriesIdEdit)},
	"SmsBroadcastSeries_publish":      {question: publishSeriesQuestion("SMS", "/sms-broadcast-series/", pagelinks.WorkspacesWorkspaceIdSmsBroadcastSeriesBroadcastSeriesIdEdit)},
	"TelegramBroadcastSeries_publish": {question: publishSeriesQuestion("Telegram", "/telegram-broadcast-series/", pagelinks.WorkspacesWorkspaceIdTelegramBroadcastSeriesBroadcastSeriesIdEdit)},
	"WhatsappBroadcastSeries_publish": {question: publishSeriesQuestion("WhatsApp", "/whatsapp-broadcast-series/", pagelinks.WorkspacesWorkspaceIdWhatsappBroadcastSeriesBroadcastSeriesIdEdit)},
	"Emails_send":                     {question: emailQuestion, oneAddress: true, beyondOneAddress: hasCopies, whenHeld: true},
	"ConfirmationRequests_create":     {question: confirmationQuestion, oneAddress: true},
	"EmailBroadcasts_testSend":        {question: testSendQuestion("email", "/email-broadcasts/", "email", pagelinks.WorkspacesWorkspaceIdEmailBroadcastsBroadcastIdEdit), oneAddress: true, free: toOwnAddress},
	"SmsBroadcasts_testSend":          {question: testSendQuestion("SMS", "/sms-broadcasts/", "phone", pagelinks.WorkspacesWorkspaceIdSmsBroadcastsBroadcastIdEdit), oneAddress: true},
	"Templates_update":                {question: templateQuestion, oneAddress: true, whenHeld: true},
	// A change of an Organization asks each time: no Persistent approval covers it (ADR 0412).
	"OrganizationWorkspaces_create": {question: createWorkspaceQuestion},
	"OrganizationWorkspaces_update": {question: renameWorkspaceQuestion},
	"OrganizationPeople_invite":     {question: inviteQuestion},
	"OrganizationPeople_changeRole": {question: changeRoleQuestion},
	"OrganizationPeople_deactivate": {question: deactivateQuestion},
}

// withdrawals are the send-class operations that only stop mail: they ask nobody.
var withdrawals = []string{"EmailBroadcasts_unschedule", "SmsBroadcasts_unschedule", "TelegramBroadcasts_unschedule", "WhatsappBroadcasts_unschedule"}

// approvalOf is how the operation asks; nil when it needs no Approval.
func approvalOf(id string, effect effect) *approvalRule {
	if rule, ok := approvalRules[id]; ok {
		return rule
	}
	if effect != effectSend || slices.Contains(withdrawals, id) {
		return nil
	}
	return &approvalRule{question: func(_ context.Context, c *call) (question, error) {
		return question{act: "An agent asks to run " + c.op.tool.Name + ", which sends."}, nil
	}}
}

// question is what a person is asked to approve. A client may fold all but its first three lines, so
// the act and what it does come first and the page last.
type question struct {
	act   string   // the act and its object, a sentence
	facts []string // a line each, the weightier first
	page  string   // where the frontend shows it; empty when no page does
	// shown names the state the question was read from (its revisions): an answer does not hold once
	// another is current.
	shown string
}

// text is the question as the client shows it.
func (q question) text() string {
	lines := append([]string{q.act}, q.facts...)
	if q.page != "" {
		lines = append(lines, "In Sphericon: "+q.page)
	}
	return strings.Join(append(lines, "Allow it this once?"), "\n")
}

// review is what the reviews of a Broadcast, an Automation's draft and a Rule's draft share.
type review struct {
	Revision       int64 `json:"revision"`
	SegmentVersion int64 `json:"segmentVersion"` // the audience Recipients counts, which Schedule pins
	Recipients     *int  `json:"recipients"`
	Hosts          []struct {
		Host string `json:"host"`
		New  bool   `json:"new"`
	} `json:"hosts"`
	Refusals []struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"refusals"`
	Authors []author `json:"authors"`
}

// author is who wrote a change a review lists (ADR 0132), by the names of it.
type author struct {
	User   namedOnly `json:"user"`
	Token  namedOnly `json:"token"`
	Client namedOnly `json:"client"`
}

type namedOnly struct {
	Name string `json:"name"`
}

// text is the author in words: a User, a token, an Agent connection's client or a Personal token with
// their User. The client named itself, so each name is quoted.
func (a author) text() string {
	through := cmp.Or(a.Client.Name, a.Token.Name)
	switch {
	case through == "":
		return quoted(a.User.Name)
	case a.User.Name == "":
		return "the token " + quoted(through)
	}
	return quoted(through) + " for " + quoted(a.User.Name)
}

// shownAuthors is how many authors a question names; it counts the rest.
const shownAuthors = 10

// changedBy is the line on the authors of what a Publish makes live; none when nothing was changed.
func (r review) changedBy() []string {
	if len(r.Authors) == 0 {
		return nil
	}
	names := lo.Map(r.Authors[:min(len(r.Authors), shownAuthors)], func(a author, _ int) string { return a.text() })
	line := "Changed by: " + strings.Join(names, ", ")
	if more := len(r.Authors) - shownAuthors; more > 0 {
		line += " and " + strconv.Itoa(more) + " more"
	}
	return []string{line}
}

// newHosts is the line on the hosts a review marks new; none when there are none.
func (r review) newHosts() []string {
	var hosts []string
	perRecipient := false
	for _, h := range r.Hosts {
		perRecipient = perRecipient || h.Host == ""
		if h.New {
			hosts = append(hosts, h.Host)
		}
	}
	return hostsLine(hosts, perRecipient)
}

// shownHosts is how many new hosts a question names; it counts the rest.
const shownHosts = 10

// hostsLine is the line on the hosts the Workspace never sent to and on links whose host is decided
// per recipient; none when there are neither.
func hostsLine(hosts []string, perRecipient bool) []string {
	var parts []string
	if len(hosts) > 0 {
		part := "New sites it reaches: " + strings.Join(hosts[:min(len(hosts), shownHosts)], ", ")
		if more := len(hosts) - shownHosts; more > 0 {
			part += " and " + strconv.Itoa(more) + " more"
		}
		parts = append(parts, part)
	}
	if perRecipient {
		parts = append(parts, "It has links whose site is decided per recipient")
	}
	if len(parts) == 0 {
		return nil
	}
	return []string{strings.Join(parts, ". ")}
}

// holdRevision refuses a call that names another revision than the current one: a person approves
// what they are shown, so nobody is asked about it.
func (c *call) holdRevision(current int64) error {
	if named := c.text("ifMatch"); named != strconv.Quote(strconv.FormatInt(current, 10)) {
		return fmt.Errorf("ifMatch is not the current revision, which is %d. Read it again and call with the new one", current)
	}
	return nil
}

// readReview reads the review at path, on the revision the call names, of what can be sent now.
func (c *call) readReview(ctx context.Context, path string) (review, error) {
	var r review
	if err := c.read(ctx, path, &r); err != nil {
		return r, err
	}
	if err := c.holdRevision(r.Revision); err != nil {
		return r, err
	}
	if len(r.Refusals) > 0 {
		reasons := lo.Map(r.Refusals, func(f struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		}, _ int) string {
			return f.Code + " (" + f.Message + ")"
		})
		return r, errors.New("it cannot be sent now: " + strings.Join(reasons, "; "))
	}
	return r, nil
}

func scheduleQuestion(channel, path string, page func(workspaceID, broadcastID string) applink.Link) func(context.Context, *call) (question, error) {
	return func(ctx context.Context, c *call) (question, error) {
		id := c.text("broadcastId")
		var broadcast struct {
			Name string `json:"name"`
		}
		r, err := c.readReview(ctx, path+url.PathEscape(id)+"/review")
		if err != nil {
			return question{}, err
		}
		if err := c.read(ctx, path+url.PathEscape(id), &broadcast); err != nil {
			return question{}, err
		}
		w, err := c.workspace(ctx)
		if err != nil {
			return question{}, err
		}
		when, err := scheduleText(c.args["schedule"], w.Timezone)
		if err != nil {
			return question{}, err
		}
		if r.Recipients == nil || *r.Recipients == 0 {
			return question{}, errors.New("its segment has no recipients now")
		}
		return question{
			act:   "An agent asks to schedule the " + channel + " broadcast " + quoted(broadcast.Name) + ".",
			facts: append([]string{"Recipients now: " + strconv.Itoa(*r.Recipients) + ". Time: " + when}, r.newHosts()...),
			page:  page(w.ID, id).On(c.approvals.AppURL),
			shown: fmt.Sprintf("%d, segment %d", r.Revision, r.SegmentVersion),
		}, nil
	}
}

// scheduleText is the time a schedule argument names, a moment in the Workspace's time zone.
func scheduleText(argument any, zone string) (string, error) {
	schedule, _ := argument.(map[string]any)
	switch schedule["kind"] {
	case "moment":
		raw, _ := schedule["at"].(string)
		at, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			return "", errors.New("schedule.at is not an RFC 3339 time")
		}
		location, err := time.LoadLocation(zone)
		if err != nil {
			return "", fmt.Errorf("the workspace's time zone: %w", err)
		}
		return at.In(location).Format("2 January 2006, 15:04") + " (" + zone + ")", nil
	case "localTime":
		date, _ := schedule["date"].(string)
		clock, _ := schedule["time"].(string)
		return oneLine(date) + ", " + oneLine(clock) + " in each recipient's own time zone", nil
	}
	return "", errors.New("schedule.kind is moment or localTime")
}

// version is what a question reads of an Automation's or a Rule's version.
type version struct {
	Trigger struct {
		Kind      string    `json:"kind"`
		Selection selection `json:"selection"`
		Field     struct {
			Kind string `json:"kind"`
			Key  string `json:"key"`
		} `json:"field"`
	} `json:"trigger"`
	Steps   any `json:"steps"`
	Actions []struct {
		Type string `json:"type"`
	} `json:"actions"`
	TriggerEvents []struct {
		Selection selection `json:"selection"`
	} `json:"triggerEvents"`
}

// selection is the Event that starts an Automation or a Rule.
type selection struct {
	Action string `json:"action"`
}

type definition struct {
	Name  string   `json:"name"`
	Live  *version `json:"live"`
	Draft *version `json:"draft"`
}

// readDefinition reads the Automation or Rule at path and the version a Publish makes live.
func (c *call) readDefinition(ctx context.Context, path string) (string, *version, review, error) {
	r, err := c.readReview(ctx, path+"/review")
	if err != nil {
		return "", nil, r, err
	}
	var d definition
	if err := c.read(ctx, path, &d); err != nil {
		return "", nil, r, err
	}
	published := d.Draft
	if published == nil {
		published = d.Live
	}
	if published == nil {
		return "", nil, r, errors.New("it has no version to publish")
	}
	return d.Name, published, r, nil
}

func publishAutomationQuestion(ctx context.Context, c *call) (question, error) {
	id := c.text("automationId")
	name, v, r, err := c.readDefinition(ctx, "/automations/"+url.PathEscape(id))
	if err != nil {
		return question{}, err
	}
	w, err := c.workspace(ctx)
	if err != nil {
		return question{}, err
	}
	starts := "Starts on: "
	switch {
	case v.Trigger.Kind == "event":
		starts += oneLine(v.Trigger.Selection.Action)
	case v.Trigger.Field.Kind == "birthday":
		starts += "the contact's birthday"
	default:
		starts += "the contact's date in " + quoted(v.Trigger.Field.Key)
	}
	return question{
		act:   "An agent asks to publish the automation " + quoted(name) + ". Once published it sends by itself.",
		facts: append([]string{starts + ". Messages in it: " + strconv.Itoa(sendingSteps(v.Steps))}, r.newHosts()...),
		page:  pagelinks.WorkspacesWorkspaceIdAutomationsAutomationIdEdit(w.ID, id).On(c.approvals.AppURL),
		shown: strconv.FormatInt(r.Revision, 10),
	}, nil
}

func publishRuleQuestion(ctx context.Context, c *call) (question, error) {
	id := c.text("ruleId")
	name, v, r, err := c.readDefinition(ctx, "/rules/"+url.PathEscape(id))
	if err != nil {
		return question{}, err
	}
	w, err := c.workspace(ctx)
	if err != nil {
		return question{}, err
	}
	events := make([]string, 0, len(v.TriggerEvents))
	for _, e := range v.TriggerEvents {
		events = append(events, oneLine(e.Selection.Action))
	}
	actions := make([]string, 0, len(v.Actions))
	for _, a := range v.Actions {
		actions = append(actions, strings.ReplaceAll(a.Type, "_", " "))
	}
	return question{
		act:   "An agent asks to publish the rule " + quoted(name) + ". Once published it acts by itself.",
		facts: append([]string{"Starts on: " + strings.Join(events, ", ") + ". Does: " + strings.Join(actions, ", ")}, r.newHosts()...),
		page:  pagelinks.WorkspacesWorkspaceIdRulesRuleId(w.ID, id).On(c.approvals.AppURL),
		shown: strconv.FormatInt(r.Revision, 10),
	}, nil
}

// seriesVersion is what a question reads of a Broadcast series' version.
type seriesVersion struct {
	FeedURL  string `json:"feedUrl"`
	Schedule struct {
		Recurrence string   `json:"recurrence"`
		LocalTime  string   `json:"localTime"`
		Weekdays   []string `json:"weekdays"`
		DayOfMonth int      `json:"dayOfMonth"`
	} `json:"schedule"`
}

// when is the schedule in words, in the Workspace's zone.
func (v seriesVersion) when(zone string) string {
	days := "every " + strings.Join(v.Schedule.Weekdays, ", ")
	if v.Schedule.DayOfMonth != 0 {
		days = "every month on day " + strconv.Itoa(v.Schedule.DayOfMonth)
	}
	return days + " at " + v.Schedule.LocalTime + " (" + zone + ")"
}

func publishSeriesQuestion(channel, path string, page func(workspaceID, seriesID string) applink.Link) func(context.Context, *call) (question, error) {
	return func(ctx context.Context, c *call) (question, error) {
		id := c.text("broadcastSeriesId")
		r, err := c.readReview(ctx, path+url.PathEscape(id)+"/review")
		if err != nil {
			return question{}, err
		}
		var series struct {
			Name  string         `json:"name"`
			Live  *seriesVersion `json:"live"`
			Draft *seriesVersion `json:"draft"`
		}
		if err := c.read(ctx, path+url.PathEscape(id), &series); err != nil {
			return question{}, err
		}
		w, err := c.workspace(ctx)
		if err != nil {
			return question{}, err
		}
		published := cmp.Or(series.Draft, series.Live)
		if published == nil || r.Recipients == nil {
			return question{}, errors.New("it has no version to publish")
		}
		return question{
			act: "An agent asks to publish the " + channel + " broadcast series " + quoted(series.Name) + ". Once published it sends by itself.",
			facts: slices.Concat([]string{
				"Recipients now: " + strconv.Itoa(*r.Recipients) + ". It sends " + published.when(w.Timezone),
				"Each message is made of a feed nobody reviews first: " + wholeLine(published.FeedURL),
			}, r.changedBy(), r.newHosts()),
			page: page(w.ID, id).On(c.approvals.AppURL),
			// The time zone is the Workspace's: a change of it moves when the series sends and no revision of it.
			shown: fmt.Sprintf("%d, segment %d, %s", r.Revision, r.SegmentVersion, w.Timezone),
		}, nil
	}
}

// sendingSteps counts the Steps of a path that send a message, on every branch of it.
func sendingSteps(node any) int {
	count := 0
	switch n := node.(type) {
	case []any:
		for _, item := range n {
			count += sendingSteps(item)
		}
	case map[string]any:
		// A Step that sends is named after its Channel.
		if kind, _ := n["type"].(string); channels.Channel(kind).Valid() {
			return 1
		}
		for _, value := range n {
			count += sendingSteps(value)
		}
	}
	return count
}

type template struct {
	Name     string `json:"name"`
	Purpose  string `json:"purpose"`
	Subject  string `json:"subject"`
	Body     string `json:"body"`
	Revision int64  `json:"revision"`
}

func (c *call) template(ctx context.Context) (template, error) {
	var t template
	err := c.read(ctx, "/templates/"+url.PathEscape(c.text("templateId")), &t)
	return t, err
}

func emailQuestion(ctx context.Context, c *call) (question, error) {
	t, err := c.template(ctx)
	if err != nil {
		return question{}, err
	}
	if t.Purpose != string(externalapi.TemplatePurposeTransactional) {
		return question{}, errors.New("the template is not a transactional one")
	}
	w, err := c.workspace(ctx)
	if err != nil {
		return question{}, err
	}
	facts := append(extrasFacts(c.args), "Template: "+quoted(t.Name)+". Subject: "+quoted(t.Subject))
	if variables, _ := c.args["variables"].(map[string]any); len(variables) > 0 {
		filled, err := json.Marshal(variables)
		if err != nil {
			return question{}, err
		}
		facts = append(facts, "The agent fills in: "+oneLine(string(filled)))
	}
	hosts, err := c.templateHosts(ctx, t)
	if err != nil {
		return question{}, err
	}
	return question{
		act:   "An agent asks to send one transactional email to " + wholeLine(c.text("destination")) + ".",
		facts: append(facts, hosts...),
		page:  pagelinks.WorkspacesWorkspaceIdTemplatesTemplateIdEdit(w.ID, c.text("templateId")).On(c.approvals.AppURL),
		shown: strconv.FormatInt(t.Revision, 10),
	}, nil
}

// hasCopies reports a transactional email that goes to more people than its destination.
func hasCopies(args map[string]any) bool {
	return len(listed(args, "cc")) > 0 || len(listed(args, "bcc")) > 0
}

// extrasFacts are the lines on what a transactional email carries beyond its Template: who else gets
// it, where a reply goes and its files. Nothing is cut: the person approves what goes to each of them,
// and an address left out of the question would get the email unseen. The contract bounds the lists.
func extrasFacts(args map[string]any) []string {
	var facts []string
	for _, copies := range []struct{ argument, label string }{{"cc", "Copies to: "}, {"bcc", "Hidden copies to: "}} {
		if addresses := listed(args, copies.argument); len(addresses) > 0 {
			facts = append(facts, copies.label+joined(addresses, wholeLine))
		}
	}
	if replyTo, _ := args["replyTo"].(string); replyTo != "" {
		facts = append(facts, "Replies go to: "+wholeLine(replyTo))
	}
	if files := listed(args, "attachments"); len(files) > 0 {
		names := lo.Map(files, func(f any, _ int) any {
			file, _ := f.(map[string]any)
			return file["filename"]
		})
		facts = append(facts, "Files: "+joined(names, func(name string) string { return inQuotes(name, wholeLine) }))
	}
	return facts
}

// listed is the list the agent gave as argument.
func listed(args map[string]any, argument string) []any {
	list, _ := args[argument].([]any)
	return list
}

func joined(values []any, shown func(string) string) string {
	return strings.Join(lo.Map(values, func(v any, _ int) string { return shown(fmt.Sprint(v)) }), ", ")
}

// templateHosts is the line on the new hosts of a Template, which has no review of its own.
func (c *call) templateHosts(ctx context.Context, t template) ([]string, error) {
	found := contenthosts.List(contenthosts.Of(contenthosts.Message{Channel: channels.Email, HTML: t.Body}))
	reviewed, err := c.approvals.Hosts.Review(ctx, apiauth.TokenScoped(ctx), found)
	if err != nil {
		slog.ErrorContext(ctx, "mcpserver: review the hosts of a template", "error", err)
		return nil, errors.New("the sites the template reaches could not be read; try again")
	}
	added := lo.Filter(reviewed, func(h knownhosts.Reviewed, _ int) bool { return h.New })
	names := lo.Map(added, func(h knownhosts.Reviewed, _ int) string { return h.Host.Host })
	perRecipient := lo.SomeBy(reviewed, func(h knownhosts.Reviewed) bool { return h.PerRecipient })
	return hostsLine(names, perRecipient), nil
}

func confirmationQuestion(ctx context.Context, c *call) (question, error) {
	var contact struct {
		Email string `json:"email"`
	}
	if err := c.read(ctx, "/contacts/"+url.PathEscape(c.text("contactId")), &contact); err != nil {
		return question{}, err
	}
	if contact.Email == "" {
		return question{}, errors.New("the contact has no email address")
	}
	return question{
		act:   "An agent asks to send " + oneLine(contact.Email) + " an email that asks them to confirm their subscription.",
		shown: contact.Email,
	}, nil
}

func testSendQuestion(channel, path, address string, page func(workspaceID, broadcastID string) applink.Link) func(context.Context, *call) (question, error) {
	return func(ctx context.Context, c *call) (question, error) {
		id := c.text("broadcastId")
		// The review is read for its hosts: what it refuses is a Schedule, not a test.
		var r review
		if err := c.read(ctx, path+url.PathEscape(id)+"/review", &r); err != nil {
			return question{}, err
		}
		var broadcast struct {
			Name string `json:"name"`
		}
		if err := c.read(ctx, path+url.PathEscape(id), &broadcast); err != nil {
			return question{}, err
		}
		w, err := c.workspace(ctx)
		if err != nil {
			return question{}, err
		}
		return question{
			act:   "An agent asks to send a test of the " + channel + " broadcast " + quoted(broadcast.Name) + " to " + oneLine(c.text(address)) + ".",
			facts: r.newHosts(),
			page:  page(w.ID, id).On(c.approvals.AppURL),
			shown: strconv.FormatInt(r.Revision, 10),
		}, nil
	}
}

func templateQuestion(ctx context.Context, c *call) (question, error) {
	t, err := c.template(ctx)
	if err != nil {
		return question{}, err
	}
	if err := c.holdRevision(t.Revision); err != nil {
		return question{}, err
	}
	w, err := c.workspace(ctx)
	if err != nil {
		return question{}, err
	}
	var changed []string
	for field := range c.op.bodyFields {
		if _, ok := c.args[field]; ok {
			changed = append(changed, field)
		}
	}
	slices.Sort(changed)
	facts := "Changes: " + strings.Join(changed, ", ")
	if subject, ok := c.args["subject"].(string); ok {
		facts += ". New subject: " + quoted(subject)
	}
	return question{
		act:   "An agent asks to change the template " + quoted(t.Name) + ", which transactional emails use. The next email goes out changed.",
		facts: []string{facts},
		page:  pagelinks.WorkspacesWorkspaceIdTemplatesTemplateIdEdit(w.ID, c.text("templateId")).On(c.approvals.AppURL),
		shown: strconv.FormatInt(t.Revision, 10),
	}, nil
}

// toOwnAddress reports a Test send to the address of the User the token acts for. The Workspace's
// API token acts for none.
func toOwnAddress(ctx context.Context, args map[string]any) bool {
	auth := apiauth.GetTokenAuth(ctx)
	if auth == nil || auth.Membership == nil || auth.Membership.Edges.User == nil {
		return false
	}
	raw, _ := args["email"].(string)
	to, err := emailaddress.Parse(raw)
	return err == nil && to.String() == auth.Membership.Edges.User.Email.String()
}

type workspace struct {
	ID       string `json:"id"`
	Timezone string `json:"timezone"`
}

func (c *call) workspace(ctx context.Context) (workspace, error) {
	var w workspace
	err := c.read(ctx, "/workspace", &w)
	return w, err
}

// read answers a GET of /api as the caller, so a question shows nothing the token may not read.
func (c *call) read(ctx context.Context, path string, into any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, paths.API+path, http.NoBody)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if c.req.Extra != nil && c.req.Extra.Header != nil {
		req.Header.Set("Authorization", c.req.Extra.Header.Get("Authorization"))
	}
	rec := httptest.NewRecorder()
	c.api.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		return fmt.Errorf("what a person would approve could not be read: HTTP %d %s: %s", rec.Code, http.StatusText(rec.Code), strings.TrimSpace(rec.Body.String()))
	}
	return json.Unmarshal(rec.Body.Bytes(), into)
}

// text is a string argument; empty when the call gives none.
func (c *call) text(argument string) string {
	value, _ := c.args[argument].(string)
	return value
}

// shownRunes is how much of a name or a subject a question shows.
const shownRunes = 120

// oneLine is a value on one line, cut to shownRunes.
func oneLine(value string) string {
	line := wholeLine(value)
	if runes := []rune(line); len(runes) > shownRunes {
		return string(runes[:shownRunes]) + "…"
	}
	return line
}

// wholeLine keeps a value from adding lines of its own to a question and cuts nothing.
func wholeLine(value string) string {
	clean := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp) {
			return ' '
		}
		return r
	}, value)
	return strings.Join(strings.Fields(clean), " ")
}

// quoted is a value in quotation marks it cannot close itself, cut to shownRunes.
func quoted(value string) string {
	return inQuotes(value, oneLine)
}

func inQuotes(value string, shown func(string) string) string {
	return "“" + shown(strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Quotation_Mark, r) && r != '\'' && r != '’' && r != '‘' {
			return '"'
		}
		return r
	}, value)) + "”"
}
