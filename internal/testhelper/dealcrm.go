package testhelper

import (
	"context"
	"slices"
	"sync"
	"time"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	// DealCRMID is the Provider ID of a DealCRM.
	DealCRMID = "fixture-crm"
	// DealCRMDeals is its Import stream.
	DealCRMDeals = "deals"
)

// DealCRM is a CRM that tells of its won deals by a callback and by an Import stream that reads the
// changes of a period. Its accounts are integrationstest.AccountFeed's.
type DealCRM struct {
	integrationstest.AccountFeed

	// Forbidden is an account that may not read deals.
	Forbidden bool
	// ReadOnly is a CRM that calls nothing back: its stream alone tells of deals.
	ReadOnly bool
	// Subscribed is a CRM that calls back only for a subscription of its topic.
	Subscribed bool
	// Token is a CRM whose callbacks are checked by a token the Member may save after the rest.
	Token bool

	mu    sync.Mutex
	deals []*v1.EventSourceResult
}

// Provider is the CRM as the app runs it.
func (c *DealCRM) Provider() providerexec.Provider {
	provider := providerexec.Provider{Manifest: c.Manifest(), Callbacks: c, ImportStreams: c, Options: c, Connection: c}
	if c.ReadOnly {
		provider.Callbacks = nil
	}
	if c.Subscribed {
		provider.Topics = c
	}
	return provider
}

// Manifest declares won deals beside the callback and the stream that tell of them.
func (c *DealCRM) Manifest() *v1.ProviderManifest {
	manifest := c.AccountFeed.Manifest()
	manifest.ProviderId, manifest.DisplayName = DealCRMID, "Example CRM"
	manifest.DataSource.WonDeals = true
	manifest.DataSource.ImportStreams = []*v1.ImportStream{{
		Id: DealCRMDeals, DisplayName: "Deals", SyncModes: []string{"all"}, Reader: v1.ImportReader_IMPORT_READER_EVENTS,
		ReadsChanges: true, ReconcileInterval: durationpb.New(5 * time.Minute),
	}}
	if c.ReadOnly {
		manifest.DataSource.ReceiveEvents = nil
	}
	if c.Token {
		manifest.DataSource.ReceiveEvents.SettingsSchemaJson = `{"type":"object","additionalProperties":false,"properties":{"token":{"type":"string","title":"Token","writeOnly":true}}}`
	}
	if c.Subscribed {
		manifest.DataSource.SubscriptionTopics = []*v1.SubscriptionTopic{{Id: DealCRMDeals, DisplayName: "Deals"}}
	}
	return manifest
}

// CheckConnection says also whether the account may read deals.
func (c *DealCRM) CheckConnection(ctx context.Context, req *v1.CheckConnectionRequest) (*v1.CheckConnectionResponse, error) {
	report, err := c.AccountFeed.CheckConnection(ctx, req)
	if err != nil || report.GetAccountId() == "" {
		return report, err
	}
	deals := v1.CheckState_CHECK_STATE_AVAILABLE
	if c.Forbidden {
		deals = v1.CheckState_CHECK_STATE_UNAVAILABLE
	}
	report.ImportStreams = nil
	report.Permissions = append(report.Permissions, &v1.PermissionCheck{Permission: v1.Permission_PERMISSION_WON_DEALS_READ, Availability: deals})
	return report, nil
}

// SetTopicSubscription does what is asked.
func (*DealCRM) SetTopicSubscription(context.Context, *v1.TopicSubscriptionRequest) (*v1.TopicSubscriptionResponse, error) {
	return &v1.TopicSubscriptionResponse{}, nil
}

// VerifyCallback takes the body DealCallback made.
func (*DealCRM) VerifyCallback(_ context.Context, req *v1.VerifyCallbackRequest) (*v1.VerifyCallbackResponse, error) {
	reported := &v1.BusinessEvents{}
	if err := protojson.Unmarshal(req.GetBody(), reported); err != nil {
		return nil, err
	}
	return &v1.VerifyCallbackResponse{
		Outcome: v1.CallbackOutcome_CALLBACK_OUTCOME_VERIFIED, Result: &v1.VerifyCallbackResponse_BusinessEvents{BusinessEvents: reported},
	}, nil
}

// DealCallback is the body of a callback that tells of events.
func DealCallback(deliveryID string, events ...*v1.EventSourceResult) ([]byte, error) {
	return protojson.Marshal(&v1.BusinessEvents{DeliveryId: deliveryID, Operations: events})
}

// Hold makes the CRM's stream give events, each as of its time.
func (c *DealCRM) Hold(events ...*v1.EventSourceResult) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.deals = append(c.deals, events...)
}

// ReadImportPage gives one page of the events held in the window, in the order they were held.
func (c *DealCRM) ReadImportPage(_ context.Context, req *v1.ReadImportPageRequest) (*v1.ReadImportPageResponse, error) {
	var from, until time.Time
	if window := req.GetWindow(); window.GetUpdatedFrom() != "" {
		var err error
		if from, err = time.Parse(time.RFC3339Nano, window.GetUpdatedFrom()); err != nil {
			return nil, err
		}
		if until, err = time.Parse(time.RFC3339Nano, window.GetUpdatedUntil()); err != nil {
			return nil, err
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	page := &v1.ReadImportPageResponse{Complete: true}
	for _, event := range slices.Clone(c.deals) {
		at := event.GetOccurredAt().AsTime()
		if at.Before(from) || (!until.IsZero() && !at.Before(until)) {
			continue
		}
		page.Operations = append(page.Operations, &v1.ImportOperation{Effect: &v1.ImportOperation_Event{Event: event}})
	}
	return page, nil
}

// DealWon tells that the deal id of the person at email was won at the time at.
func DealWon(id, email string, at time.Time, amount, currency string) *v1.EventSourceResult {
	event := dealEvent("won:"+id+":"+at.UTC().Format(time.RFC3339Nano), email, "Deal Won", at)
	event.GetTrack().Deal = &v1.EventSourceTrack_DealWon{DealWon: &v1.DealWon{ExternalId: id, WonAt: timestamppb.New(at), Amount: amount, Currency: currency}}
	return event
}

// DealLeftWon tells that the deal id left Won at the time at; an empty email names nobody.
func DealLeftWon(id, email string, at time.Time) *v1.EventSourceResult {
	event := dealEvent("left:"+id+":"+at.UTC().Format(time.RFC3339Nano), email, "Deal Reopened", at)
	event.GetTrack().Deal = &v1.EventSourceTrack_DealLeftWon{DealLeftWon: &v1.DealLeftWon{ExternalId: id, LeftAt: timestamppb.New(at)}}
	return event
}

func dealEvent(messageID, email, action string, at time.Time) *v1.EventSourceResult {
	return &v1.EventSourceResult{
		MessageId: messageID, Email: email, Call: v1.EventSourceCall_EVENT_SOURCE_CALL_TRACK, OccurredAt: timestamppb.New(at),
		Operation: &v1.EventSourceResult_Track{Track: &v1.EventSourceTrack{Action: action}},
	}
}
