package whatsapptemplate_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/whatsapptemplate"
	"github.com/getsphericon/sphericon/internal/vocabulary/whatsappmessage"
)

const (
	unsubscribeLink = "https://t.example.com/e/u/token"
	shopURL         = "https://shop.example.com/{{1}}"
)

func sale() whatsapptemplate.Template {
	image := whatsappmessage.Image
	return whatsapptemplate.Template{
		Name: "sale", Language: "en_US", Approved: true, Marketing: true, Fillable: true,
		Body:   []whatsapptemplate.Variable{{Placeholder: "1"}},
		Header: []whatsapptemplate.Variable{{Placeholder: "title", ParameterName: "title"}},
		Media:  &image,
		Buttons: []whatsapptemplate.Button{
			{Index: 0},
			{Index: 1, URL: shopURL, Variables: []whatsapptemplate.Variable{{Placeholder: "1"}}},
		},
	}
}

func written() whatsappmessage.Content {
	return whatsappmessage.Content{
		TemplateName: "sale", TemplateLanguage: "en_US",
		Body:        []whatsappmessage.Variable{{Placeholder: "1", Value: "a"}},
		HeaderText:  &whatsappmessage.Variable{Placeholder: "title", ParameterName: "title", Value: "b"},
		HeaderMedia: &whatsappmessage.Media{Kind: whatsappmessage.Image, URL: "https://cdn.example.com/a.png"},
		Buttons:     []whatsappmessage.Button{{Index: 1, URL: shopURL, Suffix: "spring"}},
	}
}

func TestJudge(t *testing.T) {
	for _, c := range []struct {
		name     string
		template func(*whatsapptemplate.Template)
		content  func(*whatsappmessage.Content)
		want     whatsapptemplate.Verdict
	}{
		{name: "every value written", want: whatsapptemplate.Sendable},
		{name: "another name", content: func(c *whatsappmessage.Content) { c.TemplateName = "gone" }, want: whatsapptemplate.Missing},
		{name: "another language", content: func(c *whatsappmessage.Content) { c.TemplateLanguage = "es" }, want: whatsapptemplate.Missing},
		{name: "not approved", template: func(t *whatsapptemplate.Template) { t.Approved = false }, want: whatsapptemplate.NotApproved},
		{name: "not marketing", template: func(t *whatsapptemplate.Template) { t.Marketing = false }, want: whatsapptemplate.NotMarketing},
		{name: "not fillable", template: func(t *whatsapptemplate.Template) { t.Fillable = false }, want: whatsapptemplate.Unsupported},
		{name: "no body value", content: func(c *whatsappmessage.Content) { c.Body = nil }, want: whatsapptemplate.Unmapped},
		{name: "a blank body value", content: func(c *whatsappmessage.Content) { c.Body[0].Value = " " }, want: whatsapptemplate.Unmapped},
		{name: "another placeholder", content: func(c *whatsappmessage.Content) { c.Body[0].Placeholder = "2" }, want: whatsapptemplate.Unmapped},
		{name: "another parameter name", content: func(c *whatsappmessage.Content) { c.Body[0].ParameterName = "x" }, want: whatsapptemplate.Unmapped},
		{name: "no header value", content: func(c *whatsappmessage.Content) { c.HeaderText = nil }, want: whatsapptemplate.Unmapped},
		{name: "no media", content: func(c *whatsappmessage.Content) { c.HeaderMedia = nil }, want: whatsapptemplate.Unmapped},
		{name: "media of another kind", content: func(c *whatsappmessage.Content) { c.HeaderMedia.Kind = whatsappmessage.Video }, want: whatsapptemplate.Unmapped},
		{name: "a blank media URL", content: func(c *whatsappmessage.Content) { c.HeaderMedia.URL = "" }, want: whatsapptemplate.Unmapped},
		{name: "media the template takes none of", template: func(t *whatsapptemplate.Template) { t.Media = nil }, want: whatsapptemplate.Unmapped},
		{name: "no button value", content: func(c *whatsappmessage.Content) { c.Buttons = nil }, want: whatsapptemplate.Unmapped},
		{name: "a stale button URL", content: func(c *whatsappmessage.Content) { c.Buttons[0].URL = "https://old.example.com/{{1}}" }, want: whatsapptemplate.Unmapped},
		{name: "another button", content: func(c *whatsappmessage.Content) { c.Buttons[0].Index = 0 }, want: whatsapptemplate.Unmapped},
		{name: "a blank suffix", content: func(c *whatsappmessage.Content) { c.Buttons[0].Suffix = "" }, want: whatsapptemplate.Unmapped},
		{
			name:    "the unsubscribe link on another host",
			content: func(c *whatsappmessage.Content) { c.Buttons[0].Suffix = "{{ unsubscribe_url }}" },
			want:    whatsapptemplate.Sendable,
		},
		{
			name: "the unsubscribe link on a tracking path it does not begin with",
			template: func(t *whatsapptemplate.Template) {
				t.Buttons[1].URL = "https://t.example.com/c/{{1}}"
			},
			content: func(c *whatsappmessage.Content) {
				c.Buttons[0].URL, c.Buttons[0].Suffix = "https://t.example.com/c/{{1}}", "{{ unsubscribe_url }}"
			},
			want: whatsapptemplate.UnsubscribeBroken,
		},
		{
			name: "another suffix on that path",
			template: func(t *whatsapptemplate.Template) {
				t.Buttons[1].URL = "https://t.example.com/c/{{1}}"
			},
			content: func(c *whatsappmessage.Content) { c.Buttons[0].URL = "https://t.example.com/c/{{1}}" },
			want:    whatsapptemplate.Sendable,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			template, content := sale(), written()
			apply(c.template, &template)
			apply(c.content, &content)

			assert.Equal(t, c.want, whatsapptemplate.Judge(content, []whatsapptemplate.Template{template}, unsubscribeLink))
		})
	}
}

// apply is change on v, when there is one.
func apply[T any](change func(*T), v *T) {
	if change != nil {
		change(v)
	}
}

func TestUnsubscribeFit(t *testing.T) {
	for _, c := range []struct {
		name, button, link string
		opens, breaks      bool
	}{
		{name: "the whole link is the suffix", button: "https://t.example.com/{{1}}", link: unsubscribeLink, opens: true},
		{name: "a path the link begins with", button: "https://t.example.com/e/u/{{1}}", link: unsubscribeLink, opens: true},
		{name: "a host in another case", button: "https://T.example.com/c/{{1}}", link: unsubscribeLink, breaks: true},
		{name: "a path the link does not begin with", button: "https://t.example.com/c/{{1}}", link: unsubscribeLink, breaks: true},
		{name: "no path before the variable", button: "https://t.example.com{{1}}", link: unsubscribeLink, breaks: true},
		{name: "another scheme", button: "http://t.example.com/{{1}}", link: unsubscribeLink, breaks: true},
		{name: "another host", button: shopURL, link: unsubscribeLink},
		{name: "no variable", button: "https://t.example.com/c", link: unsubscribeLink},
		{name: "no link", button: "https://t.example.com/c/{{1}}"},
		{name: "no host", button: "{{1}}", link: unsubscribeLink},
	} {
		t.Run(c.name, func(t *testing.T) {
			opens, breaks := whatsapptemplate.UnsubscribeFit(c.button, c.link)

			assert.Equal(t, [2]bool{c.opens, c.breaks}, [2]bool{opens, breaks})
		})
	}
}
