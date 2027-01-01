package testhelper

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"
)

const (
	// ShopifyShop is the store a test authorizes.
	ShopifyShop = "fixture-store.myshopify.com"
	// ShopifyAppSecret is the secret of the app a test configures for Shopify.
	ShopifyAppSecret = "fixture-app-secret"
)

// ShopifyCallback is the signed query a store sends back from the authorization that state names.
func ShopifyCallback(tb testing.TB, shop, state string) string {
	tb.Helper()
	query := url.Values{
		"shop": {shop}, "code": {"fixture-code"}, "state": {state}, "timestamp": {"1800000000"},
	}
	mac := hmac.New(sha256.New, []byte(ShopifyAppSecret))
	_, err := mac.Write([]byte(query.Encode()))
	require.NoError(tb, err)
	query.Set("hmac", hex.EncodeToString(mac.Sum(nil)))
	return query.Encode()
}

// ShopifyWebhooks is the webhook subscriptions a fixture store holds at one address, one for each order topic.
type ShopifyWebhooks struct {
	// URI is the address the store posts to, empty while it holds no subscription.
	URI    string
	topics []string
}

// Reply answers a call about the subscriptions; an unrelated call is left unanswered.
func (w *ShopifyWebhooks) Reply(response *httptest.ResponseRecorder, query string, variables map[string]any) (bool, error) {
	const prefix = "gid://shopify/WebhookSubscription/"
	input, _ := variables["subscription"].(map[string]any)
	answer := func(field string, value any) error {
		return json.NewEncoder(response).Encode(map[string]any{"data": map[string]any{field: value}})
	}
	var err error
	switch {
	case strings.Contains(query, "webhookSubscriptionCreate"):
		topic, _ := variables["topic"].(string)
		w.URI, _ = input["uri"].(string)
		w.topics = append(w.topics, topic)
		err = answer("webhookSubscriptionCreate", map[string]any{"webhookSubscription": map[string]any{"id": prefix + topic}})
	case strings.Contains(query, "webhookSubscriptionUpdate"):
		err = answer("webhookSubscriptionUpdate", map[string]any{"webhookSubscription": map[string]any{"id": variables["id"]}})
	case strings.Contains(query, "webhookSubscriptionDelete"):
		id, _ := variables["id"].(string)
		w.topics = slices.DeleteFunc(w.topics, func(topic string) bool { return prefix+topic == id })
		if len(w.topics) == 0 {
			w.URI = ""
		}
		err = answer("webhookSubscriptionDelete", map[string]any{"deletedWebhookSubscriptionId": id})
	case strings.Contains(query, "webhookSubscriptions("):
		nodes := lo.Map(w.topics, func(topic string, _ int) map[string]any {
			return map[string]any{"id": prefix + topic, "uri": w.URI, "topic": topic}
		})
		err = answer("webhookSubscriptions", map[string]any{"nodes": nodes, "pageInfo": map[string]any{"hasNextPage": false}})
	default:
		return false, nil
	}
	return true, err
}
