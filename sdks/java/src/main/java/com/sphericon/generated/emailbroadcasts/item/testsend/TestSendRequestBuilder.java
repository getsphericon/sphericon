package com.sphericon.generated.emailbroadcasts.item.testsend;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.ProblemDetails;
import com.sphericon.generated.models.TestSendEmailBroadcastInput;
import com.sphericon.generated.models.TestSendEmailBroadcastResult;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /email-broadcasts/{broadcastId}/test-send
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class TestSendRequestBuilder extends BaseRequestBuilder {
    /**
     * Instantiates a new {@link TestSendRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public TestSendRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/email-broadcasts/{broadcastId}/test-send", pathParameters);
    }
    /**
     * Instantiates a new {@link TestSendRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public TestSendRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/email-broadcasts/{broadcastId}/test-send", rawUrl);
    }
    /**
     * Send a rendered preview of an email broadcast with sample merge data to the address given, through the broadcast&apos;s Integration. Never sends to the audience, and leaves no message and no figure. It is the mail a send of the broadcast makes, with the unsubscribe footer, the wrapped links and the open pixel inert (ADR 0256), and answers the From address the preview went out from, the `sender` that made it and whether a Test inbox captured it. Through an Agent connection without mcp:send, only to the email address of the User the Agent connection acts for: another address is refused with 400 (ADR 0132).
     * @param body Request body for the Test send of an email broadcast
     * @return a {@link TestSendEmailBroadcastResult}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public TestSendEmailBroadcastResult post(@jakarta.annotation.Nonnull final TestSendEmailBroadcastInput body) {
        return post(body, null);
    }
    /**
     * Send a rendered preview of an email broadcast with sample merge data to the address given, through the broadcast&apos;s Integration. Never sends to the audience, and leaves no message and no figure. It is the mail a send of the broadcast makes, with the unsubscribe footer, the wrapped links and the open pixel inert (ADR 0256), and answers the From address the preview went out from, the `sender` that made it and whether a Test inbox captured it. Through an Agent connection without mcp:send, only to the email address of the User the Agent connection acts for: another address is refused with 400 (ADR 0132).
     * @param body Request body for the Test send of an email broadcast
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link TestSendEmailBroadcastResult}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public TestSendEmailBroadcastResult post(@jakarta.annotation.Nonnull final TestSendEmailBroadcastInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = toPostRequestInformation(body, requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, TestSendEmailBroadcastResult::createFromDiscriminatorValue);
    }
    /**
     * Send a rendered preview of an email broadcast with sample merge data to the address given, through the broadcast&apos;s Integration. Never sends to the audience, and leaves no message and no figure. It is the mail a send of the broadcast makes, with the unsubscribe footer, the wrapped links and the open pixel inert (ADR 0256), and answers the From address the preview went out from, the `sender` that made it and whether a Test inbox captured it. Through an Agent connection without mcp:send, only to the email address of the User the Agent connection acts for: another address is refused with 400 (ADR 0132).
     * @param body Request body for the Test send of an email broadcast
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final TestSendEmailBroadcastInput body) {
        return toPostRequestInformation(body, null);
    }
    /**
     * Send a rendered preview of an email broadcast with sample merge data to the address given, through the broadcast&apos;s Integration. Never sends to the audience, and leaves no message and no figure. It is the mail a send of the broadcast makes, with the unsubscribe footer, the wrapped links and the open pixel inert (ADR 0256), and answers the From address the preview went out from, the `sender` that made it and whether a Test inbox captured it. Through an Agent connection without mcp:send, only to the email address of the User the Agent connection acts for: another address is refused with 400 (ADR 0132).
     * @param body Request body for the Test send of an email broadcast
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final TestSendEmailBroadcastInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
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
