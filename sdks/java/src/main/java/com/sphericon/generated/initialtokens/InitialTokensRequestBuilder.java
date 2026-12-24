package com.sphericon.generated.initialtokens;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.CreateApiTokenInput;
import com.sphericon.generated.models.CreateApiTokenResponse;
import com.sphericon.generated.models.ProblemDetails;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /initial-tokens
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class InitialTokensRequestBuilder extends BaseRequestBuilder {
    /**
     * Instantiates a new {@link InitialTokensRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public InitialTokensRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/initial-tokens", pathParameters);
    }
    /**
     * Instantiates a new {@link InitialTokensRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public InitialTokensRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/initial-tokens", rawUrl);
    }
    /**
     * Create the first API token of a Workspace from the Instance&apos;s bootstrap token, without any other credential. The bootstrap token works once: after the call that mints, every call that presents it is refused with 409 `bootstrap_token_spent`, also once the minted token is revoked, and further tokens are created by an Owner or Admin in the console. A refused input does not spend it. It takes no `Idempotency-Key`: keys are kept per API token, and this call is made with none
     * @param body The request body
     * @return a {@link CreateApiTokenResponse}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public CreateApiTokenResponse post(@jakarta.annotation.Nonnull final CreateApiTokenInput body) {
        return post(body, null);
    }
    /**
     * Create the first API token of a Workspace from the Instance&apos;s bootstrap token, without any other credential. The bootstrap token works once: after the call that mints, every call that presents it is refused with 409 `bootstrap_token_spent`, also once the minted token is revoked, and further tokens are created by an Owner or Admin in the console. A refused input does not spend it. It takes no `Idempotency-Key`: keys are kept per API token, and this call is made with none
     * @param body The request body
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link CreateApiTokenResponse}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public CreateApiTokenResponse post(@jakarta.annotation.Nonnull final CreateApiTokenInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = toPostRequestInformation(body, requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, CreateApiTokenResponse::createFromDiscriminatorValue);
    }
    /**
     * Create the first API token of a Workspace from the Instance&apos;s bootstrap token, without any other credential. The bootstrap token works once: after the call that mints, every call that presents it is refused with 409 `bootstrap_token_spent`, also once the minted token is revoked, and further tokens are created by an Owner or Admin in the console. A refused input does not spend it. It takes no `Idempotency-Key`: keys are kept per API token, and this call is made with none
     * @param body The request body
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final CreateApiTokenInput body) {
        return toPostRequestInformation(body, null);
    }
    /**
     * Create the first API token of a Workspace from the Instance&apos;s bootstrap token, without any other credential. The bootstrap token works once: after the call that mints, every call that presents it is refused with 409 `bootstrap_token_spent`, also once the minted token is revoked, and further tokens are created by an Owner or Admin in the console. A refused input does not spend it. It takes no `Idempotency-Key`: keys are kept per API token, and this call is made with none
     * @param body The request body
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final CreateApiTokenInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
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
     * @return a {@link InitialTokensRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public InitialTokensRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new InitialTokensRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class PostRequestConfiguration extends BaseRequestConfiguration {
    }
}
