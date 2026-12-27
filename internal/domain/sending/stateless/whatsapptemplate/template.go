// Package whatsapptemplate judges a WhatsApp message's content against the templates its number's
// Messaging account holds (ADR 0078): whether the template it names may be sent with the values
// written, and what a URL button does with the unsubscribe link.
package whatsapptemplate

import (
	"net/url"
	"slices"
	"strings"

	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/vocabulary/whatsappmessage"
)

// Variable is one variable of a template's text or button URL: what stands between its braces, and
// the name its value is sent under, empty for a numbered one.
type Variable struct {
	Placeholder, ParameterName string
}

// Button is one button of a template: its place among them, its URL, empty for a button that is no
// link, and the URL's variables.
type Button struct {
	Index     int
	URL       string
	Variables []Variable
}

// Template is a template as the Messaging account holds it now.
type Template struct {
	Name, Language string
	// Approved, Marketing and Fillable are what a marketing send needs of it: approved by Meta, of
	// the marketing category and taking only values a send can carry.
	Approved, Marketing, Fillable bool
	// Body and Header are the variables of the two texts.
	Body, Header []Variable
	// Media is the kind of file the header takes, nil for none.
	Media   *whatsappmessage.MediaKind
	Buttons []Button
}

// Verdict is why a content may not be sent, or that it may.
type Verdict string

const (
	Sendable     Verdict = "sendable"
	Missing      Verdict = "missing"
	NotApproved  Verdict = "not_approved"
	NotMarketing Verdict = "not_marketing"
	Unsupported  Verdict = "unsupported"
	// Unmapped: the values are not those of the template's variables.
	Unmapped Verdict = "unmapped"
	// UnsubscribeBroken: a button's suffix holds the unsubscribe link, which would make a broken one.
	UnsubscribeBroken Verdict = "unsubscribe_broken"
)

// Judge is what the template content names, among templates, makes of content. unsubscribeLink is an
// unsubscribe link of the Workspace, "" when it has none.
func Judge(content whatsappmessage.Content, templates []Template, unsubscribeLink string) Verdict {
	i := slices.IndexFunc(templates, func(t Template) bool {
		return t.Name == content.TemplateName && t.Language == content.TemplateLanguage
	})
	switch {
	case i < 0:
		return Missing
	case !templates[i].Approved:
		return NotApproved
	case !templates[i].Marketing:
		return NotMarketing
	case !templates[i].Fillable:
		return Unsupported
	case !maps(content, templates[i]):
		return Unmapped
	case slices.ContainsFunc(content.Buttons, func(b whatsappmessage.Button) bool {
		_, breaks := UnsubscribeFit(b.URL, unsubscribeLink)
		return breaks && emailrender.UsedFooterTags(b.Suffix).Unsubscribe
	}):
		return UnsubscribeBroken
	}
	return Sendable
}

// UnsubscribeFit is what a button of buttonURL does with the unsubscribe link written into its
// suffix. It opens that link when the URL is on the link's host and the link begins with what the URL
// puts before its variable, so that the rest of the link is the suffix. It breaks the link when the
// URL is on that host and the link does not begin so. A URL on another host does neither: the whole
// link is added to it, as an author's own redirect takes it.
func UnsubscribeFit(buttonURL, link string) (opens, breaks bool) {
	prefix, _, hasVariable := strings.Cut(buttonURL, "{{")
	button, buttonErr := url.Parse(prefix)
	unsubscribe, linkErr := url.Parse(link)
	if !hasVariable || buttonErr != nil || linkErr != nil || button.Host == "" || !strings.EqualFold(button.Host, unsubscribe.Host) {
		return false, false
	}
	// A path, "/" at least, ends the host: a prefix that stops inside a host name is another host's.
	opens = button.Path != "" && strings.HasPrefix(link, prefix)
	return opens, !opens
}

// maps reports whether content gives a value to every variable of t and to nothing else.
func maps(content whatsappmessage.Content, t Template) bool {
	written := func(v string) bool { return strings.TrimSpace(v) != "" }
	variable := func(want Variable, got whatsappmessage.Variable) bool {
		return got.Placeholder == want.Placeholder && got.ParameterName == want.ParameterName && written(got.Value)
	}
	if !slices.EqualFunc(t.Body, content.Body, variable) {
		return false
	}
	var headerText []whatsappmessage.Variable
	if content.HeaderText != nil {
		headerText = []whatsappmessage.Variable{*content.HeaderText}
	}
	if !slices.EqualFunc(t.Header, headerText, variable) {
		return false
	}
	switch {
	case t.Media == nil && content.HeaderMedia != nil:
		return false
	case t.Media != nil && (content.HeaderMedia == nil || content.HeaderMedia.Kind != *t.Media || !written(content.HeaderMedia.URL)):
		return false
	}
	var buttons []Button
	for _, b := range t.Buttons {
		if len(b.Variables) > 0 {
			buttons = append(buttons, b)
		}
	}
	return slices.EqualFunc(buttons, content.Buttons, func(want Button, got whatsappmessage.Button) bool {
		// The URL is the one the suffix is appended to when the message is sent: a stale one would
		// build a wrong suffix.
		return got.Index == want.Index && got.ParameterName == want.Variables[0].ParameterName && got.URL == want.URL && written(got.Suffix)
	})
}
