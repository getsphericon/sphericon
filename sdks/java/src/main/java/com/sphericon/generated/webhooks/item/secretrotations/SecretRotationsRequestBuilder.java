package com.sphericon.generated.webhooks.item.secretrotations;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.ProblemDetails;
import com.sphericon.generated.models.WebhookSecretRotation;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /webhooks/{webhookId}/secret-rotations
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SecretRotationsRequestBuilder extends BaseRequestBuilder {
    /**
     * Instantiates a new {@link SecretRotationsRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public SecretRotationsRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/webhooks/{webhookId}/secret-rotations", pathParameters);
    }
    /**
     * Instantiates a new {@link SecretRotationsRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public SecretRotationsRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/webhooks/{webhookId}/secret-rotations", rawUrl);
    }
    /**
     * Replace the endpoint&apos;s signing secret. The new secret signs at once and is shown once in the answer; the previous one signs beside it for 24 hours, the two signatures in one `webhook-signature` header, so a receiver verifies with either while it is redeployed. A rotation during an overlap is refused with 409, whose body names when that rotation started and until when its previous secret signs. Needs a person: hidden from MCP. Needs the webhooks:regenerate scope.
     * @return a {@link WebhookSecretRotation}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public WebhookSecretRotation post() {
        return post(null);
    }
    /**
     * Replace the endpoint&apos;s signing secret. The new secret signs at once and is shown once in the answer; the previous one signs beside it for 24 hours, the two signatures in one `webhook-signature` header, so a receiver verifies with either while it is redeployed. A rotation during an overlap is refused with 409, whose body names when that rotation started and until when its previous secret signs. Needs a person: hidden from MCP. Needs the webhooks:regenerate scope.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link WebhookSecretRotation}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public WebhookSecretRotation post(@jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = toPostRequestInformation(requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, WebhookSecretRotation::createFromDiscriminatorValue);
    }
    /**
     * Replace the endpoint&apos;s signing secret. The new secret signs at once and is shown once in the answer; the previous one signs beside it for 24 hours, the two signatures in one `webhook-signature` header, so a receiver verifies with either while it is redeployed. A rotation during an overlap is refused with 409, whose body names when that rotation started and until when its previous secret signs. Needs a person: hidden from MCP. Needs the webhooks:regenerate scope.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation() {
        return toPostRequestInformation(null);
    }
    /**
     * Replace the endpoint&apos;s signing secret. The new secret signs at once and is shown once in the answer; the previous one signs beside it for 24 hours, the two signatures in one `webhook-signature` header, so a receiver verifies with either while it is redeployed. A rotation during an overlap is refused with 409, whose body names when that rotation started and until when its previous secret signs. Needs a person: hidden from MCP. Needs the webhooks:regenerate scope.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = new RequestInformation(HttpMethod.POST, urlTemplate, pathParameters);
        requestInfo.configure(requestConfiguration, PostRequestConfiguration::new);
        requestInfo.headers.tryAdd("Accept", "application/json");
        return requestInfo;
    }
    /**
     * Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
     * @param rawUrl The raw URL to use for the request builder.
     * @return a {@link SecretRotationsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public SecretRotationsRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new SecretRotationsRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class PostRequestConfiguration extends BaseRequestConfiguration {
    }
}
