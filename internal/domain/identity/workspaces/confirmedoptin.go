package workspaces

import (
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// ConfirmationEmail is the Workspace's confirmation email as it goes out (ADR 0013): the settings
// it stores, each unset one read as the Instance's default naming the Workspace. The frame around
// them (the Confirm button with its link, the postal address) is fixed by sphericon.
type ConfirmationEmail struct {
	// FromEmail is "" while the email is not set up.
	FromEmail emailaddress.Address
	FromName  string
	Subject   string
	Intro     string
	// ButtonLabel and Closing are the Confirm button's label and the line under it.
	ButtonLabel string
	Closing     string
}

// ConfirmationEmailDefaults are the texts the confirmation email goes out with where the
// Workspace sets none: the Instance's, naming the Workspace.
type ConfirmationEmailDefaults struct {
	FromName    string
	Subject     string
	Intro       string
	ButtonLabel string
	Closing     string
}

// ConfirmationEmailSettings is the confirmation email as a person edits it: what the Workspace
// stores, nil where it keeps the default, beside the defaults and the Workspace's revision.
type ConfirmationEmailSettings struct {
	FromEmail   *emailaddress.Address
	FromName    *string
	Subject     *string
	Intro       *string
	ButtonLabel *string
	Closing     *string
	Defaults    ConfirmationEmailDefaults
	Revision    int64
}

// ConfirmationEmailSettingsOf is the confirmation email's settings of ws, its defaults in English,
// as everything the app puts into a message (ADR 0381), and read now, so a rename of the Workspace
// carries into them.
func ConfirmationEmailSettingsOf(ws *ent.Workspace) ConfirmationEmailSettings {
	named := map[string]any{"Workspace": ws.Name}
	return ConfirmationEmailSettings{
		FromEmail:   ws.ConfirmationFromEmail,
		FromName:    ws.ConfirmationFromName,
		Subject:     ws.ConfirmationSubject,
		Intro:       ws.ConfirmationIntro,
		ButtonLabel: ws.ConfirmationButtonLabel,
		Closing:     ws.ConfirmationClosing,
		Defaults: ConfirmationEmailDefaults{
			FromName:    ws.Name,
			Subject:     i18n.TIn(i18n.English, i18n.EmailConfirmationRequestSubject, named),
			Intro:       i18n.TIn(i18n.English, i18n.EmailConfirmationRequestIntro, named),
			ButtonLabel: i18n.TIn(i18n.English, i18n.EmailConfirmationRequestConfirm, nil),
			Closing:     i18n.TIn(i18n.English, i18n.EmailConfirmationRequestNotAsked, named),
		},
		Revision: ws.Revision,
	}
}

// ConfirmationEmailOf is the confirmation email of ws as it goes out: each text the Workspace
// sets, or its default.
func ConfirmationEmailOf(ws *ent.Workspace) ConfirmationEmail {
	set := ConfirmationEmailSettingsOf(ws)
	return ConfirmationEmail{
		FromEmail:   lo.FromPtr(set.FromEmail),
		FromName:    lo.FromPtrOr(set.FromName, set.Defaults.FromName),
		Subject:     lo.FromPtrOr(set.Subject, set.Defaults.Subject),
		Intro:       lo.FromPtrOr(set.Intro, set.Defaults.Intro),
		ButtonLabel: lo.FromPtrOr(set.ButtonLabel, set.Defaults.ButtonLabel),
		Closing:     lo.FromPtrOr(set.Closing, set.Defaults.Closing),
	}
}

// PreferenceEmailOf uses the configured From, subject and introduction of the Workspace's
// confirmation email; the button and the closing line of the fresh link are the app's, not the
// confirmation's. Where it sets no words, the fresh link has its own default subject, in the language of the page it
// was asked for on, and needs no introduction.
func PreferenceEmailOf(ws *ent.Workspace, page i18n.Language) ConfirmationEmail {
	set := ConfirmationEmailSettingsOf(ws)
	return ConfirmationEmail{
		FromEmail: lo.FromPtr(set.FromEmail),
		FromName:  lo.FromPtrOr(set.FromName, set.Defaults.FromName),
		Subject:   lo.FromPtrOr(set.Subject, i18n.TIn(page, i18n.EmailPreferenceLinkSubject, nil)),
		Intro:     lo.FromPtr(set.Intro),
	}
}

// HasConfirmationEmail reports whether the Workspace has its confirmation email set up: it has a
// From, which was on a verified Sending domain when it was saved. Without it confirmed opt-in
// cannot be turned on and no confirmation email is requested (ErrConfirmationEmailRequired).
func HasConfirmationEmail(ws *ent.Workspace) bool {
	return ws.ConfirmationFromEmail != nil
}

// RequireConfirmationEmail refuses with ErrConfirmationEmailRequired while ws has no confirmation
// email set up: a Confirmation request has nothing to send (ADR 0013).
func RequireConfirmationEmail(ws *ent.Workspace) error {
	if !HasConfirmationEmail(ws) {
		return ErrConfirmationEmailRequired
	}
	return nil
}

var (
	// ErrConfirmationEmailRequired refuses confirmed opt-in, or a Confirmation request, while the
	// Workspace has no confirmation email set up (ADR 0013).
	ErrConfirmationEmailRequired = validation.Conflict(
		"workspaces: no confirmation email set up", i18n.ErrorsConfirmationEmailRequired).Coded(validation.CodeConfirmationEmailRequired)
	// ErrConfirmationFromNotVerified refuses a confirmation email From whose domain is not a
	// verified Sending domain of the Workspace; the refusal names the domain.
	ErrConfirmationFromNotVerified = validation.RefuseField(fieldname.FromEmail,
		"workspaces: the confirmation email's from must be on a verified sending domain", i18n.ErrorsConfirmationFromNotVerified)
)

// UnverifiedConfirmationFrom refuses a confirmation email From on the named domain.
func UnverifiedConfirmationFrom(domain string) error {
	return ErrConfirmationFromNotVerified.With(i18n.Raw(domain))
}

// SetConfirmationEmailInput is the confirmation email's settings, saved on Revision (ADR 0119).
// FromEmail is required; any other text that is nil or blank goes back to the default.
type SetConfirmationEmailInput struct {
	Revision    *int64
	FromEmail   string
	FromName    *string
	Subject     *string
	Intro       *string
	ButtonLabel *string
	Closing     *string
}

// ConfirmedOptInSwitch decides a switch of ws's confirmed opt-in to on, made on revision (ADR
// 0013, ADR 0119), before anything is written for it: whether it changes the Workspace (a switch to
// the state it is in changes nothing), refused with ErrRevisionChanged on a revision the Workspace
// has moved past (a nil revision names none, ADR 0205), and turning it on with
// ErrConfirmationEmailRequired while the Workspace has no confirmation email set up.
func ConfirmedOptInSwitch(ws *ent.Workspace, revision *int64, on bool) (changes bool, err error) {
	switch {
	case ws.RequireConfirmedOptIn == on:
		return false, nil
	case revision != nil && ws.Revision != *revision:
		return false, ErrRevisionChanged
	case on && !HasConfirmationEmail(ws):
		return false, ErrConfirmationEmailRequired
	}
	return true, nil
}
