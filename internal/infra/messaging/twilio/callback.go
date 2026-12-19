package twilio

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/getsphericon/sphericon/internal/infra/httptelemetry"
)

var accountSID = regexp.MustCompile(`^AC[0-9a-fA-F]{32}$`)
var phoneNumberSID = regexp.MustCompile(`^PN[0-9a-fA-F]{32}$`)

// NumberCallback is Twilio's read of the inbound SMS assignment on one owned number.
type NumberCallback struct {
	URL              string `json:"sms_url"`
	Method           string `json:"sms_method"`
	ApplicationSID   string `json:"sms_application_sid"`
	MessagingService string `json:"messaging_service_sid"`
	FallbackURL      string `json:"sms_fallback_url"`
}

// NumberCallbacks reads only the direct number assignment. The shared callback executor
// exposes registration but does not expose Twilio's current assignment.
type NumberCallbacks struct {
	apiURL string
	client *http.Client
}

func NewNumberCallbacks(apiURL string) *NumberCallbacks {
	return &NumberCallbacks{
		apiURL: strings.TrimRight(apiURL, "/"),
		client: httptelemetry.New(httptelemetry.WithTimeout(10*time.Second),
			httptelemetry.WithCheckRedirect(func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse })),
	}
}

// Read returns a callback only for an exact match in the authorized account.
// A failed or ambiguous read conveys no evidence and its Provider response stays private.
func (c *NumberCallbacks) Read(ctx context.Context, authorization map[string]string, from string) (NumberCallback, bool) {
	account := authorization["accountSid"]
	if !accountSID.MatchString(account) {
		return NumberCallback{}, false
	}
	query := url.Values{"PhoneNumber": {from}, "PageSize": {"2"}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		c.apiURL+"/2010-04-01/Accounts/"+account+"/IncomingPhoneNumbers.json?"+query.Encode(), http.NoBody)
	if err != nil {
		return NumberCallback{}, false
	}
	user, secret := account, authorization["authToken"]
	if sid := authorization["apiKeySid"]; sid != "" {
		user, secret = sid, authorization["apiKeySecret"]
	}
	req.SetBasicAuth(user, secret)
	res, err := c.client.Do(req)
	if err != nil {
		return NumberCallback{}, false
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return NumberCallback{}, false
	}
	var page struct {
		Numbers []struct {
			NumberCallback

			Account string `json:"account_sid"`
			Number  string `json:"phone_number"`
			SID     string `json:"sid"`
		} `json:"incoming_phone_numbers"`
		Next string `json:"next_page_uri"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&page); err != nil || page.Next != "" {
		return NumberCallback{}, false
	}
	var callback NumberCallback
	found := false
	for i := range page.Numbers {
		number := &page.Numbers[i]
		if number.Number != from {
			continue
		}
		if found || number.Account != account || !phoneNumberSID.MatchString(number.SID) {
			return NumberCallback{}, false
		}
		callback, found = number.NumberCallback, true
	}
	return callback, found
}
