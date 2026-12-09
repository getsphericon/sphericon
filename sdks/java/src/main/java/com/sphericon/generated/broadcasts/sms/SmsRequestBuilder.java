package com.sphericon.generated.broadcasts.sms;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.broadcasts.sms.item.SmsItemRequestBuilder;
import com.sphericon.generated.models.CreateSmsBroadcastInput;
import com.sphericon.generated.models.ProblemDetails;
import com.sphericon.generated.models.SmsBroadcastResource;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /broadcasts/sms
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SmsRequestBuilder extends BaseRequestBuilder {
    /**
     * Gets an item from the com.sphericon.generated.broadcasts.sms.item collection
     * @param id Unique identifier of the item
     * @return a {@link SmsItemRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public SmsItemRequestBuilder byId(@jakarta.annotation.Nonnull final String id) {
        Objects.requireNonNull(id);
        final HashMap<String, Object> urlTplParams = new HashMap<String, Object>(this.pathParameters);
        urlTplParams.put("id", id);
        return new SmsItemRequestBuilder(urlTplParams, requestAdapter);
    }
    /**
     * Instantiates a new {@link SmsRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public SmsRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/broadcasts/sms", pathParameters);
    }
    /**
     * Instantiates a new {@link SmsRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public SmsRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/broadcasts/sms", rawUrl);
    }
    /**
     * Create a draft SMS broadcast, which sends on SMS from then on
     * @param body Request body for creating an SMS broadcast: an omitted field takes its default. A Workspace with no SMS integration is refused with 422.
     * @return a {@link SmsBroadcastResource}
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public SmsBroadcastResource post(@jakarta.annotation.Nonnull final CreateSmsBroadcastInput body) {
        return post(body, null);
    }
    /**
     * Create a draft SMS broadcast, which sends on SMS from then on
     * @param body Request body for creating an SMS broadcast: an omitted field takes its default. A Workspace with no SMS integration is refused with 422.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link SmsBroadcastResource}
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public SmsBroadcastResource post(@jakarta.annotation.Nonnull final CreateSmsBroadcastInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = toPostRequestInformation(body, requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, SmsBroadcastResource::createFromDiscriminatorValue);
    }
    /**
     * Create a draft SMS broadcast, which sends on SMS from then on
     * @param body Request body for creating an SMS broadcast: an omitted field takes its default. A Workspace with no SMS integration is refused with 422.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final CreateSmsBroadcastInput body) {
        return toPostRequestInformation(body, null);
    }
    /**
     * Create a draft SMS broadcast, which sends on SMS from then on
     * @param body Request body for creating an SMS broadcast: an omitted field takes its default. A Workspace with no SMS integration is refused with 422.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final CreateSmsBroadcastInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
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
     * @return a {@link SmsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public SmsRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new SmsRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class PostRequestConfiguration extends BaseRequestConfiguration {
    }
}
