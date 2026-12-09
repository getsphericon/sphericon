package com.sphericon.generated.broadcasts.sms.item.testsend;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.ProblemDetails;
import com.sphericon.generated.models.TestSendSmsBroadcastInput;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /broadcasts/sms/{id}/test-send
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class TestSendRequestBuilder extends BaseRequestBuilder {
    /**
     * Instantiates a new {@link TestSendRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public TestSendRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/broadcasts/sms/{id}/test-send", pathParameters);
    }
    /**
     * Instantiates a new {@link TestSendRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public TestSendRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/broadcasts/sms/{id}/test-send", rawUrl);
    }
    /**
     * Send the rendered text of an SMS broadcast with sample merge data to the phone number given, through the broadcast&apos;s Integration. Never sends to the audience, and leaves no message and no figure. Through an Agent connection without mcp:send it is refused with 422: such an Agent connection sends a Test send only to the email address of the User it acts for, never to a phone (ADR 0132).
     * @param body Request body for the Test send of an SMS broadcast
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    public void post(@jakarta.annotation.Nonnull final TestSendSmsBroadcastInput body) {
        post(body, null);
    }
    /**
     * Send the rendered text of an SMS broadcast with sample merge data to the phone number given, through the broadcast&apos;s Integration. Never sends to the audience, and leaves no message and no figure. Through an Agent connection without mcp:send it is refused with 422: such an Agent connection sends a Test send only to the email address of the User it acts for, never to a phone (ADR 0132).
     * @param body Request body for the Test send of an SMS broadcast
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    public void post(@jakarta.annotation.Nonnull final TestSendSmsBroadcastInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = toPostRequestInformation(body, requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        this.requestAdapter.sendPrimitive(requestInfo, errorMapping, Void.class);
    }
    /**
     * Send the rendered text of an SMS broadcast with sample merge data to the phone number given, through the broadcast&apos;s Integration. Never sends to the audience, and leaves no message and no figure. Through an Agent connection without mcp:send it is refused with 422: such an Agent connection sends a Test send only to the email address of the User it acts for, never to a phone (ADR 0132).
     * @param body Request body for the Test send of an SMS broadcast
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final TestSendSmsBroadcastInput body) {
        return toPostRequestInformation(body, null);
    }
    /**
     * Send the rendered text of an SMS broadcast with sample merge data to the phone number given, through the broadcast&apos;s Integration. Never sends to the audience, and leaves no message and no figure. Through an Agent connection without mcp:send it is refused with 422: such an Agent connection sends a Test send only to the email address of the User it acts for, never to a phone (ADR 0132).
     * @param body Request body for the Test send of an SMS broadcast
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final TestSendSmsBroadcastInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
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
     * @return a {@link TestSendRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public TestSendRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new TestSendRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class PostRequestConfiguration extends BaseRequestConfiguration {
    }
}
