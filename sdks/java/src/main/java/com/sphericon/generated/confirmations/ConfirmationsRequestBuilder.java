package com.sphericon.generated.confirmations;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.ConfirmationResource;
import com.sphericon.generated.models.CreateConfirmationInput;
import com.sphericon.generated.models.ProblemDetails;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /confirmations
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ConfirmationsRequestBuilder extends BaseRequestBuilder {
    /**
     * Instantiates a new {@link ConfirmationsRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public ConfirmationsRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/confirmations", pathParameters);
    }
    /**
     * Instantiates a new {@link ConfirmationsRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public ConfirmationsRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/confirmations", rawUrl);
    }
    /**
     * Record consent an email address or a phone number gave outside sphericon (a form of your own,a verification service), as an `imported` confirmation with its evidence: the wording shown,where it was collected and the brand. The evidence is kept in the immutable`marketing.confirmed` or `sms.confirmed` event. A destination already confirmed keeps itsconfirmation unless the new one is stronger, so the answer is the confirmation that stands.It does not lift an opt-out: only the person can, by a confirmation link or by texting START.Consent given before the destination last withdrew it changes nothing and is refused with aconflict.
     * @param body Request body for recording consent collected outside sphericon
     * @return a {@link ConfirmationResource}
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public ConfirmationResource post(@jakarta.annotation.Nonnull final CreateConfirmationInput body) {
        return post(body, null);
    }
    /**
     * Record consent an email address or a phone number gave outside sphericon (a form of your own,a verification service), as an `imported` confirmation with its evidence: the wording shown,where it was collected and the brand. The evidence is kept in the immutable`marketing.confirmed` or `sms.confirmed` event. A destination already confirmed keeps itsconfirmation unless the new one is stronger, so the answer is the confirmation that stands.It does not lift an opt-out: only the person can, by a confirmation link or by texting START.Consent given before the destination last withdrew it changes nothing and is refused with aconflict.
     * @param body Request body for recording consent collected outside sphericon
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link ConfirmationResource}
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public ConfirmationResource post(@jakarta.annotation.Nonnull final CreateConfirmationInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = toPostRequestInformation(body, requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, ConfirmationResource::createFromDiscriminatorValue);
    }
    /**
     * Record consent an email address or a phone number gave outside sphericon (a form of your own,a verification service), as an `imported` confirmation with its evidence: the wording shown,where it was collected and the brand. The evidence is kept in the immutable`marketing.confirmed` or `sms.confirmed` event. A destination already confirmed keeps itsconfirmation unless the new one is stronger, so the answer is the confirmation that stands.It does not lift an opt-out: only the person can, by a confirmation link or by texting START.Consent given before the destination last withdrew it changes nothing and is refused with aconflict.
     * @param body Request body for recording consent collected outside sphericon
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final CreateConfirmationInput body) {
        return toPostRequestInformation(body, null);
    }
    /**
     * Record consent an email address or a phone number gave outside sphericon (a form of your own,a verification service), as an `imported` confirmation with its evidence: the wording shown,where it was collected and the brand. The evidence is kept in the immutable`marketing.confirmed` or `sms.confirmed` event. A destination already confirmed keeps itsconfirmation unless the new one is stronger, so the answer is the confirmation that stands.It does not lift an opt-out: only the person can, by a confirmation link or by texting START.Consent given before the destination last withdrew it changes nothing and is refused with aconflict.
     * @param body Request body for recording consent collected outside sphericon
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final CreateConfirmationInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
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
     * @return a {@link ConfirmationsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public ConfirmationsRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new ConfirmationsRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class PostRequestConfiguration extends BaseRequestConfiguration {
    }
}
