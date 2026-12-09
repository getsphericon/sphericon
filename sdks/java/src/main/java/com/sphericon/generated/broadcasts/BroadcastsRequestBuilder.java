package com.sphericon.generated.broadcasts;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.QueryParameters;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.broadcasts.email.EmailRequestBuilder;
import com.sphericon.generated.broadcasts.item.BroadcastsItemRequestBuilder;
import com.sphericon.generated.broadcasts.sms.SmsRequestBuilder;
import com.sphericon.generated.broadcasts.telegram.TelegramRequestBuilder;
import com.sphericon.generated.models.BroadcastChannel;
import com.sphericon.generated.models.ProblemDetails;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /broadcasts
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class BroadcastsRequestBuilder extends BaseRequestBuilder {
    /**
     * The email property
     * @return a {@link EmailRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public EmailRequestBuilder email() {
        return new EmailRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The sms property
     * @return a {@link SmsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public SmsRequestBuilder sms() {
        return new SmsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The telegram property
     * @return a {@link TelegramRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public TelegramRequestBuilder telegram() {
        return new TelegramRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * Gets an item from the com.sphericon.generated.broadcasts.item collection
     * @param id Unique identifier
     * @return a {@link BroadcastsItemRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public BroadcastsItemRequestBuilder byId(@jakarta.annotation.Nonnull final String id) {
        Objects.requireNonNull(id);
        final HashMap<String, Object> urlTplParams = new HashMap<String, Object>(this.pathParameters);
        urlTplParams.put("id", id);
        return new BroadcastsItemRequestBuilder(urlTplParams, requestAdapter);
    }
    /**
     * Instantiates a new {@link BroadcastsRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public BroadcastsRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/broadcasts{?archived,channel,page,pageSize}", pathParameters);
    }
    /**
     * Instantiates a new {@link BroadcastsRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public BroadcastsRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/broadcasts{?archived,channel,page,pageSize}", rawUrl);
    }
    /**
     * List the broadcasts of every Channel, each as its summary
     * @return a {@link BroadcastsGetResponse}
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public BroadcastsGetResponse get() {
        return get(null);
    }
    /**
     * List the broadcasts of every Channel, each as its summary
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link BroadcastsGetResponse}
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public BroadcastsGetResponse get(@jakarta.annotation.Nullable final java.util.function.Consumer<GetRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = toGetRequestInformation(requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, BroadcastsGetResponse::createFromDiscriminatorValue);
    }
    /**
     * List the broadcasts of every Channel, each as its summary
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toGetRequestInformation() {
        return toGetRequestInformation(null);
    }
    /**
     * List the broadcasts of every Channel, each as its summary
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
     * Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
     * @param rawUrl The raw URL to use for the request builder.
     * @return a {@link BroadcastsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public BroadcastsRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new BroadcastsRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * List the broadcasts of every Channel, each as its summary
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class GetQueryParameters implements QueryParameters {
        /**
         * true lists the archived broadcasts instead of the kept ones; the default hides them
         */
        @jakarta.annotation.Nullable
        public Boolean archived;
        /**
         * Only the broadcasts on this Channel; every Channel when absent
         */
        @jakarta.annotation.Nullable
        public BroadcastChannel channel;
        /**
         * Page number (1-based)
         */
        @jakarta.annotation.Nullable
        public Integer page;
        /**
         * Page size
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
            allQueryParams.put("channel", channel);
            allQueryParams.put("archived", archived);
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
}
