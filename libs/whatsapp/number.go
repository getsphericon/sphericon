package whatsapp

import (
	"context"
	"net/http"
	"net/url"
)

// NumberStatus is the state of a business phone number. Only a connected number sends. Meta may add
// values.
type NumberStatus string

// NumberConnected is the status of a number that can send.
const NumberConnected NumberStatus = "CONNECTED"

// MessagingLimit is the tier of how many people a business portfolio may write to first within 24
// hours, shared by all its numbers. Meta may add values.
type MessagingLimit string

// The tiers of the messaging limit.
const (
	MessagingLimit50        MessagingLimit = "TIER_50"
	MessagingLimit250       MessagingLimit = "TIER_250"
	MessagingLimit1K        MessagingLimit = "TIER_1K"
	MessagingLimit2K        MessagingLimit = "TIER_2K"
	MessagingLimit10K       MessagingLimit = "TIER_10K"
	MessagingLimit100K      MessagingLimit = "TIER_100K"
	MessagingLimitUnlimited MessagingLimit = "TIER_UNLIMITED"
)

// Recipients is the number the tier stands for. It reports false for MessagingLimitUnlimited, which
// has none, and for a value it does not know.
func (l MessagingLimit) Recipients() (int, bool) {
	recipients, ok := map[MessagingLimit]int{
		MessagingLimit50: 50, MessagingLimit250: 250, MessagingLimit1K: 1_000, MessagingLimit2K: 2_000,
		MessagingLimit10K: 10_000, MessagingLimit100K: 100_000,
	}[l]
	return recipients, ok
}

// PhoneNumber is a business phone number.
type PhoneNumber struct {
	ID string
	// DisplayPhoneNumber is the number itself as Meta writes it for people, such as +1 555-010-0100.
	DisplayPhoneNumber string
	Status             NumberStatus
	// ThroughputLevel is Meta's name for how many messages a second the number may send, such as
	// STANDARD. It is empty when Meta reports none.
	ThroughputLevel string
	MessagingLimit  MessagingLimit
}

// PhoneNumber reads the number, status, throughput and messaging limit of a business phone number.
func (c *Client) PhoneNumber(ctx context.Context, token, phoneNumberID string) (PhoneNumber, error) {
	var answer struct {
		ID                 string       `json:"id"`
		DisplayPhoneNumber string       `json:"display_phone_number"`
		Status             NumberStatus `json:"status"`
		Throughput         struct {
			Level string `json:"level"`
		} `json:"throughput"`
		MessagingLimit MessagingLimit `json:"whatsapp_business_manager_messaging_limit"`
	}
	err := c.do(ctx, call{
		method: http.MethodGet, token: token, id: phoneNumberID,
		query: url.Values{fieldsParam: {"display_phone_number,status,throughput,whatsapp_business_manager_messaging_limit"}},
	}, &answer)
	if err != nil {
		return PhoneNumber{}, err
	}
	return PhoneNumber{
		ID: answer.ID, DisplayPhoneNumber: answer.DisplayPhoneNumber, Status: answer.Status,
		ThroughputLevel: answer.Throughput.Level, MessagingLimit: answer.MessagingLimit,
	}, nil
}
