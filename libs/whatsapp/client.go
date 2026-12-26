// Package whatsapp is a client of Meta's WhatsApp Cloud API: it sends marketing templates, reads a
// Messaging account's templates and owning business portfolio and a business phone number, sets the
// webhook addresses and reads the webhooks Meta sends. It speaks Meta's terms and holds no state: every call takes its access
// token, and nothing is retried or rate limited.
package whatsapp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const (
	// APIVersion is the one Graph API version every request names. Raise it on purpose, after
	// reading Meta's changelog.
	APIVersion = "v27.0"
	// DefaultBaseURL is Meta's production Graph API.
	DefaultBaseURL = "https://graph.facebook.com"
)

// fieldsParam names the query parameter that picks the fields of a node.
const fieldsParam = "fields"

// responseLimit bounds what one answer may hold: a page of templates is the largest.
const responseLimit = 8 << 20

// Client calls the Graph API. It is safe for concurrent use.
type Client struct {
	http http.Client
	base string
}

// New returns a client that calls baseURL (DefaultBaseURL when empty, without a version) through a
// copy of httpClient, which the caller builds and which must not be nil. The copy follows no
// redirect.
func New(httpClient *http.Client, baseURL string) *Client {
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	c := &Client{http: *httpClient, base: strings.TrimRight(baseURL, "/") + "/" + APIVersion}
	c.http.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return c
}

// tokenUser is the node Meta resolves to the user the access token was issued to.
const tokenUser = "me"

// TokenUser reads the id of the user an access token was issued to: it succeeds while Meta accepts
// the token, whatever the token may reach.
func (c *Client) TokenUser(ctx context.Context, token string) (string, error) {
	var answer struct {
		ID string `json:"id"`
	}
	if err := c.do(ctx, call{method: http.MethodGet, token: token, id: tokenUser}, &answer); err != nil {
		return "", err
	}
	if answer.ID == "" {
		return "", &ResponseError{Status: http.StatusOK, Err: errors.New("the answer names no user")}
	}
	return answer.ID, nil
}

// call is one request to a node of the Graph API (an id), or to an edge of it.
type call struct {
	method, token, id, edge string
	query                   url.Values
	// At most one of json and form is the body.
	json any
	form url.Values
}

// do performs the call and decodes a successful answer into out.
func (c *Client) do(ctx context.Context, request call, out any) error {
	if !isID(request.id) && request.id != tokenUser {
		return fmt.Errorf("whatsapp: %q is not an object id", request.id)
	}
	target := c.base + "/" + request.id
	if request.edge != "" {
		target += "/" + request.edge
	}
	if len(request.query) > 0 {
		target += "?" + request.query.Encode()
	}
	var body io.Reader
	var contentType string
	switch {
	case request.json != nil:
		data, err := json.Marshal(request.json)
		if err != nil {
			return fmt.Errorf("whatsapp: encode the request: %w", err)
		}
		body, contentType = bytes.NewReader(data), "application/json"
	case request.form != nil:
		body, contentType = strings.NewReader(request.form.Encode()), "application/x-www-form-urlencoded"
	}
	req, err := http.NewRequestWithContext(ctx, request.method, target, body)
	if err != nil {
		return fmt.Errorf("whatsapp: build the request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+request.token)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	return c.receive(req, out)
}

func isID(id string) bool {
	return id != "" && strings.Trim(id, "0123456789") == ""
}
