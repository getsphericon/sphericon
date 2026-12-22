package com.sphericon.generated.integrations;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.QueryParameters;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.integrations.item.WithIntegrationItemRequestBuilder;
import com.sphericon.generated.models.CreateIntegrationInput;
import com.sphericon.generated.models.IntegrationPage;
import com.sphericon.generated.models.IntegrationResource;
import com.sphericon.generated.models.ProblemDetails;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /integrations
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class IntegrationsRequestBuilder extends BaseRequestBuilder {
    /**
     * Gets an item from the com.sphericon.generated.integrations.item collection
     * @param integrationId Unique identifier
     * @return a {@link WithIntegrationItemRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public WithIntegrationItemRequestBuilder byIntegrationId(@jakarta.annotation.Nonnull final String integrationId) {
        Objects.requireNonNull(integrationId);
        final HashMap<String, Object> urlTplParams = new HashMap<String, Object>(this.pathParameters);
        urlTplParams.put("integrationId", integrationId);
        return new WithIntegrationItemRequestBuilder(urlTplParams, requestAdapter);
    }
    /**
     * Instantiates a new {@link IntegrationsRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public IntegrationsRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/integrations{?page,pageSize}", pathParameters);
    }
    /**
     * Instantiates a new {@link IntegrationsRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public IntegrationsRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/integrations{?page,pageSize}", rawUrl);
    }
    /**
     * List integrations, a page at a time
     * @return a {@link IntegrationPage}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public IntegrationPage get() {
        return get(null);
    }
    /**
     * List integrations, a page at a time
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link IntegrationPage}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public IntegrationPage get(@jakarta.annotation.Nullable final java.util.function.Consumer<GetRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = toGetRequestInformation(requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, IntegrationPage::createFromDiscriminatorValue);
    }
    /**
     * Create an integration
     * @param body Create a Sending integration. Authorize the Provider in a Connection first when the senderconfiguration takes a `connectionId`. The configuration kind determines the Channel and Provider.A Built-in provider&apos;s sender, such as the Test inbox, is a `generic` config with no `connectionId`.
     * @return a {@link IntegrationResource}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public IntegrationResource post(@jakarta.annotation.Nonnull final CreateIntegrationInput body) {
        return post(body, null);
    }
    /**
     * Create an integration
     * @param body Create a Sending integration. Authorize the Provider in a Connection first when the senderconfiguration takes a `connectionId`. The configuration kind determines the Channel and Provider.A Built-in provider&apos;s sender, such as the Test inbox, is a `generic` config with no `connectionId`.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link IntegrationResource}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public IntegrationResource post(@jakarta.annotation.Nonnull final CreateIntegrationInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = toPostRequestInformation(body, requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, IntegrationResource::createFromDiscriminatorValue);
    }
    /**
     * List integrations, a page at a time
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toGetRequestInformation() {
        return toGetRequestInformation(null);
    }
    /**
     * List integrations, a page at a time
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
     * Create an integration
     * @param body Create a Sending integration. Authorize the Provider in a Connection first when the senderconfiguration takes a `connectionId`. The configuration kind determines the Channel and Provider.A Built-in provider&apos;s sender, such as the Test inbox, is a `generic` config with no `connectionId`.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final CreateIntegrationInput body) {
        return toPostRequestInformation(body, null);
    }
    /**
     * Create an integration
     * @param body Create a Sending integration. Authorize the Provider in a Connection first when the senderconfiguration takes a `connectionId`. The configuration kind determines the Channel and Provider.A Built-in provider&apos;s sender, such as the Test inbox, is a `generic` config with no `connectionId`.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final CreateIntegrationInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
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
     * @return a {@link IntegrationsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public IntegrationsRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new IntegrationsRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * List integrations, a page at a time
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
