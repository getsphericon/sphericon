package com.sphericon.generated.automations.item.enrollments;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.QueryParameters;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.automations.item.enrollments.item.WithEnrollmentItemRequestBuilder;
import com.sphericon.generated.models.EnrollmentStatus;
import com.sphericon.generated.models.ProblemDetails;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /automations/{automation-id}/enrollments
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EnrollmentsRequestBuilder extends BaseRequestBuilder {
    /**
     * Gets an item from the com.sphericon.generated.automations.item.enrollments.item collection
     * @param enrollmentId Unique identifier of the item
     * @return a {@link WithEnrollmentItemRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public WithEnrollmentItemRequestBuilder byEnrollmentId(@jakarta.annotation.Nonnull final String enrollmentId) {
        Objects.requireNonNull(enrollmentId);
        final HashMap<String, Object> urlTplParams = new HashMap<String, Object>(this.pathParameters);
        urlTplParams.put("enrollmentId", enrollmentId);
        return new WithEnrollmentItemRequestBuilder(urlTplParams, requestAdapter);
    }
    /**
     * Instantiates a new {@link EnrollmentsRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public EnrollmentsRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/automations/{automation%2Did}/enrollments{?page,pageSize,status}", pathParameters);
    }
    /**
     * Instantiates a new {@link EnrollmentsRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public EnrollmentsRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/automations/{automation%2Did}/enrollments{?page,pageSize,status}", rawUrl);
    }
    /**
     * List an Automation&apos;s Enrollments, newest first. Needs the enrollments:read scope.
     * @return a {@link EnrollmentsGetResponse}
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public EnrollmentsGetResponse get() {
        return get(null);
    }
    /**
     * List an Automation&apos;s Enrollments, newest first. Needs the enrollments:read scope.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link EnrollmentsGetResponse}
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public EnrollmentsGetResponse get(@jakarta.annotation.Nullable final java.util.function.Consumer<GetRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = toGetRequestInformation(requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, EnrollmentsGetResponse::createFromDiscriminatorValue);
    }
    /**
     * List an Automation&apos;s Enrollments, newest first. Needs the enrollments:read scope.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toGetRequestInformation() {
        return toGetRequestInformation(null);
    }
    /**
     * List an Automation&apos;s Enrollments, newest first. Needs the enrollments:read scope.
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
     * @return a {@link EnrollmentsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public EnrollmentsRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new EnrollmentsRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * List an Automation&apos;s Enrollments, newest first. Needs the enrollments:read scope.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class GetQueryParameters implements QueryParameters {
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
         * Only Enrollments in this status
         */
        @jakarta.annotation.Nullable
        public EnrollmentStatus status;
        /**
         * Extracts the query parameters into a map for the URI template parsing.
         * @return a {@link Map<String, Object>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, Object> toQueryParameters() {
            final Map<String, Object> allQueryParams = new HashMap();
            allQueryParams.put("status", status);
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
