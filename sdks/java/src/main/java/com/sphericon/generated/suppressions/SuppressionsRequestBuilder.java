package com.sphericon.generated.suppressions;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.CreateSuppressionInput;
import com.sphericon.generated.models.ProblemDetails;
import com.sphericon.generated.models.SuppressionResource;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /suppressions
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SuppressionsRequestBuilder extends BaseRequestBuilder {
    /**
     * Instantiates a new {@link SuppressionsRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public SuppressionsRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/suppressions", pathParameters);
    }
    /**
     * Instantiates a new {@link SuppressionsRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public SuppressionsRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/suppressions", rawUrl);
    }
    /**
     * Suppress a destination so no surface sends to it (a manual Suppression).Idempotent: an already-suppressed destination keeps its existing entry andreason. Lifting a suppression is not available through the API.
     * @param body Request body for suppressing a destination
     * @return a {@link SuppressionResource}
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public SuppressionResource post(@jakarta.annotation.Nonnull final CreateSuppressionInput body) {
        return post(body, null);
    }
    /**
     * Suppress a destination so no surface sends to it (a manual Suppression).Idempotent: an already-suppressed destination keeps its existing entry andreason. Lifting a suppression is not available through the API.
     * @param body Request body for suppressing a destination
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link SuppressionResource}
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public SuppressionResource post(@jakarta.annotation.Nonnull final CreateSuppressionInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = toPostRequestInformation(body, requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, SuppressionResource::createFromDiscriminatorValue);
    }
    /**
     * Suppress a destination so no surface sends to it (a manual Suppression).Idempotent: an already-suppressed destination keeps its existing entry andreason. Lifting a suppression is not available through the API.
     * @param body Request body for suppressing a destination
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final CreateSuppressionInput body) {
        return toPostRequestInformation(body, null);
    }
    /**
     * Suppress a destination so no surface sends to it (a manual Suppression).Idempotent: an already-suppressed destination keeps its existing entry andreason. Lifting a suppression is not available through the API.
     * @param body Request body for suppressing a destination
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final CreateSuppressionInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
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
     * @return a {@link SuppressionsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public SuppressionsRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new SuppressionsRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class PostRequestConfiguration extends BaseRequestConfiguration {
    }
}
