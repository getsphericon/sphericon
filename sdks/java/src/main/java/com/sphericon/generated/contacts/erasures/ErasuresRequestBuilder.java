package com.sphericon.generated.contacts.erasures;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.ContactErasureInput;
import com.sphericon.generated.models.ProblemDetails;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /contacts/erasures
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ErasuresRequestBuilder extends BaseRequestBuilder {
    /**
     * Instantiates a new {@link ErasuresRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public ErasuresRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/contacts/erasures", pathParameters);
    }
    /**
     * Instantiates a new {@link ErasuresRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public ErasuresRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/contacts/erasures", rawUrl);
    }
    /**
     * Erase a contact by `id`, by `email` (also anonymizes delivery records to an address thatnever had a contact) or by `visitorId` (an anonymous visitor and its events), exactly one ofthe three, named in the body (GDPR Art. 17; ADR 0222). The same rules as deleting by idapply. Requires the contacts:erase scope.
     * @param body The Contact an Erasure names: exactly one of `id`, `email` or `visitorId`.
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    public void post(@jakarta.annotation.Nonnull final ContactErasureInput body) {
        post(body, null);
    }
    /**
     * Erase a contact by `id`, by `email` (also anonymizes delivery records to an address thatnever had a contact) or by `visitorId` (an anonymous visitor and its events), exactly one ofthe three, named in the body (GDPR Art. 17; ADR 0222). The same rules as deleting by idapply. Requires the contacts:erase scope.
     * @param body The Contact an Erasure names: exactly one of `id`, `email` or `visitorId`.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    public void post(@jakarta.annotation.Nonnull final ContactErasureInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = toPostRequestInformation(body, requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        this.requestAdapter.sendPrimitive(requestInfo, errorMapping, Void.class);
    }
    /**
     * Erase a contact by `id`, by `email` (also anonymizes delivery records to an address thatnever had a contact) or by `visitorId` (an anonymous visitor and its events), exactly one ofthe three, named in the body (GDPR Art. 17; ADR 0222). The same rules as deleting by idapply. Requires the contacts:erase scope.
     * @param body The Contact an Erasure names: exactly one of `id`, `email` or `visitorId`.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final ContactErasureInput body) {
        return toPostRequestInformation(body, null);
    }
    /**
     * Erase a contact by `id`, by `email` (also anonymizes delivery records to an address thatnever had a contact) or by `visitorId` (an anonymous visitor and its events), exactly one ofthe three, named in the body (GDPR Art. 17; ADR 0222). The same rules as deleting by idapply. Requires the contacts:erase scope.
     * @param body The Contact an Erasure names: exactly one of `id`, `email` or `visitorId`.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final ContactErasureInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = new RequestInformation(HttpMethod.POST, urlTemplate, pathParameters);
        requestInfo.configure(requestConfiguration, PostRequestConfiguration::new);
        requestInfo.headers.tryAdd("Accept", "application/problem+json");
        requestInfo.setContentFromParsable(requestAdapter, "application/json", body);
        return requestInfo;
    }
    /**
     * Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
     * @param rawUrl The raw URL to use for the request builder.
     * @return a {@link ErasuresRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public ErasuresRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new ErasuresRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class PostRequestConfiguration extends BaseRequestConfiguration {
    }
}
