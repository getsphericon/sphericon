package testhelper

import (
	"context"
	"errors"

	externalapi "github.com/getsphericon/sphericon/gen/external"
)

// A test of the external API's /broadcasts (ADR 0222) writes the body of one Channel and reads the
// resource of one: these calls set the `channel` its body names and take the Channel's resource out
// of the oneOf the API answers, so the test says only what it is about.

// ErrOtherChannel is the answer of a call for one Channel to a Broadcast of another.
var ErrOtherChannel = errors.New("the broadcast is of another Channel")

// Made is a created Broadcast of one Channel: its resource, where it is read and its ETag.
type Made[R any] struct {
	Response R
	Location string
	ETag     string
}

// CreateEmailBroadcast creates a draft email Broadcast.
func CreateEmailBroadcast(ctx context.Context, c *externalapi.Client, in *externalapi.CreateEmailBroadcastInput) (*Made[externalapi.EmailBroadcastResource], error) {
	in.Channel = externalapi.CreateEmailBroadcastInputChannelEmail
	// test writes: the Broadcast create call: callers assert its response or its refusal; only the e2e step that needs a draft of its own (e2e/broadcast.go) reads nothing but the id
	res, err := c.BroadcastsCreate(ctx, &externalapi.CreateBroadcastInput{OneOf: externalapi.NewCreateEmailBroadcastInputCreateBroadcastInputSum(*in)}, externalapi.BroadcastsCreateParams{})
	if err != nil {
		return nil, err
	}
	return &Made[externalapi.EmailBroadcastResource]{Response: res.Response.OneOf.EmailBroadcastResource, Location: res.Location, ETag: res.ETag}, nil
}

// CreateSMSBroadcast creates a draft SMS Broadcast.
func CreateSMSBroadcast(ctx context.Context, c *externalapi.Client, in *externalapi.CreateSmsBroadcastInput) (*Made[externalapi.SmsBroadcastResource], error) {
	in.Channel = externalapi.CreateSmsBroadcastInputChannelSMS
	// test writes: the Broadcast create call: callers assert its response or its refusal; only the e2e step that needs a draft of its own (e2e/broadcast.go) reads nothing but the id
	res, err := c.BroadcastsCreate(ctx, &externalapi.CreateBroadcastInput{OneOf: externalapi.NewCreateSmsBroadcastInputCreateBroadcastInputSum(*in)}, externalapi.BroadcastsCreateParams{})
	if err != nil {
		return nil, err
	}
	return &Made[externalapi.SmsBroadcastResource]{Response: res.Response.OneOf.SmsBroadcastResource, Location: res.Location, ETag: res.ETag}, nil
}

// CreateTelegramBroadcast creates a draft Telegram Broadcast.
func CreateTelegramBroadcast(ctx context.Context, c *externalapi.Client, in *externalapi.CreateTelegramBroadcastInput) (*Made[externalapi.TelegramBroadcastResource], error) {
	in.Channel = externalapi.CreateTelegramBroadcastInputChannelTelegram
	// test writes: the Broadcast create call: callers assert its response or its refusal; only the e2e step that needs a draft of its own (e2e/broadcast.go) reads nothing but the id
	res, err := c.BroadcastsCreate(ctx, &externalapi.CreateBroadcastInput{OneOf: externalapi.NewCreateTelegramBroadcastInputCreateBroadcastInputSum(*in)}, externalapi.BroadcastsCreateParams{})
	if err != nil {
		return nil, err
	}
	return &Made[externalapi.TelegramBroadcastResource]{Response: res.Response.OneOf.TelegramBroadcastResource, Location: res.Location, ETag: res.ETag}, nil
}

// GetEmailBroadcast reads an email Broadcast; one of another Channel is ErrOtherChannel.
func GetEmailBroadcast(ctx context.Context, c *externalapi.Client, params externalapi.BroadcastsGetParams) (*externalapi.EmailBroadcastResource, error) {
	res, err := c.BroadcastsGet(ctx, params)
	if err != nil {
		return nil, err
	}
	if !res.Response.OneOf.IsEmailBroadcastResource() {
		return nil, ErrOtherChannel
	}
	return &res.Response.OneOf.EmailBroadcastResource, nil
}

// GetSMSBroadcast reads an SMS Broadcast; one of another Channel is ErrOtherChannel.
func GetSMSBroadcast(ctx context.Context, c *externalapi.Client, params externalapi.BroadcastsGetParams) (*externalapi.SmsBroadcastResource, error) {
	res, err := c.BroadcastsGet(ctx, params)
	if err != nil {
		return nil, err
	}
	if !res.Response.OneOf.IsSmsBroadcastResource() {
		return nil, ErrOtherChannel
	}
	return &res.Response.OneOf.SmsBroadcastResource, nil
}

// GetTelegramBroadcast reads a Telegram Broadcast; one of another Channel is ErrOtherChannel.
func GetTelegramBroadcast(ctx context.Context, c *externalapi.Client, params externalapi.BroadcastsGetParams) (*externalapi.TelegramBroadcastResource, error) {
	res, err := c.BroadcastsGet(ctx, params)
	if err != nil {
		return nil, err
	}
	if !res.Response.OneOf.IsTelegramBroadcastResource() {
		return nil, ErrOtherChannel
	}
	return &res.Response.OneOf.TelegramBroadcastResource, nil
}

// UpdateEmailBroadcast patches an email Broadcast on the Revision params names in IfMatch.
func UpdateEmailBroadcast(ctx context.Context, c *externalapi.Client, in *externalapi.UpdateEmailBroadcastInput, params externalapi.BroadcastsUpdateParams) (*externalapi.EmailBroadcastResource, error) {
	in.Channel = externalapi.UpdateEmailBroadcastInputChannelEmail
	// test writes: the helper is the Broadcast update call whose response callers assert
	res, err := c.BroadcastsUpdate(ctx, &externalapi.UpdateBroadcastInput{OneOf: externalapi.NewUpdateEmailBroadcastInputUpdateBroadcastInputSum(*in)}, params)
	if err != nil {
		return nil, err
	}
	return &res.Response.OneOf.EmailBroadcastResource, nil
}

// UpdateSMSBroadcast patches an SMS Broadcast on the Revision params names in IfMatch.
func UpdateSMSBroadcast(ctx context.Context, c *externalapi.Client, in *externalapi.UpdateSmsBroadcastInput, params externalapi.BroadcastsUpdateParams) (*externalapi.SmsBroadcastResource, error) {
	in.Channel = externalapi.UpdateSmsBroadcastInputChannelSMS
	// test writes: the helper is the Broadcast update call whose response callers assert
	res, err := c.BroadcastsUpdate(ctx, &externalapi.UpdateBroadcastInput{OneOf: externalapi.NewUpdateSmsBroadcastInputUpdateBroadcastInputSum(*in)}, params)
	if err != nil {
		return nil, err
	}
	return &res.Response.OneOf.SmsBroadcastResource, nil
}

// UpdateTelegramBroadcast patches a Telegram Broadcast on the Revision params names in IfMatch.
func UpdateTelegramBroadcast(ctx context.Context, c *externalapi.Client, in *externalapi.UpdateTelegramBroadcastInput, params externalapi.BroadcastsUpdateParams) (*externalapi.TelegramBroadcastResource, error) {
	in.Channel = externalapi.UpdateTelegramBroadcastInputChannelTelegram
	// test writes: the helper is the Broadcast update call whose response callers assert
	res, err := c.BroadcastsUpdate(ctx, &externalapi.UpdateBroadcastInput{OneOf: externalapi.NewUpdateTelegramBroadcastInputUpdateBroadcastInputSum(*in)}, params)
	if err != nil {
		return nil, err
	}
	return &res.Response.OneOf.TelegramBroadcastResource, nil
}

// TestSendEmailBroadcast sends the Test send of an email Broadcast.
func TestSendEmailBroadcast(ctx context.Context, c *externalapi.Client, in *externalapi.TestSendEmailBroadcastInput, params externalapi.BroadcastsTestSendParams) (*externalapi.TestSendEmailBroadcastResult, error) {
	in.Channel = externalapi.TestSendEmailBroadcastInputChannelEmail
	// test writes: the helper is the Broadcast Test send call whose result callers assert
	res, err := c.BroadcastsTestSend(ctx, &externalapi.TestSendBroadcastInput{OneOf: externalapi.NewTestSendEmailBroadcastInputTestSendBroadcastInputSum(*in)}, params)
	if err != nil {
		return nil, err
	}
	sent, ok := res.(*externalapi.TestSendEmailBroadcastResult)
	if !ok {
		return nil, errors.New("an email Test send answers its result")
	}
	return sent, nil
}

// TestSendSMSBroadcast sends the Test send of an SMS Broadcast.
func TestSendSMSBroadcast(ctx context.Context, c *externalapi.Client, in *externalapi.TestSendSmsBroadcastInput, params externalapi.BroadcastsTestSendParams) error {
	in.Channel = externalapi.TestSendSmsBroadcastInputChannelSMS
	// test writes: the helper is the Broadcast Test send call whose result callers assert
	_, err := c.BroadcastsTestSend(ctx, &externalapi.TestSendBroadcastInput{OneOf: externalapi.NewTestSendSmsBroadcastInputTestSendBroadcastInputSum(*in)}, params)
	return err
}
