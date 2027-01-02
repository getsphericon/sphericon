package whatsapp

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
)

// TemplateStatus is where a template stands in Meta's review and quality control. Only an approved
// template can be sent. Meta may add values.
type TemplateStatus string

// The statuses of a template.
const (
	StatusApproved        TemplateStatus = "APPROVED"
	StatusArchived        TemplateStatus = "ARCHIVED"
	StatusDeleted         TemplateStatus = "DELETED"
	StatusDisabled        TemplateStatus = "DISABLED"
	StatusInAppeal        TemplateStatus = "IN_APPEAL"
	StatusLimitExceeded   TemplateStatus = "LIMIT_EXCEEDED"
	StatusPaused          TemplateStatus = "PAUSED"
	StatusPending         TemplateStatus = "PENDING"
	StatusPendingDeletion TemplateStatus = "PENDING_DELETION"
	StatusRejected        TemplateStatus = "REJECTED"
)

// TemplateCategory is what a template is for, which decides how Meta charges and delivers it.
type TemplateCategory string

// The categories of a template.
const (
	CategoryMarketing      TemplateCategory = "MARKETING"
	CategoryUtility        TemplateCategory = "UTILITY"
	CategoryAuthentication TemplateCategory = "AUTHENTICATION"
)

// ParameterFormat is how a template's variables are written: {{1}} or {{first_name}}.
type ParameterFormat string

// The parameter formats.
const (
	ParameterFormatPositional ParameterFormat = "POSITIONAL"
	ParameterFormatNamed      ParameterFormat = "NAMED"
)

// ComponentType is a part of a template. Meta has more than are named here.
type ComponentType string

// The components a marketing template is built of.
const (
	ComponentHeader  ComponentType = "HEADER"
	ComponentBody    ComponentType = "BODY"
	ComponentFooter  ComponentType = "FOOTER"
	ComponentButtons ComponentType = "BUTTONS"
)

// HeaderFormat is what a header holds.
type HeaderFormat string

// The formats of a header.
const (
	HeaderText     HeaderFormat = "TEXT"
	HeaderImage    HeaderFormat = "IMAGE"
	HeaderVideo    HeaderFormat = "VIDEO"
	HeaderDocument HeaderFormat = "DOCUMENT"
	HeaderLocation HeaderFormat = "LOCATION"
)

// ButtonType is what a button does.
type ButtonType string

// The buttons of a marketing template.
const (
	ButtonURL         ButtonType = "URL"
	ButtonPhoneNumber ButtonType = "PHONE_NUMBER"
	ButtonQuickReply  ButtonType = "QUICK_REPLY"
	ButtonCopyCode    ButtonType = "COPY_CODE"
)

// Template is a message template of a Messaging account.
type Template struct {
	ID              string           `json:"id"`
	Name            string           `json:"name"`
	Language        string           `json:"language"`
	Category        TemplateCategory `json:"category"`
	Status          TemplateStatus   `json:"status"`
	ParameterFormat ParameterFormat  `json:"parameter_format"`
	Components      []Component      `json:"components"`
}

// Component is a part of a template.
type Component struct {
	Type ComponentType `json:"type"`
	// Format is set on a header.
	Format HeaderFormat `json:"format"`
	// Text is the text of a header of the TEXT format, of a body or of a footer.
	Text    string   `json:"text"`
	Buttons []Button `json:"buttons"`
}

// Button is one button of a template. The URL of a URL button may hold one variable, at its end.
type Button struct {
	Type        ButtonType `json:"type"`
	Text        string     `json:"text"`
	URL         string     `json:"url"`
	PhoneNumber string     `json:"phone_number"`
}

var variable = regexp.MustCompile(`\{\{\s*([A-Za-z0-9_]+)\s*\}\}`)

// Variables returns the names of the variables in a template's text or button URL, each once:
// numbers in their order, names in the order they appear.
func Variables(text string) []string {
	var names []string
	for _, match := range variable.FindAllStringSubmatch(text, -1) {
		if !slices.Contains(names, match[1]) {
			names = append(names, match[1])
		}
	}
	slices.SortStableFunc(names, func(a, b string) int {
		x, errX := strconv.Atoi(a)
		y, errY := strconv.Atoi(b)
		if errX != nil || errY != nil {
			return 0
		}
		return x - y
	})
	return names
}

// Templates returns every template of the Messaging account, of every status and category, reading
// Meta's list to its end.
func (c *Client) Templates(ctx context.Context, token, businessAccountID string) ([]Template, error) {
	query := url.Values{
		fieldsParam: {"name,language,category,status,components,parameter_format"},
		"limit":     {"100"},
	}
	var all []Template
	for {
		var page struct {
			Data   []Template `json:"data"`
			Paging struct {
				Cursors struct {
					After string `json:"after"`
				} `json:"cursors"`
				// Next is present while there is a further page.
				Next string `json:"next"`
			} `json:"paging"`
		}
		err := c.do(ctx, call{
			method: http.MethodGet, token: token, id: businessAccountID, edge: "message_templates", query: query,
		}, &page)
		if err != nil {
			return nil, err
		}
		if page.Data == nil {
			return nil, errNoList
		}
		all = append(all, page.Data...)
		if page.Paging.Next == "" {
			return all, nil
		}
		// The next page is asked for by its cursor, not by Meta's URL, so the token goes to base alone.
		after := page.Paging.Cursors.After
		if after == "" || after == query.Get("after") {
			return nil, &ResponseError{Status: http.StatusOK, Err: errors.New("the page's cursor does not move on")}
		}
		query.Set("after", after)
	}
}
