package com.sphericon.generated.webhooks.item;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.ProblemDetails;
import com.sphericon.generated.models.UpdateWebhookInput;
import com.sphericon.generated.models.WebhookResource;
import com.sphericon.generated.webhooks.item.attempts.AttemptsRequestBuilder;
import com.sphericon.generated.webhooks.item.redeliveries.RedeliveriesRequestBuilder;
import com.sphericon.generated.webhooks.item.secretrotations.SecretRotationsRequestBuilder;
import com.sphericon.generated.webhooks.item.testdeliveries.TestDeliveriesRequestBuilder;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /webhooks/{webhookId}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class WithWebhookItemRequestBuilder extends BaseRequestBuilder {
    /**
     * The attempts property
     * @return a {@link AttemptsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public AttemptsRequestBuilder attempts() {
        return new AttemptsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The redeliveries property
     * @return a {@link RedeliveriesRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public RedeliveriesRequestBuilder redeliveries() {
        return new RedeliveriesRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The secretRotations property
     * @return a {@link SecretRotationsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public SecretRotationsRequestBuilder secretRotations() {
        return new SecretRotationsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The testDeliveries property
     * @return a {@link TestDeliveriesRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public TestDeliveriesRequestBuilder testDeliveries() {
        return new TestDeliveriesRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * Instantiates a new {@link WithWebhookItemRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public WithWebhookItemRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/webhooks/{webhookId}", pathParameters);
    }
    /**
     * Instantiates a new {@link WithWebhookItemRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public WithWebhookItemRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/webhooks/{webhookId}", rawUrl);
    }
    /**
     * Delete a Webhook endpoint
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    public void delete() {
        delete(null);
    }
    /**
     * Delete a Webhook endpoint
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    public void delete(@jakarta.annotation.Nullable final java.util.function.Consumer<DeleteRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = toDeleteRequestInformation(requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        this.requestAdapter.sendPrimitive(requestInfo, errorMapping, Void.class);
    }
    /**
     * Read a Webhook endpoint by its id. The answer&apos;s `ETag` is its Revision
     * @return a {@link WebhookResource}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public WebhookResource get() {
        return get(null);
    }
    /**
     * Read a Webhook endpoint by its id. The answer&apos;s `ETag` is its Revision
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link WebhookResource}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public WebhookResource get(@jakarta.annotation.Nullable final java.util.function.Consumer<GetRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = toGetRequestInformation(requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, WebhookResource::createFromDiscriminatorValue);
    }
    /**
     * Update a webhook endpoint. Keeping or selecting Suppression events also requires suppressions:write, and `audit.entry` audit:read.
     * @param body Request body for updating a webhook endpoint
     * @return a {@link WebhookResource}
     * @throws ProblemDetails When receiving a 412 status code
     * @throws ProblemDetails When receiving a 428 status code
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public WebhookResource patch(@jakarta.annotation.Nonnull final UpdateWebhookInput body) {
        return patch(body, null);
    }
    /**
     * Update a webhook endpoint. Keeping or selecting Suppression events also requires suppressions:write, and `audit.entry` audit:read.
     * @param body Request body for updating a webhook endpoint
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link WebhookResource}
     * @throws ProblemDetails When receiving a 412 status code
     * @throws ProblemDetails When receiving a 428 status code
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public WebhookResource patch(@jakarta.annotation.Nonnull final UpdateWebhookInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PatchRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = toPatchRequestInformation(body, requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("412", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("428", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, WebhookResource::createFromDiscriminatorValue);
    }
    /**
     * Delete a Webhook endpoint
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toDeleteRequestInformation() {
        return toDeleteRequestInformation(null);
    }
    /**
     * Delete a Webhook endpoint
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toDeleteRequestInformation(@jakarta.annotation.Nullable final java.util.function.Consumer<DeleteRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = new RequestInformation(HttpMethod.DELETE, urlTemplate, pathParameters);
        requestInfo.configure(requestConfiguration, DeleteRequestConfiguration::new);
        requestInfo.headers.tryAdd("Accept", "application/problem+json");
        return requestInfo;
    }
    /**
     * Read a Webhook endpoint by its id. The answer&apos;s `ETag` is its Revision
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toGetRequestInformation() {
        return toGetRequestInformation(null);
    }
    /**
     * Read a Webhook endpoint by its id. The answer&apos;s `ETag` is its Revision
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toGetRequestInformation(@jakarta.annotation.Nullable final java.util.function.Consumer<GetRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = new RequestInformation(HttpMethod.GET, urlTemplate, pathParameters);
        requestInfo.configure(requestConfiguration, GetRequestConfiguration::new);
        requestInfo.headers.tryAdd("Accept", "application/json");
        return requestInfo;
    }
    /**
     * Update a webhook endpoint. Keeping or selecting Suppression events also requires suppressions:write, and `audit.entry` audit:read.
     * @param body Request body for updating a webhook endpoint
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPatchRequestInformation(@jakarta.annotation.Nonnull final UpdateWebhookInput body) {
        return toPatchRequestInformation(body, null);
    }
    /**
     * Update a webhook endpoint. Keeping or selecting Suppression events also requires suppressions:write, and `audit.entry` audit:read.
     * @param body Request body for updating a webhook endpoint
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPatchRequestInformation(@jakarta.annotation.Nonnull final UpdateWebhookInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PatchRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = new RequestInformation(HttpMethod.PATCH, urlTemplate, pathParameters);
        requestInfo.configure(requestConfiguration, PatchRequestConfiguration::new);
        requestInfo.headers.tryAdd("Accept", "application/json");
        requestInfo.setContentFromParsable(requestAdapter, "application/merge-patch+json", body);
        return requestInfo;
    }
    /**
     * Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
     * @param rawUrl The raw URL to use for the request builder.
     * @return a {@link WithWebhookItemRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public WithWebhookItemRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new WithWebhookItemRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class DeleteRequestConfiguration extends BaseRequestConfiguration {
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class GetRequestConfiguration extends BaseRequestConfiguration {
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class PatchRequestConfiguration extends BaseRequestConfiguration {
    }
}
