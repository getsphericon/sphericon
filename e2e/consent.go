//go:build e2e

package e2e

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"strings"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// OneClickEncoding is how a mailbox provider encodes the one-click POST body. RFC 8058 §3.1
// allows both, and providers differ, so the endpoint must take either.
type OneClickEncoding int

const (
	// OneClickMultipart is multipart/form-data, the encoding RFC 8058 recommends.
	OneClickMultipart OneClickEncoding = iota
	// OneClickURLEncoded is application/x-www-form-urlencoded.
	OneClickURLEncoded
)

// OneClickUnsubscribe performs the RFC 8058 one-click request exactly as a mailbox
// provider would: it uses only the https URL from the message's List-Unsubscribe
// header and the body from List-Unsubscribe-Post, sends it in the given encoding, and
// requires success (2xx).
func (w *Workspace) OneClickUnsubscribe(msg Message, enc OneClickEncoding) {
	w.t.Helper()
	target := msg.UnsubscribeURL()
	require.NotEmpty(w.t, target, "List-Unsubscribe carries an http(s) URL, got %q", msg.Header("List-Unsubscribe"))
	key, value, found := strings.Cut(msg.OneClickBody(), "=")
	require.True(w.t, found && key == "List-Unsubscribe" && value == "One-Click",
		"List-Unsubscribe-Post announces one-click, got %q", msg.OneClickBody())

	var body bytes.Buffer
	contentType := "application/x-www-form-urlencoded"
	switch enc {
	case OneClickMultipart:
		form := multipart.NewWriter(&body)
		require.NoError(w.t, form.WriteField(key, value))
		require.NoError(w.t, form.Close())
		contentType = form.FormDataContentType()
	case OneClickURLEncoded:
		body.WriteString(msg.OneClickBody())
	}
	req, err := http.NewRequestWithContext(w.t.Context(), http.MethodPost, target, &body)
	require.NoError(w.t, err)
	req.Header.Set("Content-Type", contentType)
	res, err := http.DefaultClient.Do(req)
	require.NoError(w.t, err)
	out, err := io.ReadAll(res.Body)
	require.NoError(w.t, err)
	require.NoError(w.t, res.Body.Close())
	require.Equalf(w.t, 2, res.StatusCode/100, "one-click POST to %s answered %d: %s", target, res.StatusCode, out)
}

// PrefetchUnsubscribe requests the message's List-Unsubscribe URL the way a link scanner or a
// mail client's preview does, with HEAD and then GET and without following redirects, and requires
// that neither fails. A safe request must never opt the Contact out.
func (w *Workspace) PrefetchUnsubscribe(msg Message) {
	w.t.Helper()
	target := msg.UnsubscribeURL()
	require.NotEmpty(w.t, target, "List-Unsubscribe carries an http(s) URL")
	for _, method := range []string{http.MethodHead, http.MethodGet} {
		req, err := http.NewRequestWithContext(w.t.Context(), method, target, http.NoBody)
		require.NoError(w.t, err)
		res, err := noRedirects.Do(req)
		require.NoError(w.t, err)
		drain(w.t, res)
		require.Less(w.t, res.StatusCode, http.StatusBadRequest, "%s %s answered %d", method, target, res.StatusCode)
	}
}

// UnsubscribeFromFooter is the recipient pressing the unsubscribe link in the email's footer: the
// link answers 303 to the Preference page, which reads its token from its own address, and the
// first action performs the opt-out through the site API, as a visitor who is not signed in.
func (w *Workspace) UnsubscribeFromFooter(msg Message) {
	w.t.Helper()
	visitor, token, page := w.preferencesFromFooter(msg)
	first, ok := page.FirstAction.Get()
	require.True(w.t, ok, "the message's source is offered first")
	_, err := visitor.SitePublicPreferencesCreateOptOut(w.t.Context(), &siteapi.SitePreferenceOptOutInput{
		Source: siteapi.NewOptSendingSourceInput(siteapi.SendingSourceInput(first)),
	}, siteapi.SitePublicPreferencesCreateOptOutParams{Token: token})
	require.NoError(w.t, err, "opt out of the first source")
}

// ReturnToSourceFromFooter follows a recent message and returns to the source it names.
func (w *Workspace) ReturnToSourceFromFooter(msg Message) {
	w.t.Helper()
	visitor, token, page := w.preferencesFromFooter(msg)
	require.Equal(w.t, siteapi.SitePreferenceGrantDirect, page.Widening)
	first, ok := page.FirstAction.Get()
	require.True(w.t, ok, "the message's source is offered first")
	_, err := visitor.SitePublicPreferencesCreateReturn(w.t.Context(), &siteapi.SitePreferenceReturnInput{
		Source: siteapi.SendingSourceInput(first),
	}, siteapi.SitePublicPreferencesCreateReturnParams{Token: token})
	require.NoError(w.t, err, "return to the first source")
}

// preferencesFromFooter opens the Preference page from the unsubscribe link in the email's footer,
// as a visitor who is not signed in, and returns the visitor, the page's token and what it shows.
func (w *Workspace) preferencesFromFooter(msg Message) (visitor *siteapi.Client, token string, page *siteapi.SitePreferencePage) {
	w.t.Helper()
	token = w.linkedPageToken(msg, "/e/u/", "/preferences")
	visitor = w.anonymousSite()
	page, err := visitor.SitePublicPreferencesRead(w.t.Context(), siteapi.SitePublicPreferencesReadParams{Token: token})
	require.NoError(w.t, err, "read the Preference page")
	return visitor, token, page
}

// RequireUnsubscribed asserts, through the external API, that the Contact with this
// email has opted out of Broadcasts. The API reads it from the Contact's data export
// (its opt-outs); the opt-out is recorded asynchronously, so it is polled.
func (w *Workspace) RequireUnsubscribed(email string) {
	w.t.Helper()
	eventually(w.t, func() (bool, error) {
		doc, found, err := w.contactExport(email)
		return found && lo.ContainsBy(doc.Unsubscribes, func(u externalapi.ContactExportUnsubscribe) bool {
			return strings.EqualFold(u.Destination, email) && u.SendingSource.Kind == externalapi.SendingSourceKindBroadcasts
		}), err
	}, "%s never read as unsubscribed from broadcasts", email)
}

// ServerUnsubscribes is the customer's server clearing the box for marketing email in its own account
// page: it records, through the external API with the Workspace's token, an opt-out of Broadcasts.
func (w *Workspace) ServerUnsubscribes(email string) {
	w.t.Helper()
	_, err := w.api.UnsubscribesCreate(w.t.Context(), &externalapi.CreateUnsubscribeInput{
		Destination: email,
		SendingSource: externalapi.NewOptSendingSourceInput(externalapi.SendingSourceInput{
			Kind: externalapi.SendingSourceKindBroadcasts,
		}),
	}, externalapi.UnsubscribesCreateParams{})
	require.NoError(w.t, err, "record the opt-out")
}

// ServerLiftsUnsubscribe is the customer's server ticking the box again: it lifts, through the
// external API, the opt-out of Broadcasts it recorded, and requires that one was lifted.
func (w *Workspace) ServerLiftsUnsubscribe(email string) {
	w.t.Helper()
	lifted, err := w.api.UnsubscribeLiftsCreate(w.t.Context(), &externalapi.CreateUnsubscribeInput{Destination: email}, externalapi.UnsubscribeLiftsCreateParams{})
	require.NoError(w.t, err, "lift the opt-out")
	require.True(w.t, lifted.Lifted, "an opt-out of %s stood", email)
}

// contactExport reads the data export of the Contact with this email through the external API.
// It reports not found while the API answers anything but the export (the Contact cannot be read
// yet), and an error when the call or the export itself fails.
func (w *Workspace) contactExport(email string) (doc externalapi.ContactExportDocument, found bool, err error) {
	w.t.Helper()
	res, err := w.api.PrivacyDataExportsCreate(w.t.Context(), &externalapi.PrivacyRequestInput{Email: externalapi.EmailAddress(email)})
	if err != nil {
		return doc, false, err
	}
	dl, isDL := res.(*externalapi.PrivacyDataExportsCreateOKHeaders)
	if !isDL {
		return doc, false, nil
	}
	raw, err := io.ReadAll(dl.Response)
	if err != nil {
		return doc, false, err
	}
	if err := doc.Decode(jx.DecodeBytes(raw)); err != nil {
		return doc, false, err
	}
	return doc, true, nil
}

// exportedContact is the data export of the Contact with this email, which must be readable now.
func (w *Workspace) exportedContact(email string) externalapi.ContactExportDocument {
	w.t.Helper()
	doc, found, err := w.contactExport(email)
	require.NoError(w.t, err, "export of %s", email)
	require.True(w.t, found, "export of %s", email)
	return doc
}

// RequireConfirmedOptIn sets up the Workspace's confirmation email, from its own From and with
// subject, and turns confirmed opt-in on, as its owner does in the settings: only a person turns the
// policy on (ADR 0013), so the step goes through the SPA's API.
func (w *Workspace) RequireConfirmedOptIn(subject string) {
	w.t.Helper()
	w.setConfirmationEmail(subject)
	_, err := w.site.SiteWorkspacesSetConfirmedOptIn(w.t.Context(), &siteapi.SiteSetConfirmedOptInInput{Enabled: true},
		siteapi.SiteWorkspacesSetConfirmedOptInParams{WorkspaceID: w.workspaceID})
	require.NoError(w.t, err, "turn confirmed opt-in on")
}

func (w *Workspace) setConfirmationEmail(subject string) {
	w.t.Helper()
	_, err := w.site.SiteWorkspacesSetConfirmedOptIn(w.t.Context(), &siteapi.SiteSetConfirmedOptInInput{
		ConfirmationEmail: siteapi.NewOptSiteUpdateConfirmationEmailInput(siteapi.SiteUpdateConfirmationEmailInput{
			FromEmail: siteapi.EmailAddress(w.FromEmail), Subject: siteapi.NewOptString(subject),
		}),
	}, siteapi.SiteWorkspacesSetConfirmedOptInParams{WorkspaceID: w.workspaceID})
	require.NoError(w.t, err, "set up the confirmation email")
}

// RequestConfirmation asks, through the external API, for a confirmation email to the Contact with
// this email, which ImportContacts made.
func (w *Workspace) RequestConfirmation(email string) {
	w.t.Helper()
	result := w.upsertContacts(externalapi.UpsertContactInput{Email: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(email))})
	contactID, found := result[0].ContactID.Get()
	require.True(w.t, found, "the contact of %s", email)
	asked, err := w.api.ConfirmationRequestsCreate(w.t.Context(), externalapi.ConfirmationRequestsCreateParams{ContactID: contactID})
	require.NoError(w.t, err, "request a confirmation email")
	require.Equal(w.t, externalapi.ConfirmationRequestOutcomeSent, asked.Outcome, "request a confirmation email")
}

// ConfirmFromEmail is the recipient pressing the Confirm button of a confirmation email: the link
// answers 303 to the confirmation page, which reads its token from its own address, and the page's
// Confirm button performs the confirmation through the site API, as a visitor who is not signed in.
func (w *Workspace) ConfirmFromEmail(msg Message) {
	w.t.Helper()
	token := w.linkedPageToken(msg, "/e/confirm/", "/confirm")
	err := w.anonymousSite().SitePublicConfirmationsPerform(w.t.Context(), siteapi.SitePublicConfirmationsPerformParams{Token: token})
	require.NoError(w.t, err, "the confirmation page's Confirm")
}

// ImportRefusals imports a CSV file of Contacts as ImportCSV does, but with its column at mapped
// as a refusal column of email: a cell that is one of values records an Unsubscribe of
// everything, `via: imported` (ADR 0138). It returns the import as it ended.
func (w *Workspace) ImportRefusals(file string, at int, values ...string) *siteapi.SiteContactImport {
	w.t.Helper()
	return w.importCSV(file, func(m *siteapi.ContactImportMappingInput) {
		m.Columns[at] = siteapi.ContactImportColumnInput{OneOf: siteapi.NewContactImportRefusalColumnInputContactImportColumnInputSum(siteapi.ContactImportRefusalColumnInput{
			Kind: siteapi.ContactImportRefusalColumnInputKindRefusal, Channel: siteapi.ContactImportRefusalChannelEmail,
			Values: lo.Map(values, func(v string, _ int) siteapi.ContactImportRefusalValueInput {
				return siteapi.ContactImportRefusalValueInput{Value: v, Refusal: siteapi.ContactImportRefusalUnsubscribeEverything, TopicID: siteapi.NilEntityID{Null: true}}
			}),
		})}
	})
}

// RequireEmailOptedOutOfAutomation reads the Contact's consent as its page does, through the SPA's
// API, until its email address holds a standing opt-out of the Automation made by a message's link
// that names the Automation's message, and returns the email Channel as the page shows it. The
// opt-out is recorded asynchronously, so it is polled.
func (w *Workspace) RequireEmailOptedOutOfAutomation(contactID, automationID externalapi.EntityID) siteapi.ChannelConsent {
	w.t.Helper()
	var email siteapi.ChannelConsent
	eventually(w.t, func() (bool, error) {
		var found bool
		var err error
		email, found, err = w.emailConsent(contactID)
		return found && lo.ContainsBy(email.OptOuts, func(o siteapi.StandingOptOut) bool {
			return o.SendingSource.Kind == siteapi.SendingSourceKindAutomation &&
				o.SendingSource.AutomationID == siteapi.NewOptEntityID(siteapi.EntityID(automationID)) &&
				o.Via == siteapi.NewNilOptOutVia(siteapi.OptOutViaLink) &&
				!o.Message.Null && o.Message.Value.AutomationID == siteapi.NewNilEntityID(siteapi.EntityID(automationID))
		}), err
	}, "the Contact's email never read as opted out of the Automation by its message's link")
	return email
}

// emailConsent reads the Contact's consent as its page does, through the SPA's API, and returns the
// email Channel of it; found is false when the page shows none.
func (w *Workspace) emailConsent(contactID externalapi.EntityID) (email siteapi.ChannelConsent, found bool, err error) {
	w.t.Helper()
	read, err := w.site.SiteContactConsentsGet(w.t.Context(), siteapi.SiteContactConsentsGetParams{
		WorkspaceID: w.workspaceID, ContactID: siteapi.EntityID(contactID),
	})
	if err != nil {
		return email, false, err
	}
	email, found = lo.Find(read.Channels, func(c siteapi.ChannelConsent) bool { return c.Channel == siteapi.ChannelStateChannelEmail })
	return email, found, nil
}

// RequireSkippedSend asserts, through the external API, that a send of the Automation to the
// Contact with this email was Skipped for the reason: the Contact's data export lists its Outbound
// message. The send runs asynchronously, so it is polled.
func (w *Workspace) RequireSkippedSend(email string, automationID externalapi.EntityID, reason externalapi.SkippedReason) {
	w.t.Helper()
	eventually(w.t, func() (bool, error) {
		doc, found, err := w.contactExport(email)
		return found && lo.ContainsBy(doc.OutboundMessages, func(m externalapi.ContactExportOutboundMessage) bool {
			return m.DeliveryState == "skipped" && m.SkippedReason == externalapi.NewNilSkippedReason(reason) &&
				m.SendingSource.Value.Kind == externalapi.SendingSourceKindAutomation &&
				m.SendingSource.Value.AutomationID == externalapi.NewOptEntityID(automationID)
		}), err
	}, "no send of the Automation to %s was Skipped as %s", email, reason)
}

// RequireOptedOutByAction asserts, through the console's read of the Contact's consent, that the
// Contact's email holds a standing opt-out of everything that a Rule's Action recorded (`action`).
// The Rule acts on a queue after the Event is recorded, so it is polled.
func (w *Workspace) RequireOptedOutByAction(contactID externalapi.EntityID) {
	w.t.Helper()
	eventually(w.t, func() (bool, error) {
		email, found, err := w.emailConsent(contactID)
		return found && email.State == siteapi.ChannelStateOptedOut && lo.ContainsBy(email.OptOuts, func(o siteapi.StandingOptOut) bool {
			return o.SendingSource.Kind == siteapi.SendingSourceKindEverything && o.Via == siteapi.NewNilOptOutVia(siteapi.OptOutViaAction)
		}), err
	}, "the Contact's email never read as opted out of everything by an Action")
}

// CreateTopic creates a Topic (ADR 0276) through the console's API, named after the test, and returns its id.
func (w *Workspace) CreateTopic() externalapi.EntityID {
	w.t.Helper()
	// The Workspace's API token carries no topics scope: a person makes the Topic in the console.
	res, err := w.site.SiteTopicsCreate(w.t.Context(), &siteapi.SiteCreateTopicInput{Name: siteapi.Name("e2e topic " + uniq())},
		siteapi.SiteTopicsCreateParams{WorkspaceID: w.workspaceID})
	require.NoError(w.t, err, "create topic")
	return externalapi.EntityID(res.ID)
}

// RequireSkippedSendsUnderTopic asserts, through the external API, that the Contact with this email
// has `want` Outbound messages sent under the Topic that were Skipped for the reason: an Automation of the
// Topic sends under it. The sends run asynchronously, so it is polled.
func (w *Workspace) RequireSkippedSendsUnderTopic(email string, topicID externalapi.EntityID, reason externalapi.SkippedReason, want int) {
	w.t.Helper()
	eventually(w.t, func() (bool, error) {
		doc, found, err := w.contactExport(email)
		return found && len(lo.Filter(doc.OutboundMessages, func(m externalapi.ContactExportOutboundMessage, _ int) bool {
			return m.DeliveryState == "skipped" && m.SkippedReason == externalapi.NewNilSkippedReason(reason) &&
				m.SendingSource.Value.Kind == externalapi.SendingSourceKindTopic &&
				m.SendingSource.Value.TopicID == externalapi.NewOptEntityID(topicID)
		})) == want, err
	}, "%d sends under the Topic to %s were never Skipped as %s", want, email, reason)
}

// leaveEverythingFromBroadcast follows the footer of a received Broadcast and leaves all email.
func (w *Workspace) leaveEverythingFromBroadcast(to string) (visitor *siteapi.Client, token string, original Message) {
	w.t.Helper()
	subject := "Before leaving everything " + uniq()
	w.SendBroadcast(Broadcast{Subject: subject, Doc: Paragraph("News")})
	original = w.Inbox.Wait(Match{To: to, Subject: subject})
	token = w.linkedPageToken(original, "/e/u/", "/preferences")
	visitor = w.anonymousSite()
	_, err := visitor.SitePublicPreferencesCreateOptOut(w.t.Context(), &siteapi.SitePreferenceOptOutInput{
		Source: siteapi.NewOptSendingSourceInput(siteapi.SendingSourceInput{Kind: siteapi.SendingSourceKindEverything}),
	}, siteapi.SitePublicPreferencesCreateOptOutParams{Token: token})
	require.NoError(w.t, err, "opt out of everything from the Preference page")
	return visitor, token, original
}

func (w *Workspace) requireEverythingReturn(hook *Hook, to, via string) {
	w.t.Helper()
	var body struct {
		Type    string `json:"type"`
		Subject string `json:"subject"`
		Data    struct {
			Source string `json:"source"`
			Via    string `json:"via"`
		} `json:"data"`
	}
	require.NoError(w.t, json.Unmarshal([]byte(hook.Wait().Body), &body))
	require.Equal(w.t, "email.resubscribed", body.Type)
	require.Equal(w.t, to, body.Subject)
	require.Equal(w.t, "everything", body.Data.Source)
	require.Equal(w.t, via, body.Data.Via)
}

func (w *Workspace) requireEverythingWidening(visitor *siteapi.Client, token string, want siteapi.SitePreferenceWidening) *siteapi.SitePreferencePage {
	w.t.Helper()
	page, err := visitor.SitePublicPreferencesRead(w.t.Context(), siteapi.SitePublicPreferencesReadParams{Token: token})
	require.NoError(w.t, err, "read the Preference page")
	choice, found := lo.Find(page.Sources, func(choice siteapi.SitePreferenceSource) bool {
		return choice.Source.Kind == siteapi.SendingSourceKindEverything
	})
	require.True(w.t, found, "the page offers the everything source")
	require.Equal(w.t, siteapi.SitePreferenceSourceStateOptedOut, choice.State)
	got, set := choice.Widening.Get()
	require.True(w.t, set, "the page says how the recipient can return from everything")
	require.Equal(w.t, want, got)
	return page
}

// RecordEmailOptOutOfTopic records the Contact's opt-out through the console's API.
func (w *Workspace) RecordEmailOptOutOfTopic(contactID, topicID externalapi.EntityID) {
	w.t.Helper()
	err := w.site.SiteContactOptOutsCreate(w.t.Context(), &siteapi.ContactOptOutInput{
		Channel: siteapi.ChannelStateChannelEmail,
		SendingSource: siteapi.SendingSourceInput{
			Kind: siteapi.SendingSourceKindTopic, TopicID: siteapi.NewOptEntityID(siteapi.EntityID(topicID)),
		},
	}, siteapi.SiteContactOptOutsCreateParams{WorkspaceID: w.workspaceID, ContactID: siteapi.EntityID(contactID)})
	require.NoError(w.t, err, "record the Topic opt-out")
}

// ArchiveTopic archives a Topic through the console's API.
func (w *Workspace) ArchiveTopic(topicID externalapi.EntityID) {
	w.t.Helper()
	err := w.site.SiteTopicsArchive(w.t.Context(), siteapi.SiteTopicsArchiveParams{
		WorkspaceID: w.workspaceID, TopicID: siteapi.EntityID(topicID),
	})
	require.NoError(w.t, err, "archive Topic")
}

// RestoreTopic restores an archived Topic through the console's API.
func (w *Workspace) RestoreTopic(topicID externalapi.EntityID) {
	w.t.Helper()
	err := w.site.SiteTopicsUnarchive(w.t.Context(), siteapi.SiteTopicsUnarchiveParams{
		WorkspaceID: w.workspaceID, TopicID: siteapi.EntityID(topicID),
	})
	require.NoError(w.t, err, "restore Topic")
}
