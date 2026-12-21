package com.sphericon.generated.integrations.item.keyrotations;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.IntegrationKeyRotation;
import com.sphericon.generated.models.ProblemDetails;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /integrations/{integrationId}/key-rotations
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class KeyRotationsRequestBuilder extends BaseRequestBuilder {
    /**
     * Instantiates a new {@link KeyRotationsRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public KeyRotationsRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/integrations/{integrationId}/key-rotations", pathParameters);
    }
    /**
     * Instantiates a new {@link KeyRotationsRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public KeyRotationsRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/integrations/{integrationId}/key-rotations", rawUrl);
    }
    /**
     * Replace the Integration&apos;s hook key. The new key takes over at once; the previous hook URL keeps accepting callbacks for 24 hours, so the new one can be pasted into the provider meanwhile. A hook URL registered at the Provider follows the new key at once (the Provider&apos;s refusal is a 400). A rotation during an overlap is refused with 409, whose body names when that rotation started and until when its previous key works; a deleted integration answers 404. Needs a person: hidden from MCP.
     * @return a {@link IntegrationKeyRotation}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public IntegrationKeyRotation post() {
        return post(null);
    }
    /**
     * Replace the Integration&apos;s hook key. The new key takes over at once; the previous hook URL keeps accepting callbacks for 24 hours, so the new one can be pasted into the provider meanwhile. A hook URL registered at the Provider follows the new key at once (the Provider&apos;s refusal is a 400). A rotation during an overlap is refused with 409, whose body names when that rotation started and until when its previous key works; a deleted integration answers 404. Needs a person: hidden from MCP.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link IntegrationKeyRotation}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public IntegrationKeyRotation post(@jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = toPostRequestInformation(requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, IntegrationKeyRotation::createFromDiscriminatorValue);
    }
    /**
     * Replace the Integration&apos;s hook key. The new key takes over at once; the previous hook URL keeps accepting callbacks for 24 hours, so the new one can be pasted into the provider meanwhile. A hook URL registered at the Provider follows the new key at once (the Provider&apos;s refusal is a 400). A rotation during an overlap is refused with 409, whose body names when that rotation started and until when its previous key works; a deleted integration answers 404. Needs a person: hidden from MCP.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation() {
        return toPostRequestInformation(null);
    }
    /**
     * Replace the Integration&apos;s hook key. The new key takes over at once; the previous hook URL keeps accepting callbacks for 24 hours, so the new one can be pasted into the provider meanwhile. A hook URL registered at the Provider follows the new key at once (the Provider&apos;s refusal is a 400). A rotation during an overlap is refused with 409, whose body names when that rotation started and until when its previous key works; a deleted integration answers 404. Needs a person: hidden from MCP.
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
     * @return a {@link KeyRotationsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public KeyRotationsRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new KeyRotationsRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class PostRequestConfiguration extends BaseRequestConfiguration {
    }
}
