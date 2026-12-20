package testhelper

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
)

// A test of the external API's Broadcasts (ADR 0222, ADR 0330) writes and reads the resource of one
// Channel at that Channel's own address: these calls take the resource out of the answer's headers,
// so the test says only what it is about.

// Made is a created Broadcast of one Channel: its resource, where it is read and its ETag.
type Made[R any] struct {
	Response R
	Location string
	ETag     string
}

// CreateEmailBroadcast creates a draft email Broadcast.
func CreateEmailBroadcast(ctx context.Context, c *externalapi.Client, in *externalapi.CreateEmailBroadcastInput) (*Made[externalapi.EmailBroadcastResource], error) {
	// test writes: the Broadcast create call: callers assert its response or its refusal; only the e2e step that needs a draft of its own (e2e/broadcast.go) reads nothing but the id
	res, err := c.EmailBroadcastsCreate(ctx, in, externalapi.EmailBroadcastsCreateParams{})
	if err != nil {
		return nil, err
	}
	return &Made[externalapi.EmailBroadcastResource]{Response: res.Response, Location: res.Location, ETag: res.ETag}, nil
}

// CreateSMSBroadcast creates a draft SMS Broadcast.
func CreateSMSBroadcast(ctx context.Context, c *externalapi.Client, in *externalapi.CreateSmsBroadcastInput) (*Made[externalapi.SmsBroadcastResource], error) {
	// test writes: the Broadcast create call: callers assert its response or its refusal; only the e2e step that needs a draft of its own (e2e/broadcast.go) reads nothing but the id
	res, err := c.SmsBroadcastsCreate(ctx, in, externalapi.SmsBroadcastsCreateParams{})
	if err != nil {
		return nil, err
	}
	return &Made[externalapi.SmsBroadcastResource]{Response: res.Response, Location: res.Location, ETag: res.ETag}, nil
}

// CreateTelegramBroadcast creates a draft Telegram Broadcast.
func CreateTelegramBroadcast(ctx context.Context, c *externalapi.Client, in *externalapi.CreateTelegramBroadcastInput) (*Made[externalapi.TelegramBroadcastResource], error) {
	// test writes: the Broadcast create call: callers assert its response or its refusal; only the e2e step that needs a draft of its own (e2e/broadcast.go) reads nothing but the id
	res, err := c.TelegramBroadcastsCreate(ctx, in, externalapi.TelegramBroadcastsCreateParams{})
	if err != nil {
		return nil, err
	}
	return &Made[externalapi.TelegramBroadcastResource]{Response: res.Response, Location: res.Location, ETag: res.ETag}, nil
}

// GetEmailBroadcast reads an email Broadcast; one of another Channel is a 404.
func GetEmailBroadcast(ctx context.Context, c *externalapi.Client, params externalapi.EmailBroadcastsGetParams) (*externalapi.EmailBroadcastResource, error) {
	res, err := c.EmailBroadcastsGet(ctx, params)
	if err != nil {
		return nil, err
	}
	return &res.Response, nil
}

// GetSMSBroadcast reads an SMS Broadcast; one of another Channel is a 404.
func GetSMSBroadcast(ctx context.Context, c *externalapi.Client, params externalapi.SmsBroadcastsGetParams) (*externalapi.SmsBroadcastResource, error) {
	res, err := c.SmsBroadcastsGet(ctx, params)
	if err != nil {
		return nil, err
	}
	return &res.Response, nil
}

// GetTelegramBroadcast reads a Telegram Broadcast; one of another Channel is a 404.
func GetTelegramBroadcast(ctx context.Context, c *externalapi.Client, params externalapi.TelegramBroadcastsGetParams) (*externalapi.TelegramBroadcastResource, error) {
	res, err := c.TelegramBroadcastsGet(ctx, params)
	if err != nil {
		return nil, err
	}
	return &res.Response, nil
}

// UpdateEmailBroadcast patches an email Broadcast on the Revision params names in IfMatch.
func UpdateEmailBroadcast(ctx context.Context, c *externalapi.Client, in *externalapi.UpdateEmailBroadcastInput, params externalapi.EmailBroadcastsUpdateParams) (*externalapi.EmailBroadcastResource, error) {
	// test writes: the helper is the Broadcast update call whose response callers assert
	res, err := c.EmailBroadcastsUpdate(ctx, in, params)
	if err != nil {
		return nil, err
	}
	return &res.Response, nil
}

// UpdateSMSBroadcast patches an SMS Broadcast on the Revision params names in IfMatch.
func UpdateSMSBroadcast(ctx context.Context, c *externalapi.Client, in *externalapi.UpdateSmsBroadcastInput, params externalapi.SmsBroadcastsUpdateParams) (*externalapi.SmsBroadcastResource, error) {
	// test writes: the helper is the Broadcast update call whose response callers assert
	res, err := c.SmsBroadcastsUpdate(ctx, in, params)
	if err != nil {
		return nil, err
	}
	return &res.Response, nil
}

// UpdateTelegramBroadcast patches a Telegram Broadcast on the Revision params names in IfMatch.
func UpdateTelegramBroadcast(ctx context.Context, c *externalapi.Client, in *externalapi.UpdateTelegramBroadcastInput, params externalapi.TelegramBroadcastsUpdateParams) (*externalapi.TelegramBroadcastResource, error) {
	// test writes: the helper is the Broadcast update call whose response callers assert
	res, err := c.TelegramBroadcastsUpdate(ctx, in, params)
	if err != nil {
		return nil, err
	}
	return &res.Response, nil
}

// TestSendEmailBroadcast sends the Test send of an email Broadcast.
func TestSendEmailBroadcast(ctx context.Context, c *externalapi.Client, in *externalapi.TestSendEmailBroadcastInput, params externalapi.EmailBroadcastsTestSendParams) (*externalapi.TestSendEmailBroadcastResult, error) {
	// test writes: the helper is the Broadcast Test send call whose result callers assert
	return c.EmailBroadcastsTestSend(ctx, in, params)
}

// TestSendSMSBroadcast sends the Test send of an SMS Broadcast.
func TestSendSMSBroadcast(ctx context.Context, c *externalapi.Client, in *externalapi.TestSendSmsBroadcastInput, params externalapi.SmsBroadcastsTestSendParams) error {
	// test writes: the helper is the Broadcast Test send call whose result callers assert
	return c.SmsBroadcastsTestSend(ctx, in, params)
}
