package com.sphericon.generated.webhooks.item.testdeliveries;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.ProblemDetails;
import com.sphericon.generated.models.TestWebhookInput;
import com.sphericon.generated.models.WebhookTestResult;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /webhooks/{webhookId}/test-deliveries
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class TestDeliveriesRequestBuilder extends BaseRequestBuilder {
    /**
     * Instantiates a new {@link TestDeliveriesRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public TestDeliveriesRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/webhooks/{webhookId}/test-deliveries", pathParameters);
    }
    /**
     * Instantiates a new {@link TestDeliveriesRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public TestDeliveriesRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/webhooks/{webhookId}/test-deliveries", rawUrl);
    }
    /**
     * Send a sample event of the chosen type, signed as a real delivery, and return the receiver&apos;s answer. Does not change the endpoint&apos;s failure state. Needs the webhooks:test scope; a sample of a Suppression event also suppressions:write, and one of `audit.entry` audit:read.
     * @param body Request body for sending a sample event to a webhook endpoint
     * @return a {@link WebhookTestResult}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public WebhookTestResult post(@jakarta.annotation.Nonnull final TestWebhookInput body) {
        return post(body, null);
    }
    /**
     * Send a sample event of the chosen type, signed as a real delivery, and return the receiver&apos;s answer. Does not change the endpoint&apos;s failure state. Needs the webhooks:test scope; a sample of a Suppression event also suppressions:write, and one of `audit.entry` audit:read.
     * @param body Request body for sending a sample event to a webhook endpoint
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link WebhookTestResult}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public WebhookTestResult post(@jakarta.annotation.Nonnull final TestWebhookInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = toPostRequestInformation(body, requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, WebhookTestResult::createFromDiscriminatorValue);
    }
    /**
     * Send a sample event of the chosen type, signed as a real delivery, and return the receiver&apos;s answer. Does not change the endpoint&apos;s failure state. Needs the webhooks:test scope; a sample of a Suppression event also suppressions:write, and one of `audit.entry` audit:read.
     * @param body Request body for sending a sample event to a webhook endpoint
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final TestWebhookInput body) {
        return toPostRequestInformation(body, null);
    }
    /**
     * Send a sample event of the chosen type, signed as a real delivery, and return the receiver&apos;s answer. Does not change the endpoint&apos;s failure state. Needs the webhooks:test scope; a sample of a Suppression event also suppressions:write, and one of `audit.entry` audit:read.
     * @param body Request body for sending a sample event to a webhook endpoint
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final TestWebhookInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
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
     * @return a {@link TestDeliveriesRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public TestDeliveriesRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new TestDeliveriesRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class PostRequestConfiguration extends BaseRequestConfiguration {
    }
}
