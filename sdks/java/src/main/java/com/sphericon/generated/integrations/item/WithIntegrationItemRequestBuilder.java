package com.sphericon.generated.integrations.item;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.integrations.item.regeneratekey.RegenerateKeyRequestBuilder;
import com.sphericon.generated.models.IntegrationResource;
import com.sphericon.generated.models.ProblemDetails;
import com.sphericon.generated.models.UpdateIntegrationInput;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /integrations/{integrationId}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class WithIntegrationItemRequestBuilder extends BaseRequestBuilder {
    /**
     * The regenerateKey property
     * @return a {@link RegenerateKeyRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public RegenerateKeyRequestBuilder regenerateKey() {
        return new RegenerateKeyRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * Instantiates a new {@link WithIntegrationItemRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public WithIntegrationItemRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/integrations/{integrationId}", pathParameters);
    }
    /**
     * Instantiates a new {@link WithIntegrationItemRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public WithIntegrationItemRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/integrations/{integrationId}", rawUrl);
    }
    /**
     * Delete an integration for good: it leaves the list, gives up the default and is never restored; what it sent keeps its history. Refused with 409 while a scheduled or sending broadcast, or an active email automation through the default, uses it (`usedBy` names them). A hook URL registered at the Provider is released, best effort.
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    public void delete() {
        delete(null);
    }
    /**
     * Delete an integration for good: it leaves the list, gives up the default and is never restored; what it sent keeps its history. Refused with 409 while a scheduled or sending broadcast, or an active email automation through the default, uses it (`usedBy` names them). A hook URL registered at the Provider is released, best effort.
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
     * Get an integration by ID, deleted or not
     * @return a {@link IntegrationResource}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public IntegrationResource get() {
        return get(null);
    }
    /**
     * Get an integration by ID, deleted or not
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link IntegrationResource}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public IntegrationResource get(@jakarta.annotation.Nullable final java.util.function.Consumer<GetRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = toGetRequestInformation(requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, IntegrationResource::createFromDiscriminatorValue);
    }
    /**
     * Update an integration; a deleted one is read-only and answers 404
     * @param body Update an Integration. Omit `config` to keep stored credentials; blank secret fields inside it keep the stored secret.
     * @return a {@link IntegrationResource}
     * @throws ProblemDetails When receiving a 412 status code
     * @throws ProblemDetails When receiving a 428 status code
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public IntegrationResource patch(@jakarta.annotation.Nonnull final UpdateIntegrationInput body) {
        return patch(body, null);
    }
    /**
     * Update an integration; a deleted one is read-only and answers 404
     * @param body Update an Integration. Omit `config` to keep stored credentials; blank secret fields inside it keep the stored secret.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link IntegrationResource}
     * @throws ProblemDetails When receiving a 412 status code
     * @throws ProblemDetails When receiving a 428 status code
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public IntegrationResource patch(@jakarta.annotation.Nonnull final UpdateIntegrationInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PatchRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = toPatchRequestInformation(body, requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("412", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("428", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, IntegrationResource::createFromDiscriminatorValue);
    }
    /**
     * Delete an integration for good: it leaves the list, gives up the default and is never restored; what it sent keeps its history. Refused with 409 while a scheduled or sending broadcast, or an active email automation through the default, uses it (`usedBy` names them). A hook URL registered at the Provider is released, best effort.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toDeleteRequestInformation() {
        return toDeleteRequestInformation(null);
    }
    /**
     * Delete an integration for good: it leaves the list, gives up the default and is never restored; what it sent keeps its history. Refused with 409 while a scheduled or sending broadcast, or an active email automation through the default, uses it (`usedBy` names them). A hook URL registered at the Provider is released, best effort.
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
     * Get an integration by ID, deleted or not
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toGetRequestInformation() {
        return toGetRequestInformation(null);
    }
    /**
     * Get an integration by ID, deleted or not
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
     * Update an integration; a deleted one is read-only and answers 404
     * @param body Update an Integration. Omit `config` to keep stored credentials; blank secret fields inside it keep the stored secret.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPatchRequestInformation(@jakarta.annotation.Nonnull final UpdateIntegrationInput body) {
        return toPatchRequestInformation(body, null);
    }
    /**
     * Update an integration; a deleted one is read-only and answers 404
     * @param body Update an Integration. Omit `config` to keep stored credentials; blank secret fields inside it keep the stored secret.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPatchRequestInformation(@jakarta.annotation.Nonnull final UpdateIntegrationInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PatchRequestConfiguration> requestConfiguration) {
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
     * @return a {@link WithIntegrationItemRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public WithIntegrationItemRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new WithIntegrationItemRequestBuilder(rawUrl, requestAdapter);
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
