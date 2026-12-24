package com.sphericon.generated.privacyerasures;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.PrivacyErasureInput;
import com.sphericon.generated.models.ProblemDetails;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /privacy-erasures
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class PrivacyErasuresRequestBuilder extends BaseRequestBuilder {
    /**
     * Instantiates a new {@link PrivacyErasuresRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public PrivacyErasuresRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/privacy-erasures", pathParameters);
    }
    /**
     * Instantiates a new {@link PrivacyErasuresRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public PrivacyErasuresRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/privacy-erasures", rawUrl);
    }
    /**
     * Erase by email address or phone number (GDPR Art. 17, a Privacy request): the same Erasure as deleting thecontact that holds it. It needs no contact: what else carries the address or number is removed oranonymized, and it succeeds also when nothing holds it. The address travels in the body (ADR 0222). Requires the contacts:erase scope.
     * @param body The person a Privacy request erases. The address travels in the body: no address is ever put in a URL (ADR 0222, ADR 0330).
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    public void post(@jakarta.annotation.Nonnull final PrivacyErasureInput body) {
        post(body, null);
    }
    /**
     * Erase by email address or phone number (GDPR Art. 17, a Privacy request): the same Erasure as deleting thecontact that holds it. It needs no contact: what else carries the address or number is removed oranonymized, and it succeeds also when nothing holds it. The address travels in the body (ADR 0222). Requires the contacts:erase scope.
     * @param body The person a Privacy request erases. The address travels in the body: no address is ever put in a URL (ADR 0222, ADR 0330).
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    public void post(@jakarta.annotation.Nonnull final PrivacyErasureInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = toPostRequestInformation(body, requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        this.requestAdapter.sendPrimitive(requestInfo, errorMapping, Void.class);
    }
    /**
     * Erase by email address or phone number (GDPR Art. 17, a Privacy request): the same Erasure as deleting thecontact that holds it. It needs no contact: what else carries the address or number is removed oranonymized, and it succeeds also when nothing holds it. The address travels in the body (ADR 0222). Requires the contacts:erase scope.
     * @param body The person a Privacy request erases. The address travels in the body: no address is ever put in a URL (ADR 0222, ADR 0330).
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final PrivacyErasureInput body) {
        return toPostRequestInformation(body, null);
    }
    /**
     * Erase by email address or phone number (GDPR Art. 17, a Privacy request): the same Erasure as deleting thecontact that holds it. It needs no contact: what else carries the address or number is removed oranonymized, and it succeeds also when nothing holds it. The address travels in the body (ADR 0222). Requires the contacts:erase scope.
     * @param body The person a Privacy request erases. The address travels in the body: no address is ever put in a URL (ADR 0222, ADR 0330).
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final PrivacyErasureInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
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
     * @return a {@link PrivacyErasuresRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public PrivacyErasuresRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new PrivacyErasuresRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class PostRequestConfiguration extends BaseRequestConfiguration {
    }
}
