package outboundmessages

import (
	"context"
	"errors"
	"fmt"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/content/brandkits"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages/testsendreceipts"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/ratelimit"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/messagefailure"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagesurface"
)

// A Test send (GLOSSARY) goes to an address the author names, through the Channel's renderer and
// adapter: on email to an address, where the System sender stands in for the Integration only
// here; on SMS and WhatsApp to a phone number, through the Integration (ADR 0080).

// TestRequest is a user-initiated test send of a message to an address the
// author names explicitly (e.g. a Broadcast preview).
type TestRequest struct {
	To      string
	Content EmailContent
	// Variables are the sample merge tags the content is rendered with.
	Variables map[string]any
	// IntegrationID is the Integration the Test send goes through, as for a Request: nil is the
	// email default, and a named one whose Send route cannot send holds the Test send
	// (no_integration) without the System sender standing in.
	IntegrationID *int64
}

// TestSubjectPrefix marks a preview send so it is never mistaken for the real mailing.
const TestSubjectPrefix = "[Test] "

// The refusals of a send a caller asked for and is told about at once (a Test send, a
// Transactional request), each carrying the reason worded by Detail.
var (
	// ErrHeld: the source cannot send right now (a Hold); it clears once the hold is lifted.
	ErrHeld = validation.Refuse("outbound: sending is held", i18n.ErrorsSendingHeld)
	// ErrTestRefused: the System sender will not make this Test send (ADR 0041), or the Workspace's
	// own provider did not take it.
	ErrTestRefused = validation.Refuse("outbound: the test send is refused", i18n.ErrorsTestSendRefused)
	// ErrNoTestSend: the Broadcast is not of the Channel whose Test send was asked. Telegram has no
	// Test send at all: the author would need a Binding of their own (ADR 0080).
	ErrNoTestSend = validation.Refuse("outbound: the channel has no test send", i18n.ErrorsBroadcastNoTestSend)
	// ErrTestEmailRequired: a Test send of an email Broadcast names no address.
	ErrTestEmailRequired = validation.RefuseField(fieldname.Email, "outbound: the test send names no email address", i18n.ErrorsTestSendEmailRequired)
	// ErrTestPhoneInvalid: a Test send of an SMS Broadcast names no phone number in international
	// format: one with its country code, which E.164 is written from.
	ErrTestPhoneInvalid = validation.RefuseField(fieldname.Phone, "outbound: the test number is not a phone number in international format", i18n.ErrorsPhoneInvalid)
	// ErrTestOtherEmail: a Test send limited to one address (EmailTestAddress.OnlyTo) names another.
	ErrTestOtherEmail = validation.RefuseField(fieldname.Email, "outbound: the test send may go only to the asking user's address", i18n.ErrorsTestSendOwnAddressOnly)
	// ErrTestOtherPhone: a Test send limited to one email address (SMSTestAddress.EmailOnly) is of an
	// SMS Broadcast, which no email address can receive.
	ErrTestOtherPhone = validation.RefuseField(fieldname.Phone, "outbound: the test send may go only to the asking user's email address", i18n.ErrorsTestSendNoPhoneWithoutSend)
)

// EmailTestAddress is where the author asks the Test send of an email Broadcast to go: an email
// address.
type EmailTestAddress struct {
	Email string
	// OnlyTo, when set, is the one email address the Test send may go to: the address of the User an
	// Agent connection without mcp:send acts for (ADR 0132). Another address is ErrTestOtherEmail.
	OnlyTo string
}

// BroadcastTest is what a Test send of a Broadcast is made of: the Broadcast's Message content, which
// the Test send renders and sends, and the Integration a real send of it would go through (nil: the
// Channel's default).
type BroadcastTest struct {
	Content Content
	// Variables are the merge tags of the Broadcast's own that a real send has too, besides the sample
	// Contact's; none for most.
	Variables     map[string]any
	IntegrationID *int64
}

// SendEmailBroadcastTest sends the email Broadcast b to one address with sample merge data for an
// author to preview it, through its Integration: ErrTestEmailRequired without an address, and
// ErrTestOtherEmail for an address other than to.OnlyTo when that is set (ADR 0132). Asked by a User
// while the Workspace has no verified Sending domain, it goes from the System sender, only to that
// User's own address and within its cap, its *ratelimit.WaitError (SendTest, ADR 0041). A Held or
// Refused Test send is ErrHeld or ErrTestRefused made With the reason worded by Detail, and content
// that does not render is emailrender.ErrInvalidContent with its reason, so every surface answers a
// refused preview the same way; a Broadcast of another Channel is ErrNoTestSend.
func (m *Module) SendEmailBroadcastTest(ctx context.Context, s *scoped.Scoped, b BroadcastTest, to EmailTestAddress) (Result, error) {
	content, ok := b.Content.(EmailContent)
	if !ok {
		return Result{}, ErrNoTestSend
	}
	if to.OnlyTo != "" && to.Email != "" && destination(to.Email) != destination(to.OnlyTo) {
		return Result{}, ErrTestOtherEmail
	}
	if to.Email == "" {
		return Result{}, ErrTestEmailRequired
	}
	content.Subject = TestSubjectPrefix + content.Subject
	return m.sendEmailTest(ctx, s, TestRequest{
		To:        to.Email,
		Content:   content,
		Variables: lo.Assign(testVariables(to.Email), b.Variables),
		// The Integration a real send of the Broadcast would go through.
		IntegrationID: b.IntegrationID,
	})
}

// SMSTestAddress is where the author asks the Test send of an SMS Broadcast to go: a phone number
// with its country code.
type SMSTestAddress struct {
	Phone string
	// EmailOnly is set when the Test send is asked through an Agent connection without mcp:send, which
	// sends one only to its User's email address (ADR 0132): no phone receives it, so it is
	// ErrTestOtherPhone.
	EmailOnly bool
}

// SendSMSBroadcastTest sends the SMS Broadcast b to one phone number with sample merge data for an
// author to preview it, through its Integration: ErrTestPhoneInvalid unless to.Phone is a number
// with its country code, and ErrTestOtherPhone when to.EmailOnly is set (ADR 0132). It is held and
// refused as SendEmailBroadcastTest is; a Broadcast of another Channel is ErrNoTestSend.
func (m *Module) SendSMSBroadcastTest(ctx context.Context, s *scoped.Scoped, b BroadcastTest, to SMSTestAddress) error {
	if _, ok := b.Content.(SMSContent); !ok {
		return ErrNoTestSend
	}
	if to.EmailOnly {
		return ErrTestOtherPhone
	}
	number, err := phone.Normalize(to.Phone, "")
	if err != nil {
		return ErrTestPhoneInvalid
	}
	return m.sendPhoneTest(ctx, s, b, number)
}

// sendPhoneTest is the Test send of an SMS or a WhatsApp message to the number to, which the author
// typed. It goes through the Send route of the Integration the test names (nil: the Channel's default)
// after the Workspace freeze, either holding it as ErrHeld, and skips Send-eligibility: the
// author names the number. It is rendered with sample merge data, and since it has no Sending source it
// gets no unsubscribe link that opts anyone out. It takes no Provider limit or Send cap, records no
// Outbound message and no Event, so a delivery report finds no message to land on. A refusal of the
// provider is read as it came, never classified: it holds nothing, defers nothing and suppresses no
// number, it is the author's ErrTestRefused, with the provider's words when it gave any
// (providerRefusal). Content that does not render is emailrender.ErrInvalidContent.
func (m *Module) sendPhoneTest(ctx context.Context, s *scoped.Scoped, b BroadcastTest, to string) error {
	content := b.Content
	ws, err := workspace(ctx, s)
	if err != nil {
		return err
	}
	g, err := m.gate(ctx, s, ws, content, b.IntegrationID)
	if err != nil {
		return err
	}
	if g.hold != "" {
		return ErrHeld.With(HoldDetail(g.hold))
	}
	ch, err := m.channel(content.Channel())
	if err != nil {
		return err
	}
	req := Request{inert: true, Track: true, Content: content, Variables: lo.Assign(testVariables(testSampleEmail), b.Variables), Ref: TransactionalRef{}}
	rendered, err := ch.render(ctx, s, rendering{req: req, dest: to, ws: ws}, ch.tracks(req))
	if err != nil {
		if isContentError(err) {
			return emailrender.InvalidContent("", validation.TextOf(err))
		}
		return err
	}
	if _, err := g.route.Sender.send(ctx, g.as, rendered, target{dest: to}, messaging.Origin{Surface: messagesurface.Test}); err != nil {
		if refused, ok := errors.AsType[providerRefusal](err); ok {
			return ErrTestRefused.With(i18n.Raw(refused.Reason()))
		}
		if errors.Is(err, messaging.ErrAmbiguous) {
			return ErrTestRefused.With(validation.TextOf(err))
		}
		if messaging.AccountRefused(err) || errors.Is(err, messaging.ErrNoProvider) || deferralBackoff(err) > 0 {
			return fmt.Errorf("%w: %w", ErrTestRefused.With(testNotTaken), err)
		}
		return fmt.Errorf("outbound: %s test send: %w", content.Channel(), err)
	}
	return nil
}

// providerRefusal is a definite refusal of a message by its provider, with the provider's words for
// it: a *messaging.SMSError or a *messaging.WhatsAppError.
type providerRefusal interface {
	error
	Reason() string
}

// testSampleEmail is the sample email merge value of a Test send that goes to no address.
const testSampleEmail = "alex@example.com"

// testVariables are the sample merge data a Test send is rendered with.
func testVariables(email string) map[string]any {
	return map[string]any{
		string(tagFirstName): "Alex", string(tagLastName): "Sample", string(tagEmail): email,
		string(tagCity): "Berlin", string(tagCountry): "Germany", string(tagLocale): "de",
	}
}

// SendEmailSetupTest tries the selected email Integration: a Test send of fixed content, with no
// draft, written in the Workspace's Brand kit as it is now.
func (m *Module) SendEmailSetupTest(ctx context.Context, s *scoped.Scoped, integrationID int64, to string) (Result, error) {
	kit, err := brandkits.New().Get(ctx, s)
	if err != nil {
		return Result{}, fmt.Errorf("outbound: the brand of a setup test: %w", err)
	}
	written := kit.SenderSetupTest()
	body, err := emailrender.Build(written)
	if err != nil {
		return Result{}, fmt.Errorf("outbound: render the setup test: %w", err)
	}
	return m.sendEmailTest(ctx, s, TestRequest{
		To:            to,
		Content:       EmailContent{Subject: TestSubjectPrefix + *written.Subject, Body: body},
		IntegrationID: &integrationID,
	})
}

func (m *Module) sendEmailTest(ctx context.Context, s *scoped.Scoped, req TestRequest) (Result, error) {
	res, err := m.SendTest(ctx, s, req)
	if err != nil {
		return Result{}, err
	}
	switch res.Outcome {
	case Held:
		return Result{}, ErrHeld.With(HoldDetail(res.Hold))
	case Refused:
		return Result{}, ErrTestRefused.With(RefuseDetail(res.Refusal))
	case Failed: // the content did not render
		return Result{}, emailrender.InvalidContent("", messagefailure.Reason(res.Failure))
	case Sent, Skipped, Deferral, Withdrawn, Unconfirmed:
	}
	return res, nil
}

// SendTest sends one message for an author to preview. The author names the
// address, so it skips Send-eligibility; it is the mail a marketing send of a Broadcast makes (ADR
// 0256), its unsubscribe footer, links and pixel inert, and it records no Outbound message and no message.sent Event — but it still passes the
// Workspace freeze and the Sending-domain gate and is DKIM-signed like any send: a
// suspended Workspace sends nothing, test or not (ADR 0015). Outcomes are Sent,
// Failed (the content did not render) or Held; there is no replay.
//
// The Test send goes through the Send route of the Integration the request names, else of the
// email default, as a real send does (#663). Asked for by a User (the scope's actor: a /ui
// session, never a token), with no verified Sending domain in the Workspace and that route either
// delivering outside or held for want of a default, it goes from the System sender instead
// (ADR 0041, ADR 0058): after the same freeze check, only to the User's own address, and Refused
// when the Instance has no System sender. Past the per-User or the per-Workspace cap it is not
// made: the error is a *ratelimit.WaitError that says when a slot frees. A route that keeps its mail (a Test inbox) takes the Test send itself and
// the Result is Captured; a named Integration that cannot send holds it (no_integration). The
// route is resolved once and decides both: no other module decides which sender a Test send uses.
func (m *Module) SendTest(ctx context.Context, s *scoped.Scoped, req TestRequest) (Result, error) {
	ws, err := workspace(ctx, s)
	if err != nil {
		return Result{}, err
	}
	// The freeze holds a Test send whichever sender would make it.
	hold, err := m.holds.ReasonOf(ctx, s, ws)
	if err != nil {
		return Result{}, err
	}
	if hold != "" {
		return Result{Outcome: Held, Hold: hold}, nil
	}
	route, err := m.Route(ctx, s, channels.Email, req.IntegrationID)
	if err != nil {
		return Result{}, err
	}
	if userID, ok := askingUser(s); ok {
		system, err := m.systemStandsIn(ctx, s, route, req.IntegrationID)
		if err != nil {
			return Result{}, err
		}
		if system {
			return m.sendTestFromSystem(ctx, s, ws, req, userID)
		}
	}
	g, err := m.through(ctx, s, route, req.Content)
	if err != nil {
		return Result{}, err
	}
	if g.hold != "" {
		return Result{Outcome: Held, Hold: g.hold}, nil
	}
	to := destination(req.To)
	msg, err := m.renderForShow(ctx, s, ws, req.Content, req.Variables, to)
	if err != nil {
		return failedContent(err)
	}
	res, err := m.sendTestMessage(ctx, s, route, g.as, msg, to)
	res.Captured = res.Outcome == Sent && g.captured()
	if res.Outcome == Sent {
		res.Sender = SenderIntegration
	}
	return res, err
}

// systemStandsIn reports whether the System sender makes an asked-for Test send in place of the
// route (ADR 0041, ADR 0058): only while none of the Workspace's Sending domains is verified, and
// only where the route would deliver outside or the Workspace has no default to send through. A
// route that keeps its mail takes the Test send itself, so it is captured; a named Integration that
// cannot send is no reason for the System sender, and the gate holds the Test send as it holds a
// real one.
func (m *Module) systemStandsIn(ctx context.Context, s *scoped.Scoped, route Route, integrationID *int64) (bool, error) {
	anyVerified, err := s.SendingDomain().Query().Where(sendingdomains.Verified()).Exist(ctx)
	if err != nil {
		return false, fmt.Errorf("outbound: check sending domains: %w", err)
	}
	if anyVerified {
		return false, nil
	}
	if route.Held() {
		return integrationID == nil, nil
	}
	return route.DeliversOutside(), nil
}

// failedContent is a Test send whose render failed: a content error is the Failed result, any other
// is returned as the error it is.
func failedContent(err error) (Result, error) {
	if isContentError(err) {
		return Result{Outcome: Failed, Failure: messagefailure.Unrendered(err)}, nil
	}
	return Result{}, err
}

// renderForShow is the one path from an email's content to the mail a marketing send of a Broadcast
// makes, for a message that is no send (ADR 0256): the Broadcast Sending source's footer with its
// fallback lines, the one-click List-Unsubscribe, the wrapped links and the open pixel, every token
// inert, and the text part made from the final HTML. It adds no Link identity token, which names a
// Contact it has not. The Test send and the Preview share it with the send's own render.
func (m *Module) renderForShow(ctx context.Context, s *scoped.Scoped, ws *ent.Workspace, content EmailContent, variables map[string]any, to string) (messaging.EmailMessage, error) {
	return m.renderEmail(ctx, s, rendering{req: Request{inert: true, Content: content, Variables: variables, Ref: BroadcastRef{}}, dest: to, ws: ws}, true)
}

// RenderForShow renders content as the mail a marketing send of a Broadcast makes, for the Preview
// to show (ADR 0256): the same mail a Test send of that content sends, with the sample merge data and
// address of a Test send. The subject is content's as written (a Test send adds its prefix). It
// writes nothing, issues no live token and sends nothing. Content that does not render is
// emailrender.ErrInvalidContent with its reason, as a Test send's is.
func (m *Module) RenderForShow(ctx context.Context, s *scoped.Scoped, content EmailContent) (messaging.EmailMessage, error) {
	ws, err := workspace(ctx, s)
	if err != nil {
		return messaging.EmailMessage{}, err
	}
	msg, err := m.renderForShow(ctx, s, ws, content, testVariables(testSampleEmail), destination(testSampleEmail))
	if isContentError(err) {
		return messaging.EmailMessage{}, emailrender.InvalidContent("", validation.TextOf(err))
	}
	return msg, err
}

// sendTestMessage sends a rendered Test message through route, as as, to the address to, and
// reports it Sent. No Outbound message is recorded. Its Test origin is echoed by
// providers in callbacks. The provider's refusal is not classified: only a From whose Sending domain
// the signer found unverified holds a Test send (a race with the gate). Any other failure of the
// Workspace's own Integration (a host that does not answer, credentials it refuses) is the author's to
// fix, so it is ErrTestRefused, as an SMS Test send's is; the cause, which may name the network the
// server is in, stays in the error for the log and out of the refusal's message. A failure of the
// System sender is the Instance's and is returned as the error it is, and so is a cancelled request.
func (m *TestDelivery) sendTestMessage(ctx context.Context, s *scoped.Scoped, route Route, as sendAs, msg messaging.EmailMessage, to string) (Result, error) {
	var pending *ent.TestSendReceipt
	if route.DeliversOutside() && route.Integration != nil {
		row, err := s.TestSendReceipt().Create().SetIntegrationID(route.Integration.ID).
			SetDestinationDigest(testsendreceipts.Destination(s.WorkspaceID(), to)).SetCreatedAt(m.testNow()).Save(ctx)
		if err != nil {
			return Result{}, err
		}
		pending = row
	}
	receipt, err := route.Sender.send(ctx, as, msg, target{dest: to}, messaging.Origin{Surface: messagesurface.Test, WorkspaceID: s.WorkspaceID()})
	if pending != nil {
		if finishErr := finishTestSend(ctx, s, pending.ID, receipt.MessageID, err == nil); finishErr != nil {
			return Result{}, errors.Join(err, finishErr)
		}
	}
	if errors.Is(err, messaging.ErrUnverifiedSendingDomain) {
		return Result{Outcome: Held, Hold: holdreason.UnverifiedDomain}, nil
	}
	if err != nil && route.Integration != nil && ctx.Err() == nil {
		return Result{}, fmt.Errorf("%w: %w", ErrTestRefused.With(testNotTaken), err)
	}
	if err != nil {
		return Result{}, fmt.Errorf("outbound: test send to %s: %w", to, err)
	}
	return Result{Outcome: Sent, From: as.address.String()}, nil
}

// testNotTaken is what the author is told when the Integration's provider did not take a Test send.
var testNotTaken = i18n.Msg(i18n.ReasonsTestNotTaken, nil)

// askingUser is the User a Test send is asked for by: the scope's actor when it is a User. Any other
// actor (an API token, MCP's Agent connection) is no User a Test send from the System sender may go to.
func askingUser(s *scoped.Scoped) (int64, bool) {
	id, err := events.UserOf(s.Actor())
	return id, err == nil && id != 0
}

// sendTestFromSystem is the Test send of a Workspace with no verified Sending domain, past the
// Workspace freeze, asked for by the User userID.
func (m *Module) sendTestFromSystem(ctx context.Context, s *scoped.Scoped, ws *ent.Workspace, req TestRequest, userID int64) (Result, error) {
	asker, err := m.users.User(ctx, userID)
	if err != nil {
		return Result{}, fmt.Errorf("outbound: the user who asks for a test send: %w", err)
	}
	to := destination(req.To)
	if to != destination(asker.Email.String()) {
		return Result{Outcome: Refused, Refusal: RefuseOtherRecipient}, nil
	}
	if m.system == nil {
		return Result{Outcome: Refused, Refusal: RefuseNoSystemSender}, nil
	}
	// Render before taking a slot: content that cannot render never costs the budget.
	msg, err := m.renderForShow(ctx, s, ws, req.Content, req.Variables, to)
	if err != nil {
		return failedContent(err)
	}
	// A System sender that names no From cannot send: refuse before a slot is taken.
	from, name := messaging.EffectiveFrom(m.system, "", "")
	if from == "" {
		return Result{Outcome: Refused, Refusal: RefuseNoSystemSender}, nil
	}
	if m.testBudget != nil {
		refusal, err := m.testBudget.TakeTestSend(ctx, userID, s.WorkspaceID())
		if err != nil {
			return Result{}, fmt.Errorf("outbound: test send budget: %w", err)
		}
		if refusal.Wait > 0 {
			return Result{}, &ratelimit.WaitError{Policy: ratelimit.PolicyTestSend, Refusal: refusal, At: m.testNow()}
		}
	}
	msg.Unsigned = true
	res, err := m.sendTestMessage(ctx, s, Route{Sender: emailAdapter{sender: m.system}}, sendAs{address: from, name: name}, msg, to)
	if res.Outcome == Sent {
		res.Sender = SenderSystem
	}
	return res, err
}

// PreviewEmail renders an unsaved email for its editor's Preview: the content a save would store, in
// the Brand kit's style when it names none, shown as a marketing send renders it (ADR 0256): the
// footer and its fallback lines, the wrapped links and the pixel, every token inert. A document or
// style the Email blocks refuse is the save's refusal. It writes nothing.
func (m *Module) PreviewEmail(ctx context.Context, s *scoped.Scoped, in brandkits.PreviewInput) (string, error) {
	body, err := brandkits.New().Preview(ctx, s, in)
	if err != nil {
		return "", err
	}
	shown, err := m.RenderForShow(ctx, s, EmailContent{Body: body})
	if err != nil {
		return "", err
	}
	return shown.HTML, nil
}
