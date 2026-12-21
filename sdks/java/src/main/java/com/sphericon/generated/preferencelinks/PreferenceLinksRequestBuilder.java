package com.sphericon.generated.preferencelinks;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.CreatePreferenceLinkInput;
import com.sphericon.generated.models.PreferenceLinkResource;
import com.sphericon.generated.models.ProblemDetails;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /preference-links
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class PreferenceLinksRequestBuilder extends BaseRequestBuilder {
    /**
     * Instantiates a new {@link PreferenceLinksRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public PreferenceLinksRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/preference-links", pathParameters);
    }
    /**
     * Instantiates a new {@link PreferenceLinksRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public PreferenceLinksRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/preference-links", rawUrl);
    }
    /**
     * Make a link to the Preference page of an email address, for the &quot;Email settings&quot; button of yourown product (ADR 0278). It is valid for 24 hours. The page it opens lists what the addressreceives and lets the person leave a Sending source at once, with the `via` `link` and nomessage credited. It never widens: a return to a source, or from everything, sends the freshlink to the address first, as from a message older than 7 days, and the person finishes there.After 24 hours the link opens the page for an invalid link, which says to ask for a new onewhere the person came from. The answer is the same whether or not a Contact holds the address,and nothing is recorded. The address is never in the URL, and the link carries it sealed. It isnot an MCP tool.
     * @param body Request body for a link to a person&apos;s Preference page: the address travels in the body, never in a URL
     * @return a {@link PreferenceLinkResource}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public PreferenceLinkResource post(@jakarta.annotation.Nonnull final CreatePreferenceLinkInput body) {
        return post(body, null);
    }
    /**
     * Make a link to the Preference page of an email address, for the &quot;Email settings&quot; button of yourown product (ADR 0278). It is valid for 24 hours. The page it opens lists what the addressreceives and lets the person leave a Sending source at once, with the `via` `link` and nomessage credited. It never widens: a return to a source, or from everything, sends the freshlink to the address first, as from a message older than 7 days, and the person finishes there.After 24 hours the link opens the page for an invalid link, which says to ask for a new onewhere the person came from. The answer is the same whether or not a Contact holds the address,and nothing is recorded. The address is never in the URL, and the link carries it sealed. It isnot an MCP tool.
     * @param body Request body for a link to a person&apos;s Preference page: the address travels in the body, never in a URL
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link PreferenceLinkResource}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public PreferenceLinkResource post(@jakarta.annotation.Nonnull final CreatePreferenceLinkInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = toPostRequestInformation(body, requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, PreferenceLinkResource::createFromDiscriminatorValue);
    }
    /**
     * Make a link to the Preference page of an email address, for the &quot;Email settings&quot; button of yourown product (ADR 0278). It is valid for 24 hours. The page it opens lists what the addressreceives and lets the person leave a Sending source at once, with the `via` `link` and nomessage credited. It never widens: a return to a source, or from everything, sends the freshlink to the address first, as from a message older than 7 days, and the person finishes there.After 24 hours the link opens the page for an invalid link, which says to ask for a new onewhere the person came from. The answer is the same whether or not a Contact holds the address,and nothing is recorded. The address is never in the URL, and the link carries it sealed. It isnot an MCP tool.
     * @param body Request body for a link to a person&apos;s Preference page: the address travels in the body, never in a URL
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final CreatePreferenceLinkInput body) {
        return toPostRequestInformation(body, null);
    }
    /**
     * Make a link to the Preference page of an email address, for the &quot;Email settings&quot; button of yourown product (ADR 0278). It is valid for 24 hours. The page it opens lists what the addressreceives and lets the person leave a Sending source at once, with the `via` `link` and nomessage credited. It never widens: a return to a source, or from everything, sends the freshlink to the address first, as from a message older than 7 days, and the person finishes there.After 24 hours the link opens the page for an invalid link, which says to ask for a new onewhere the person came from. The answer is the same whether or not a Contact holds the address,and nothing is recorded. The address is never in the URL, and the link carries it sealed. It isnot an MCP tool.
     * @param body Request body for a link to a person&apos;s Preference page: the address travels in the body, never in a URL
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final CreatePreferenceLinkInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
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
     * @return a {@link PreferenceLinksRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public PreferenceLinksRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new PreferenceLinksRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class PostRequestConfiguration extends BaseRequestConfiguration {
    }
}
