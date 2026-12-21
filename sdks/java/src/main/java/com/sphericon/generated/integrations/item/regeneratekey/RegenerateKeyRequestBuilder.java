package com.sphericon.generated.integrations.item.regeneratekey;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.IntegrationResource;
import com.sphericon.generated.models.ProblemDetails;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /integrations/{integrationId}/regenerate-key
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class RegenerateKeyRequestBuilder extends BaseRequestBuilder {
    /**
     * Instantiates a new {@link RegenerateKeyRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public RegenerateKeyRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/integrations/{integrationId}/regenerate-key", pathParameters);
    }
    /**
     * Instantiates a new {@link RegenerateKeyRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public RegenerateKeyRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/integrations/{integrationId}/regenerate-key", rawUrl);
    }
    /**
     * Replace the Integration&apos;s hook key: the old hook URL stops working at once and the new one must be pasted into the provider; a hook URL registered at the Provider follows it (the Provider&apos;s refusal is a 400); a deleted integration answers 404. Needs a person: hidden from MCP.
     * @return a {@link IntegrationResource}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public IntegrationResource post() {
        return post(null);
    }
    /**
     * Replace the Integration&apos;s hook key: the old hook URL stops working at once and the new one must be pasted into the provider; a hook URL registered at the Provider follows it (the Provider&apos;s refusal is a 400); a deleted integration answers 404. Needs a person: hidden from MCP.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link IntegrationResource}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public IntegrationResource post(@jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = toPostRequestInformation(requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, IntegrationResource::createFromDiscriminatorValue);
    }
    /**
     * Replace the Integration&apos;s hook key: the old hook URL stops working at once and the new one must be pasted into the provider; a hook URL registered at the Provider follows it (the Provider&apos;s refusal is a 400); a deleted integration answers 404. Needs a person: hidden from MCP.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation() {
        return toPostRequestInformation(null);
    }
    /**
     * Replace the Integration&apos;s hook key: the old hook URL stops working at once and the new one must be pasted into the provider; a hook URL registered at the Provider follows it (the Provider&apos;s refusal is a 400); a deleted integration answers 404. Needs a person: hidden from MCP.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = new RequestInformation(HttpMethod.POST, urlTemplate, pathParameters);
        requestInfo.configure(requestConfiguration, PostRequestConfiguration::new);
        requestInfo.headers.tryAdd("Accept", "application/json");
        return requestInfo;
    }
    /**
     * Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
     * @param rawUrl The raw URL to use for the request builder.
     * @return a {@link RegenerateKeyRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public RegenerateKeyRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new RegenerateKeyRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class PostRequestConfiguration extends BaseRequestConfiguration {
    }
}
