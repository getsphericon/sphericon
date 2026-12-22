package com.sphericon.generated.webhooks.item.redeliveries;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.ProblemDetails;
import com.sphericon.generated.models.RedeliverWebhookInput;
import com.sphericon.generated.models.WebhookRedelivery;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /webhooks/{webhookId}/redeliveries
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class RedeliveriesRequestBuilder extends BaseRequestBuilder {
    /**
     * Instantiates a new {@link RedeliveriesRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public RedeliveriesRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/webhooks/{webhookId}/redeliveries", pathParameters);
    }
    /**
     * Instantiates a new {@link RedeliveriesRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public RedeliveriesRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/webhooks/{webhookId}/redeliveries", rawUrl);
    }
    /**
     * Send a kept delivery again, delivered or given up, with the same body and `webhook-id`, so a receiver that already has it drops it, signed at the time of sending. It is one attempt: no retry schedule, and a failure does not count toward disabling the endpoint. Answers `202`; the attempt appears in the attempt list with origin `redelivery`. A disabled endpoint answers `409` (`webhook_endpoint_disabled`); a delivery no longer kept, aged out after 30 days or erased with its Contact, answers `404`. Needs the webhooks:write scope.
     * @param body Request body for redelivering a kept delivery
     * @return a {@link WebhookRedelivery}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public WebhookRedelivery post(@jakarta.annotation.Nonnull final RedeliverWebhookInput body) {
        return post(body, null);
    }
    /**
     * Send a kept delivery again, delivered or given up, with the same body and `webhook-id`, so a receiver that already has it drops it, signed at the time of sending. It is one attempt: no retry schedule, and a failure does not count toward disabling the endpoint. Answers `202`; the attempt appears in the attempt list with origin `redelivery`. A disabled endpoint answers `409` (`webhook_endpoint_disabled`); a delivery no longer kept, aged out after 30 days or erased with its Contact, answers `404`. Needs the webhooks:write scope.
     * @param body Request body for redelivering a kept delivery
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link WebhookRedelivery}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public WebhookRedelivery post(@jakarta.annotation.Nonnull final RedeliverWebhookInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = toPostRequestInformation(body, requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, WebhookRedelivery::createFromDiscriminatorValue);
    }
    /**
     * Send a kept delivery again, delivered or given up, with the same body and `webhook-id`, so a receiver that already has it drops it, signed at the time of sending. It is one attempt: no retry schedule, and a failure does not count toward disabling the endpoint. Answers `202`; the attempt appears in the attempt list with origin `redelivery`. A disabled endpoint answers `409` (`webhook_endpoint_disabled`); a delivery no longer kept, aged out after 30 days or erased with its Contact, answers `404`. Needs the webhooks:write scope.
     * @param body Request body for redelivering a kept delivery
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final RedeliverWebhookInput body) {
        return toPostRequestInformation(body, null);
    }
    /**
     * Send a kept delivery again, delivered or given up, with the same body and `webhook-id`, so a receiver that already has it drops it, signed at the time of sending. It is one attempt: no retry schedule, and a failure does not count toward disabling the endpoint. Answers `202`; the attempt appears in the attempt list with origin `redelivery`. A disabled endpoint answers `409` (`webhook_endpoint_disabled`); a delivery no longer kept, aged out after 30 days or erased with its Contact, answers `404`. Needs the webhooks:write scope.
     * @param body Request body for redelivering a kept delivery
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final RedeliverWebhookInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = new RequestInformation(HttpMethod.POST, urlTemplate, pathParameters);
        requestInfo.configure(requestConfiguration, PostRequestConfiguration::new);
        requestInfo.headers.tryAdd("Accept", "application/json");
        requestInfo.setContentFromParsable(requestAdapter, "application/json", body);
        return requestInfo;
    }
    /**
     * Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
     * @param rawUrl The raw URL to use for the request builder.
     * @return a {@link RedeliveriesRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public RedeliveriesRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new RedeliveriesRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class PostRequestConfiguration extends BaseRequestConfiguration {
    }
}
