package com.sphericon.generated.contacts.erase;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.QueryParameters;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.ProblemDetails;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /contacts/erase
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EraseRequestBuilder extends BaseRequestBuilder {
    /**
     * Instantiates a new {@link EraseRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public EraseRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/contacts/erase{?email,visitorId}", pathParameters);
    }
    /**
     * Instantiates a new {@link EraseRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public EraseRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/contacts/erase{?email,visitorId}", rawUrl);
    }
    /**
     * Erase by an identifier other than the contact id (GDPR Art. 17): by `email`(also anonymizes delivery records to an address that never had a contact) orby `visitorId` (an anonymous visitor and its events). Exactly one of the two.The same rules as deleting by id apply. Requires the contacts:erase scope.
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    public void delete() {
        delete(null);
    }
    /**
     * Erase by an identifier other than the contact id (GDPR Art. 17): by `email`(also anonymizes delivery records to an address that never had a contact) orby `visitorId` (an anonymous visitor and its events). Exactly one of the two.The same rules as deleting by id apply. Requires the contacts:erase scope.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    public void delete(@jakarta.annotation.Nullable final java.util.function.Consumer<DeleteRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = toDeleteRequestInformation(requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        this.requestAdapter.sendPrimitive(requestInfo, errorMapping, Void.class);
    }
    /**
     * Erase by an identifier other than the contact id (GDPR Art. 17): by `email`(also anonymizes delivery records to an address that never had a contact) orby `visitorId` (an anonymous visitor and its events). Exactly one of the two.The same rules as deleting by id apply. Requires the contacts:erase scope.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toDeleteRequestInformation() {
        return toDeleteRequestInformation(null);
    }
    /**
     * Erase by an identifier other than the contact id (GDPR Art. 17): by `email`(also anonymizes delivery records to an address that never had a contact) orby `visitorId` (an anonymous visitor and its events). Exactly one of the two.The same rules as deleting by id apply. Requires the contacts:erase scope.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toDeleteRequestInformation(@jakarta.annotation.Nullable final java.util.function.Consumer<DeleteRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = new RequestInformation(HttpMethod.DELETE, urlTemplate, pathParameters);
        requestInfo.configure(requestConfiguration, DeleteRequestConfiguration::new, x -> x.queryParameters);
        requestInfo.headers.tryAdd("Accept", "application/problem+json");
        return requestInfo;
    }
    /**
     * Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
     * @param rawUrl The raw URL to use for the request builder.
     * @return a {@link EraseRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public EraseRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new EraseRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Erase by an identifier other than the contact id (GDPR Art. 17): by `email`(also anonymizes delivery records to an address that never had a contact) orby `visitorId` (an anonymous visitor and its events). Exactly one of the two.The same rules as deleting by id apply. Requires the contacts:erase scope.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class DeleteQueryParameters implements QueryParameters {
        /**
         * The email address to erase
         */
        @jakarta.annotation.Nullable
        public String email;
        /**
         * The anonymous visitor id to erase
         */
        @jakarta.annotation.Nullable
        public String visitorId;
        /**
         * Extracts the query parameters into a map for the URI template parsing.
         * @return a {@link Map<String, Object>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, Object> toQueryParameters() {
            final Map<String, Object> allQueryParams = new HashMap();
            allQueryParams.put("email", email);
            allQueryParams.put("visitorId", visitorId);
            return allQueryParams;
        }
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class DeleteRequestConfiguration extends BaseRequestConfiguration {
        /**
         * Request query parameters
         */
        @jakarta.annotation.Nullable
        public DeleteQueryParameters queryParameters = new DeleteQueryParameters();
    }
}
