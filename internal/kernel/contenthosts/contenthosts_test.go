package contenthosts_test

import (
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/kernel/contenthosts"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/telegram"
)

// hostsOfEmail lists the hosts of an email whose body is html.
func hostsOfEmail(html string) []contenthosts.Host {
	refs := contenthosts.Of(contenthosts.Message{Channel: channels.Email, HTML: html})
	return contenthosts.List(refs)
}

// host is a host used as uses.
func host(name string, uses ...contenthosts.Use) contenthosts.Host {
	return contenthosts.Host{Host: name, Uses: uses}
}

// perRecipient is a URL as written whose host a merge tag decides, used as uses.
func perRecipient(url string, uses ...contenthosts.Use) contenthosts.Host {
	return contenthosts.Host{PerRecipient: true, URL: url, Uses: uses}
}

// A host is compared exactly (ADR 0132): a subdomain is another host, while the case, a port and a
// Unicode spelling of one host make no other.
func TestAHostIsComparedExactly(t *testing.T) {
	got := hostsOfEmail(`
		<a href="https://example.com/a">One</a>
		<a href="https://evil.example.com/b">Two</a>
		<a href="https://Example.COM:443/c">Three</a>
		<a href="https://bücher.example/x">Four</a>
		<a href="https://xn--bcher-kva.example/y">Five</a>
		<a href="//EXAMPLE.com./z">Six</a>`)

	assert.Equal(t, []contenthosts.Host{
		host("evil.example.com", contenthosts.Link),
		host("example.com", contenthosts.Link),
		host("xn--bcher-kva.example", contenthosts.Link),
	}, got)
}

// A host used by a link and by an image is listed once, as both; an image's srcset candidates are
// images too.
func TestAHostOfALinkAndAnImageIsListedOnceAsBoth(t *testing.T) {
	got := hostsOfEmail(`
		<a href="https://shop.acme.com/sale"><img src="https://cdn.acme.com/a.png" alt=""></a>
		<img src="https://shop.acme.com/banner.png" alt="">
		<picture><source srcset="https://img.acme.com/a.webp 1x, https://img2.acme.com/b,c.webp 2x"><img src="data:image/gif;base64,R0lGOD" alt=""></picture>
		<img srcset="https://dpr.acme.com/a.png 480w,https://dpr.acme.com/b.png 800w" alt="">`)

	assert.Equal(t, []contenthosts.Host{
		host("cdn.acme.com", contenthosts.Image),
		host("dpr.acme.com", contenthosts.Image),
		host("img.acme.com", contenthosts.Image),
		host("img2.acme.com", contenthosts.Image),
		host("shop.acme.com", contenthosts.Link, contenthosts.Image),
	}, got)
}

// A link whose host comes from a merge tag is decided per recipient and kept with its URL as
// written; a merge tag after the host leaves the host as written. mailto:, tel:, an anchor and a
// relative link reach no host.
func TestAMergeTagHostIsDecidedPerRecipient(t *testing.T) {
	got := hostsOfEmail(`
		<a href="{{ contact.website }}">Site</a>
		<a href="https://{{ contact.shop }}/orders">Orders</a>
		<a href="https://{{ sub }}.acme.com">Sub</a>
		<a href="https://shop.acme.com/?id={{ contact.id }}">Mine</a>
		<img src="{{ contact.avatar }}" alt="">
		<img srcset="{{ banner | default: 'x' }} 2x" alt="">
		<a href="{{ contact.website }}">Site again</a>
		<a href="mailto:hello@acme.com">Mail</a>
		<a href="MAILTO:{{ contact.email }}">Mail them</a>
		<a href="tel:+15551234567">Call</a>
		<a href="#top">Top</a>
		<a href="/relative">Relative</a>`)

	assert.Equal(t, []contenthosts.Host{
		host("shop.acme.com", contenthosts.Link),
		perRecipient("https://{{ contact.shop }}/orders", contenthosts.Link),
		perRecipient("https://{{ sub }}.acme.com", contenthosts.Link),
		perRecipient("{{ banner | default: 'x' }}", contenthosts.Image),
		perRecipient("{{ contact.avatar }}", contenthosts.Image),
		perRecipient("{{ contact.website }}", contenthosts.Link),
	}, got)
}

// A link inside a Liquid branch is still a place the message may send its recipient to: the hosts
// are read from the message as written, not from a render without recipient data.
func TestALinkInsideABranchIsListed(t *testing.T) {
	got := hostsOfEmail(`{% if contact.vip %}<a href="https://vip.acme.com">VIP</a>{% endif %}<noscript><a href="https://noscript.acme.com">x</a></noscript>`)

	assert.Equal(t, []contenthosts.Host{
		host("noscript.acme.com", contenthosts.Link),
		host("vip.acme.com", contenthosts.Link),
	}, got)
}

// Normalize gives one host for every spelling of it, and its own output is its normal form.
func TestNormalizeIsItsOwnNormalForm(t *testing.T) {
	label := rapid.StringMatching(`[A-Za-z0-9äöüßé_-]{1,12}`)
	rapid.Check(t, func(t *rapid.T) {
		labels := rapid.SliceOfN(label, 1, 4).Draw(t, "labels")
		name := strings.Join(labels, ".")
		port := rapid.SampledFrom([]string{"", ":443", ":8080"}).Draw(t, "port")
		dot := rapid.SampledFrom([]string{"", "."}).Draw(t, "dot")
		got := contenthosts.Normalize(name + dot + port)
		upper := contenthosts.Normalize(strings.ToUpper(name) + port)
		assert.Equal(t, got, contenthosts.Normalize(got), "normalizing %q again", got)
		assert.Equal(t, got, contenthosts.Normalize(name), "a port or a final dot is the same host")
		assert.NotEmpty(t, got)
		assert.Equal(t, strings.ToLower(got), got)
		assert.Equal(t, contenthosts.Normalize(strings.ToLower(name)), upper)
	})
}

// wellFormed reports whether a listed host has a use and is either a normalized host or a URL as
// written whose host a merge tag decides.
func wellFormed(h contenthosts.Host) bool {
	named := !h.PerRecipient && h.Host != "" && h.URL == "" && h.Host == contenthosts.Normalize(h.Host)
	written := h.PerRecipient && h.Host == "" && h.URL != ""
	return len(h.Uses) > 0 && (named || written)
}

func FuzzOf(f *testing.F) {
	for _, html := range []string{
		`<a href="https://Example.com:443/x">x</a><img src="//cdn.example.org/a.png" srcset="a.png 1x, https://b.example/b.png 2x">`,
		`<a href="https://{{ host }}/x">x</a><a href="mailto:{{ e }}">m</a><a href="{% if a %}https://a.test{% endif %}">a</a>`,
		`<img srcset="  ,, https://a.example/a(b).png 1x (x, y), {{ u }} 2x">`,
		`<a href="https://user:pass@[::1]:8080/x">v6</a><a href="https://bücher.example">u</a>`,
	} {
		f.Add(html)
	}
	f.Fuzz(func(t *testing.T, html string) {
		hosts := hostsOfEmail(html)
		malformed := lo.Reject(hosts, func(h contenthosts.Host, _ int) bool { return wellFormed(h) })
		assert.Empty(t, malformed, "every host has a use, and either a normalized host or its URL as written")
	})
}

// hostsOfSMS lists the hosts of an SMS whose text is text.
func hostsOfSMS(text string) []contenthosts.Host {
	return contenthosts.List(contenthosts.Of(contenthosts.Message{Channel: channels.SMS, Text: text}))
}

// An SMS reaches the hosts of the links the SMS renderer finds in its text: a link whose host a
// merge tag writes is decided per recipient, a merge tag after the host leaves it as written, and
// a link with no http(s) scheme is no link of an SMS.
func TestAnSMSListsTheHostsOfItsLinks(t *testing.T) {
	got := hostsOfSMS(`Sale! https://Shop.ACME.com/sale?id={{ contact.id }}. Yours: https://{{ contact.shop }}/x ` +
		`or (https://news.acme.com/a) www.plain.acme.com mailto:hi@acme.com https://shop.acme.com:443/b`)

	assert.Equal(t, []contenthosts.Host{
		host("news.acme.com", contenthosts.Link),
		host("shop.acme.com", contenthosts.Link),
		perRecipient("https://{{ contact.shop }}/x", contenthosts.Link),
	}, got)
}

// A Telegram message reaches the hosts of its text's links, of the URLs its text holds bare (a
// Telegram client makes them links) and of its buttons, as links, and the host of its image, as an
// image. A link with no http(s) scheme (mailto:, tel:, tg:) reaches no host, and neither does a URL
// inside a link's own text or inside code.
func TestATelegramMessageListsItsTextLinksButtonsAndImage(t *testing.T) {
	got := contenthosts.List(contenthosts.Of(contenthosts.Message{
		Channel: channels.Telegram,
		Text: `<b>New course</b> <a href="https://Learn.ACME.com/sql">here</a>, ` +
			`<a href="https://{{ contact.shop }}/x">yours</a>, see https://blog.acme.com/post. ` +
			`<a href="https://read.acme.com">https://shadow.acme.com</a> <code>https://code.acme.com</code> ` +
			`<a href="tg://resolve?domain=acme">bot</a> <a href="mailto:hi@acme.com">mail</a>`,
		ImageURL: "https://cdn.acme.com/cover.png",
		Buttons:  []telegram.Button{{Label: "Buy", URL: "https://shop.acme.com/buy"}, {Label: "Catalog", URL: "https://cdn.acme.com/catalog"}},
	}))

	assert.Equal(t, []contenthosts.Host{
		host("blog.acme.com", contenthosts.Link),
		host("cdn.acme.com", contenthosts.Link, contenthosts.Image),
		host("learn.acme.com", contenthosts.Link),
		host("read.acme.com", contenthosts.Link),
		host("shop.acme.com", contenthosts.Link),
		perRecipient("https://{{ contact.shop }}/x", contenthosts.Link),
	}, got)
}

func FuzzOfText(f *testing.F) {
	for _, text := range []string{
		`Sale https://Shop.acme.com/x?id={{ contact.id }}, and https://{{ host }}/y.`,
		`<a href="https://a.test">https://b.test</a> https://c.test <code>https://d.test</code> <a href="tg://x">t</a>`,
		`(https://e.test/a(b)) https://{% if a %}f.test{% endif %}/ <a href="//g.test">g</a>`,
	} {
		f.Add(text)
	}
	f.Fuzz(func(t *testing.T, text string) {
		hosts := contenthosts.List(append(
			contenthosts.Of(contenthosts.Message{Channel: channels.SMS, Text: text}),
			contenthosts.Of(contenthosts.Message{Channel: channels.Telegram, Text: text, ImageURL: text, Buttons: []telegram.Button{{Label: "x", URL: text}}})...))
		malformed := lo.Reject(hosts, func(h contenthosts.Host, _ int) bool { return wellFormed(h) })
		assert.Empty(t, malformed, "every host has a use, and either a normalized host or its URL as written")
	})
}

// The calls a version adds list only their hosts, as HTTP: a URL the live version calls too is
// left out, while another URL on a host the live version calls is listed. No path, query or
// credentials of a URL leave it.
func TestTheCallsAVersionAddsListOnlyTheirHosts(t *testing.T) {
	live := []string{"https://hooks.example.com/notify", "https://api.acme.com/v1/a"}
	calls := []string{
		"https://hooks.example.com/notify",
		"https://api.acme.com/v1/b?token=s3cret",
		"https://user:pass@API.Shop.io:8443/x#frag",
		"https://api.shop.io/again",
	}

	got := contenthosts.List(contenthosts.Called(calls, live))

	assert.Equal(t, []contenthosts.Host{
		host("api.acme.com", contenthosts.HTTP),
		host("api.shop.io", contenthosts.HTTP),
	}, got)
}

// A host a message links to and an HTTP call reaches is listed once, its uses links first, then
// images, then HTTP.
func TestAHostOfALinkAndACallIsListedOnceAsBoth(t *testing.T) {
	refs := contenthosts.Of(contenthosts.Message{Channel: channels.Email, HTML: `<img src="https://acme.com/i.png"><a href="https://acme.com/">x</a>`})
	refs = append(contenthosts.Called([]string{"https://acme.com/hook"}, nil), refs...)

	got := contenthosts.List(refs)

	assert.Equal(t, []contenthosts.Host{host("acme.com", contenthosts.Link, contenthosts.Image, contenthosts.HTTP)}, got)
}

// Whatever its path and query, a call is listed by its host alone: never per recipient, never with
// its URL.
func TestACallCarriesNoURL(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		hosts := rapid.SliceOf(rapid.StringMatching(`[a-z][a-z0-9-]{0,9}\.[a-z]{2,5}`)).Draw(t, "hosts")
		urls := lo.Map(hosts, func(h string, _ int) string {
			rest := rapid.StringMatching(`(/[a-z0-9{}]{0,8}){0,3}(\?[a-z]=[a-z0-9{}]{0,8})?`).Draw(t, "rest")
			return "https://" + h + rest
		})

		got := contenthosts.Called(urls, nil)

		assert.Equal(t, hosts, lo.Map(got, func(r contenthosts.Ref, _ int) string { return r.Host }))
		assert.True(t, lo.EveryBy(got, func(r contenthosts.Ref) bool {
			return r.Use == contenthosts.HTTP && !r.PerRecipient && r.URL == ""
		}))
	})
}

// A merge tag ends at its closing delimiter outside a quoted string of Liquid: a `}}` and a space
// inside a literal belong to the tag, so a srcset candidate holding it stays one URL.
func TestAQuotedClosingDelimiterDoesNotEndAMergeTag(t *testing.T) {
	got := hostsOfEmail(`<img srcset='https://{{ "}} x" }}/a.png 1x' alt="">`)

	assert.Equal(t, []contenthosts.Host{
		perRecipient(`https://{{ "}} x" }}/a.png`, contenthosts.Image),
	}, got)
}

// A merge tag is set aside before the markup is read, so a quote inside one ends no attribute, and
// markup a merge tag writes is listed as decided per recipient.
func TestAMergeTagDoesNotHideALink(t *testing.T) {
	cases := []struct {
		name, body string
		want       contenthosts.Host
	}{
		{"a quoted literal in an href", `<a href="{{ "https://quoted.example/x" }}">a</a>`, perRecipient(`{{ "https://quoted.example/x" }}`, contenthosts.Link)},
		{"a tag inside an attribute name", `<a hr{% if true %}ef{% endif %}="https://split.example">a</a>`, host("split.example", contenthosts.Link)},
		{"a tag right after the opening bracket", `<{% if true %}a href="https://opened.example">a</a>`, host("opened.example", contenthosts.Link)},
		{"a whitespace-trimming tag", `<a hr {%- if true -%} ef="https://trimmed.example">a</a>`, host("trimmed.example", contenthosts.Link)},
		{"a second branch of an attribute", `<a {% if x %} href="/a" {% else %} href="https://branch.example" {% endif %}>a</a>`, host("branch.example", contenthosts.Link)},
		{"a comment block around a comment opener", `{% comment %}<!--{% endcomment %}<a href="https://commented.example">a</a>`, host("commented.example", contenthosts.Link)},
		{"a branch opening a comment", `{% if x %}<!--{% endif %}<a href="https://opener.example">a</a>`, host("opener.example", contenthosts.Link)},
		{"a branch opening a raw text element", `{% if x %}<textarea>{% endif %}<a href="https://textarea.example">a</a>`, host("textarea.example", contenthosts.Link)},
		{"markup in a literal", `{{ '<a href="https://literal.example">a</a>' | append: "" }}`, host("literal.example", contenthosts.Link)},
		{"a raw output", `{{ variables.block | safe }}`, perRecipient(`{{ variables.block | safe }}`, contenthosts.Link)},
		{"an attribute an output writes", `<a {{ contact.attrs }}>a</a>`, perRecipient(`<a {{ contact.attrs }}>`, contenthosts.Link)},
		{"a tag after a leading slash", `<a href="/{% if x %}{% endif %}/slash.example">a</a>`, perRecipient(`/{% if x %}{% endif %}/slash.example`, contenthosts.Link)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := hostsOfEmail(c.body)

			assert.Contains(t, got, c.want)
		})
	}
}

// Every element and CSS url() that links or loads is read, Outlook's conditional comments too.
func TestEveryElementThatLinksOrLoadsIsListed(t *testing.T) {
	got := hostsOfEmail(`<head><base href="https://base.example/"><link rel="stylesheet" href="https://sheet.example/a.css">
		<meta http-equiv="refresh" content="0; url=https://refresh.example">
		<style>@import "https://import.example/a.css"; body { background: u\72l(https://escaped.example/a.png) }</style></head>
		<map name="m"><area href="https://area.example"></map><form action="https://form.example"><input type="image" src="https://input.example/a.png">
		<button formaction="https://button.example">b</button></form><table background="https://background.example/a.png"></table>
		<div style="background-image:url('https://style.example/a.png')"></div><video poster="https://poster.example/a.png"></video>
		<svg><a xlink:href="https://xlink.example">x</a></svg><object data="https://object.example/a"></object>
		<!--[if mso]><v:rect href="https://outlook.example"><v:fill src="https://vml.example/a.png"/></v:rect><![endif]-->`)

	assert.Equal(t, []contenthosts.Host{
		host("area.example", contenthosts.Link),
		host("background.example", contenthosts.Image),
		host("base.example", contenthosts.Link),
		host("button.example", contenthosts.Link),
		host("escaped.example", contenthosts.Image),
		host("form.example", contenthosts.Link),
		host("import.example", contenthosts.Image),
		host("input.example", contenthosts.Image),
		host("object.example", contenthosts.Image),
		host("outlook.example", contenthosts.Link),
		host("poster.example", contenthosts.Image),
		host("refresh.example", contenthosts.Link),
		host("sheet.example", contenthosts.Image),
		host("style.example", contenthosts.Image),
		host("vml.example", contenthosts.Image),
		host("xlink.example", contenthosts.Link),
	}, got)
}

// A style sheet is read as CSS reads it: what is markup to HTML hides no URL in it, and a
// `</style>` only a branch writes does not end it.
func TestAURLInAStyleElementIsListed(t *testing.T) {
	cases := []struct{ name, body string }{
		{"an HTML comment", `<style><!-- body{background:url(https://hidden.example/a.png)} --></style>`},
		{"a string shaped like a tag", `<style>a:after{content:"<b"}body{background:url(https://hidden.example/a.png)}</style>`},
		{"an end a branch writes", `<style>{% if false %}</style>{% endif %}@import url(https://hidden.example/a.css);</style>`},
		{"a comment opener in a string", `<style>a{content:"/*"}b{background:url(https://hidden.example/a.png)}/**/</style>`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := hostsOfEmail(c.body)

			assert.Equal(t, []contenthosts.Host{host("hidden.example", contenthosts.Image)}, got)
		})
	}
}

// A text of the author shaped like the placeholder of a merge tag stands for none.
func TestATextShapedLikeAPlaceholderIsNoMergeTag(t *testing.T) {
	got := hostsOfEmail(`{{ contact.email }}<a href="https://zzlq0qlzz.hidden.example/">a</a><a href="https://zzlq&#48;qlzz.read.example/">b</a>`)

	assert.Equal(t, []contenthosts.Host{
		host("zzlq0qlzz.hidden.example", contenthosts.Link),
		host("zzlq0qlzz.read.example", contenthosts.Link),
	}, got)
}

// Markup nested deeper than a tree parser takes is read all the same.
func TestDeeplyNestedMarkupIsRead(t *testing.T) {
	body := `<a href="https://deep.example">a</a>{% if false %}` + strings.Repeat("<div>", 600) + `{% endif %}`

	got := hostsOfEmail(body)

	assert.Equal(t, []contenthosts.Host{host("deep.example", contenthosts.Link)}, got)
}

// A Telegram text's links are read as the renderer sends them.
func TestATelegramLinkTheRendererSendsIsListed(t *testing.T) {
	cases := []struct{ name, text, host string }{
		{"a comment block around a comment opener", `{% comment %}<!--{% endcomment %}<a href="https://commented.example">x</a>`, "commented.example"},
		{"a namespaced href", `<svg><a xlink:href="https://xlink.example">x</a></svg>`, "xlink.example"},
		{"an anchor the renderer drops", `<a>https://bare.example</a>`, "bare.example"},
		{"a branch opening code", `{% if x %}<code>{% endif %}https://branch.example`, "branch.example"},
		{"a second branch of a bare URL", `{% if x %}https://a.example{% else %}https://other.example{% endif %}`, "other.example"},
		{"markup the renderer cannot parse", strings.Repeat("<b>", 600) + `<a href="https://deep.example">x</a>`, "deep.example"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := contenthosts.List(contenthosts.Of(contenthosts.Message{Channel: channels.Telegram, Text: c.text}))

			assert.Contains(t, got, host(c.host, contenthosts.Link))
		})
	}
}

// A WhatsApp message's review lists the host of its header media as an image and those of the links
// its values carry as links.
func TestAWhatsAppMessageListsItsMediaAndItsLinks(t *testing.T) {
	refs := contenthosts.Of(contenthosts.Message{
		Channel: channels.WhatsApp, Text: "https://shop.example.com/spring", ImageURL: "https://cdn.example.com/a.png",
	})

	got := contenthosts.List(refs)

	assert.ElementsMatch(t, []contenthosts.Host{
		host("cdn.example.com", contenthosts.Image),
		host("shop.example.com", contenthosts.Link),
	}, got)
}
