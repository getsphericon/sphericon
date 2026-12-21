package com.sphericon.generated.destinationlookups;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.DestinationState;
import com.sphericon.generated.models.LookupDestinationInput;
import com.sphericon.generated.models.ProblemDetails;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /destination-lookups
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class DestinationLookupsRequestBuilder extends BaseRequestBuilder {
    /**
     * Instantiates a new {@link DestinationLookupsRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public DestinationLookupsRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/destination-lookups", pathParameters);
    }
    /**
     * Instantiates a new {@link DestinationLookupsRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public DestinationLookupsRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/destination-lookups", rawUrl);
    }
    /**
     * Look up the state of a Destination by its address, which travels in the body so that nopersonal data is in a URL: its Suppression, its Confirmation, its Unsubscribes and itsEngagement tracking consent in one answer. It works for an address no Contact holds, such asone suppressed before the person signed up, and it answers the rows the send path reads. Itonly reads and takes no `Idempotency-Key`.
     * @param body Request body for looking up a Destination: the address travels in the body, never in a URL
     * @return a {@link DestinationState}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public DestinationState post(@jakarta.annotation.Nonnull final LookupDestinationInput body) {
        return post(body, null);
    }
    /**
     * Look up the state of a Destination by its address, which travels in the body so that nopersonal data is in a URL: its Suppression, its Confirmation, its Unsubscribes and itsEngagement tracking consent in one answer. It works for an address no Contact holds, such asone suppressed before the person signed up, and it answers the rows the send path reads. Itonly reads and takes no `Idempotency-Key`.
     * @param body Request body for looking up a Destination: the address travels in the body, never in a URL
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link DestinationState}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public DestinationState post(@jakarta.annotation.Nonnull final LookupDestinationInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = toPostRequestInformation(body, requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, DestinationState::createFromDiscriminatorValue);
    }
    /**
     * Look up the state of a Destination by its address, which travels in the body so that nopersonal data is in a URL: its Suppression, its Confirmation, its Unsubscribes and itsEngagement tracking consent in one answer. It works for an address no Contact holds, such asone suppressed before the person signed up, and it answers the rows the send path reads. Itonly reads and takes no `Idempotency-Key`.
     * @param body Request body for looking up a Destination: the address travels in the body, never in a URL
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final LookupDestinationInput body) {
        return toPostRequestInformation(body, null);
    }
    /**
     * Look up the state of a Destination by its address, which travels in the body so that nopersonal data is in a URL: its Suppression, its Confirmation, its Unsubscribes and itsEngagement tracking consent in one answer. It works for an address no Contact holds, such asone suppressed before the person signed up, and it answers the rows the send path reads. Itonly reads and takes no `Idempotency-Key`.
     * @param body Request body for looking up a Destination: the address travels in the body, never in a URL
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final LookupDestinationInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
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
     * @return a {@link DestinationLookupsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public DestinationLookupsRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new DestinationLookupsRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class PostRequestConfiguration extends BaseRequestConfiguration {
    }
}
