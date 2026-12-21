package com.sphericon.generated.unsubscribes;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.QueryParameters;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.CreateUnsubscribeInput;
import com.sphericon.generated.models.ProblemDetails;
import com.sphericon.generated.models.UnsubscribePage;
import com.sphericon.generated.models.UnsubscribeResource;
import com.sphericon.generated.unsubscribes.item.WithUnsubscribeItemRequestBuilder;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /unsubscribes
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class UnsubscribesRequestBuilder extends BaseRequestBuilder {
    /**
     * Gets an item from the com.sphericon.generated.unsubscribes.item collection
     * @param unsubscribeId Unique identifier
     * @return a {@link WithUnsubscribeItemRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public WithUnsubscribeItemRequestBuilder byUnsubscribeId(@jakarta.annotation.Nonnull final String unsubscribeId) {
        Objects.requireNonNull(unsubscribeId);
        final HashMap<String, Object> urlTplParams = new HashMap<String, Object>(this.pathParameters);
        urlTplParams.put("unsubscribeId", unsubscribeId);
        return new WithUnsubscribeItemRequestBuilder(urlTplParams, requestAdapter);
    }
    /**
     * Instantiates a new {@link UnsubscribesRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public UnsubscribesRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/unsubscribes{?page,pageSize}", pathParameters);
    }
    /**
     * Instantiates a new {@link UnsubscribesRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public UnsubscribesRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/unsubscribes{?page,pageSize}", rawUrl);
    }
    /**
     * List the Unsubscribes that stand, a page at a time. The list has no address filter: an address is looked up with `POST /destination-lookups`.
     * @return a {@link UnsubscribePage}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public UnsubscribePage get() {
        return get(null);
    }
    /**
     * List the Unsubscribes that stand, a page at a time. The list has no address filter: an address is looked up with `POST /destination-lookups`.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link UnsubscribePage}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public UnsubscribePage get(@jakarta.annotation.Nullable final java.util.function.Consumer<GetRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = toGetRequestInformation(requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, UnsubscribePage::createFromDiscriminatorValue);
    }
    /**
     * Record that a destination unsubscribed from a sending source, for an opt-out that reached youby any route. On `email` the request names the `sendingSource` the person left: `broadcasts`,an Automation, a Topic, or `everything`. On `telegram` and `sms` it is `everything`and may be left out. Idempotent. An opt-out recorded by anAPI token has the `via` `api`, which `POST /unsubscribe-lifts` can lift; one an Agent connectionrecords is `manual`. A later opt-out by any other route replaces the `via` of a standing `api`one and counts no second unsubscribe. Lifting a Suppression is not available through the API.
     * @param body Request body for recording an unsubscribe
     * @return a {@link UnsubscribeResource}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public UnsubscribeResource post(@jakarta.annotation.Nonnull final CreateUnsubscribeInput body) {
        return post(body, null);
    }
    /**
     * Record that a destination unsubscribed from a sending source, for an opt-out that reached youby any route. On `email` the request names the `sendingSource` the person left: `broadcasts`,an Automation, a Topic, or `everything`. On `telegram` and `sms` it is `everything`and may be left out. Idempotent. An opt-out recorded by anAPI token has the `via` `api`, which `POST /unsubscribe-lifts` can lift; one an Agent connectionrecords is `manual`. A later opt-out by any other route replaces the `via` of a standing `api`one and counts no second unsubscribe. Lifting a Suppression is not available through the API.
     * @param body Request body for recording an unsubscribe
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link UnsubscribeResource}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public UnsubscribeResource post(@jakarta.annotation.Nonnull final CreateUnsubscribeInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = toPostRequestInformation(body, requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, UnsubscribeResource::createFromDiscriminatorValue);
    }
    /**
     * List the Unsubscribes that stand, a page at a time. The list has no address filter: an address is looked up with `POST /destination-lookups`.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toGetRequestInformation() {
        return toGetRequestInformation(null);
    }
    /**
     * List the Unsubscribes that stand, a page at a time. The list has no address filter: an address is looked up with `POST /destination-lookups`.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toGetRequestInformation(@jakarta.annotation.Nullable final java.util.function.Consumer<GetRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = new RequestInformation(HttpMethod.GET, urlTemplate, pathParameters);
        requestInfo.configure(requestConfiguration, GetRequestConfiguration::new, x -> x.queryParameters);
        requestInfo.headers.tryAdd("Accept", "application/json");
        return requestInfo;
    }
    /**
     * Record that a destination unsubscribed from a sending source, for an opt-out that reached youby any route. On `email` the request names the `sendingSource` the person left: `broadcasts`,an Automation, a Topic, or `everything`. On `telegram` and `sms` it is `everything`and may be left out. Idempotent. An opt-out recorded by anAPI token has the `via` `api`, which `POST /unsubscribe-lifts` can lift; one an Agent connectionrecords is `manual`. A later opt-out by any other route replaces the `via` of a standing `api`one and counts no second unsubscribe. Lifting a Suppression is not available through the API.
     * @param body Request body for recording an unsubscribe
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final CreateUnsubscribeInput body) {
        return toPostRequestInformation(body, null);
    }
    /**
     * Record that a destination unsubscribed from a sending source, for an opt-out that reached youby any route. On `email` the request names the `sendingSource` the person left: `broadcasts`,an Automation, a Topic, or `everything`. On `telegram` and `sms` it is `everything`and may be left out. Idempotent. An opt-out recorded by anAPI token has the `via` `api`, which `POST /unsubscribe-lifts` can lift; one an Agent connectionrecords is `manual`. A later opt-out by any other route replaces the `via` of a standing `api`one and counts no second unsubscribe. Lifting a Suppression is not available through the API.
     * @param body Request body for recording an unsubscribe
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final CreateUnsubscribeInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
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
     * @return a {@link UnsubscribesRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public UnsubscribesRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new UnsubscribesRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * List the Unsubscribes that stand, a page at a time. The list has no address filter: an address is looked up with `POST /destination-lookups`.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class GetQueryParameters implements QueryParameters {
        /**
         * The number of the page, from 1: 1 when absent. A page past the last one is empty
         */
        @jakarta.annotation.Nullable
        public Integer page;
        /**
         * Most items on the page: 25 when absent, at most 100; a larger size is refused
         */
        @jakarta.annotation.Nullable
        public Integer pageSize;
        /**
         * Extracts the query parameters into a map for the URI template parsing.
         * @return a {@link Map<String, Object>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, Object> toQueryParameters() {
            final Map<String, Object> allQueryParams = new HashMap();
            allQueryParams.put("page", page);
            allQueryParams.put("pageSize", pageSize);
            return allQueryParams;
        }
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class GetRequestConfiguration extends BaseRequestConfiguration {
        /**
         * Request query parameters
         */
        @jakarta.annotation.Nullable
        public GetQueryParameters queryParameters = new GetQueryParameters();
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class PostRequestConfiguration extends BaseRequestConfiguration {
    }
}
