package whatsapp

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// APIError is Meta's refusal of a request. Build on Code and Details: Meta deprecates Subcode.
type APIError struct {
	// Status is the HTTP status of the answer.
	Status  int
	Code    int
	Subcode int
	Type    string
	Message string
	Details string
	// TraceID is Meta's fbtrace_id, which its support asks for.
	TraceID string
}

func (e *APIError) Error() string {
	text := fmt.Sprintf("whatsapp: Meta refused with status %d, code %d: %s", e.Status, e.Code, e.Message)
	if e.Details != "" {
		text += ": " + e.Details
	}
	if e.TraceID != "" {
		text += " (trace " + e.TraceID + ")"
	}
	return text
}

// TransportError means no answer arrived, or only a part of one. The request may have reached Meta.
type TransportError struct{ Err error }

func (e *TransportError) Error() string { return "whatsapp: no answer: " + e.Err.Error() }

// Unwrap returns the failure, so errors.Is finds context.Canceled and its kin.
func (e *TransportError) Unwrap() error { return e.Err }

// ResponseError is an answer that is neither a result nor Meta's error: a body that cannot be read
// as either, or one too large.
type ResponseError struct {
	Status int
	Err    error
}

func (e *ResponseError) Error() string {
	return fmt.Sprintf("whatsapp: unusable answer with status %d: %v", e.Status, e.Err)
}

// Unwrap returns what was wrong with the answer.
func (e *ResponseError) Unwrap() error { return e.Err }

// errNoList is an answer that should hold a list and holds none. An empty list says that there is nothing, and this
// says nothing.
var errNoList = &ResponseError{Status: http.StatusOK, Err: errors.New("the answer holds no list")}

// receive sends the request once and decodes a successful answer into out.
func (c *Client) receive(req *http.Request, out any) error {
	resp, err := c.http.Do(req)
	if err != nil {
		return &TransportError{Err: err}
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(resp.Body, responseLimit+1))
	if err != nil {
		return &TransportError{Err: err}
	}
	unusable := func(err error) error { return &ResponseError{Status: resp.StatusCode, Err: err} }
	if len(data) > responseLimit {
		return unusable(errors.New("the body is too large"))
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		if refusal, ok := readAPIError(resp.StatusCode, data); ok {
			return refusal
		}
		return unusable(errors.New("the body is not Meta's error"))
	}
	if err := json.Unmarshal(data, out); err != nil {
		return unusable(fmt.Errorf("decode the body: %w", err))
	}
	return nil
}

// readAPIError reads Meta's error envelope. A body without a code is not one: 0 is a code of Meta's.
func readAPIError(status int, data []byte) (*APIError, bool) {
	var envelope struct {
		Error struct {
			Code      *int   `json:"code"`
			Subcode   int    `json:"error_subcode"`
			Type      string `json:"type"`
			Message   string `json:"message"`
			TraceID   string `json:"fbtrace_id"`
			ErrorData struct {
				Details string `json:"details"`
			} `json:"error_data"`
		} `json:"error"`
	}
	// A body that does not parse leaves the code absent.
	if json.Unmarshal(data, &envelope) == nil && envelope.Error.Code != nil {
		e := envelope.Error
		return &APIError{
			Status: status, Code: *e.Code, Subcode: e.Subcode, Type: e.Type, Message: e.Message,
			Details: e.ErrorData.Details, TraceID: e.TraceID,
		}, true
	}
	return nil, false
}
