package com.sphericon.generated.enrollments;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.RequestAdapter;
import com.sphericon.generated.enrollments.item.WithEnrollmentItemRequestBuilder;
import java.util.HashMap;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /enrollments
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EnrollmentsRequestBuilder extends BaseRequestBuilder {
    /**
     * Gets an item from the com.sphericon.generated.enrollments.item collection
     * @param enrollmentId The id of the Enrollment to read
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
        super(requestAdapter, "{+baseurl}/enrollments", pathParameters);
    }
    /**
     * Instantiates a new {@link EnrollmentsRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public EnrollmentsRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/enrollments", rawUrl);
    }
}
