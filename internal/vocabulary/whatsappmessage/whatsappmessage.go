// Package whatsappmessage is WhatsApp's Message content (ADR 0078) as it is written and kept: a
// reference to a template Meta keeps and approved, and a Liquid expression for each value the
// template takes.
package whatsappmessage

// Content is one WhatsApp message.
type Content struct {
	TemplateName     string `json:"templateName"`
	TemplateLanguage string `json:"templateLanguage"`
	// Body maps the body's variables, in the template's order, which is the order numbered values
	// are sent in.
	Body []Variable `json:"body,omitempty"`
	// HeaderText maps the text header's variable, nil for none.
	HeaderText *Variable `json:"headerText,omitempty"`
	// HeaderMedia is the file of a media header, nil for none.
	HeaderMedia *Media `json:"headerMedia,omitempty"`
	// Buttons map the suffixes of URL buttons that take one.
	Buttons []Button `json:"buttons,omitempty"`
}

// Variable is the value of one variable: Placeholder is what stands between its braces in the
// template, ParameterName the name its value is sent under (empty for a numbered one) and Value a
// Liquid expression.
type Variable struct {
	Placeholder   string `json:"placeholder"`
	ParameterName string `json:"parameterName,omitempty"`
	Value         string `json:"value"`
}

// MediaKind is the kind of file a template's media header carries.
type MediaKind string

// The kinds of a media header's file.
const (
	Image    MediaKind = "image"
	Video    MediaKind = "video"
	Document MediaKind = "document"
)

// Media is the file of a media header: its kind and a Liquid expression that renders to its https
// URL.
type Media struct {
	Kind MediaKind `json:"kind"`
	URL  string    `json:"url"`
}

// Button is the suffix of the URL button at Index, its place among the template's buttons: a Liquid
// expression appended to the button's URL.
type Button struct {
	Index         int    `json:"index"`
	ParameterName string `json:"parameterName,omitempty"`
	// URL is the template's button URL, with its variable, as the editor read it from Meta.
	URL    string `json:"url,omitempty"`
	Suffix string `json:"suffix"`
}
