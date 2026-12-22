package com.sphericon.generated.webhookattempts;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.RequestAdapter;
import com.sphericon.generated.webhookattempts.item.WithWebhookAttemptItemRequestBuilder;
import java.util.HashMap;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /webhook-attempts
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class WebhookAttemptsRequestBuilder extends BaseRequestBuilder {
    /**
     * Gets an item from the com.sphericon.generated.webhookAttempts.item collection
     * @param webhookAttemptId Unique identifier
     * @return a {@link WithWebhookAttemptItemRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public WithWebhookAttemptItemRequestBuilder byWebhookAttemptId(@jakarta.annotation.Nonnull final String webhookAttemptId) {
        Objects.requireNonNull(webhookAttemptId);
        final HashMap<String, Object> urlTplParams = new HashMap<String, Object>(this.pathParameters);
        urlTplParams.put("webhookAttemptId", webhookAttemptId);
        return new WithWebhookAttemptItemRequestBuilder(urlTplParams, requestAdapter);
    }
    /**
     * Instantiates a new {@link WebhookAttemptsRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public WebhookAttemptsRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/webhook-attempts", pathParameters);
    }
    /**
     * Instantiates a new {@link WebhookAttemptsRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public WebhookAttemptsRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/webhook-attempts", rawUrl);
    }
}
