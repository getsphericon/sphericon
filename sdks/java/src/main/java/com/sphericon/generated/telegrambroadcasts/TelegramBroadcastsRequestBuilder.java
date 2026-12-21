package com.sphericon.generated.telegrambroadcasts;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.CreateTelegramBroadcastInput;
import com.sphericon.generated.models.ProblemDetails;
import com.sphericon.generated.models.TelegramBroadcastResource;
import com.sphericon.generated.telegrambroadcasts.item.WithBroadcastItemRequestBuilder;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /telegram-broadcasts
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class TelegramBroadcastsRequestBuilder extends BaseRequestBuilder {
    /**
     * Gets an item from the com.sphericon.generated.telegramBroadcasts.item collection
     * @param broadcastId Unique identifier
     * @return a {@link WithBroadcastItemRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public WithBroadcastItemRequestBuilder byBroadcastId(@jakarta.annotation.Nonnull final String broadcastId) {
        Objects.requireNonNull(broadcastId);
        final HashMap<String, Object> urlTplParams = new HashMap<String, Object>(this.pathParameters);
        urlTplParams.put("broadcastId", broadcastId);
        return new WithBroadcastItemRequestBuilder(urlTplParams, requestAdapter);
    }
    /**
     * Instantiates a new {@link TelegramBroadcastsRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public TelegramBroadcastsRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/telegram-broadcasts", pathParameters);
    }
    /**
     * Instantiates a new {@link TelegramBroadcastsRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public TelegramBroadcastsRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/telegram-broadcasts", rawUrl);
    }
    /**
     * Create a draft Telegram broadcast
     * @param body Request body for creating a Telegram broadcast: an omitted field takes its default
     * @return a {@link TelegramBroadcastResource}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public TelegramBroadcastResource post(@jakarta.annotation.Nonnull final CreateTelegramBroadcastInput body) {
        return post(body, null);
    }
    /**
     * Create a draft Telegram broadcast
     * @param body Request body for creating a Telegram broadcast: an omitted field takes its default
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link TelegramBroadcastResource}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public TelegramBroadcastResource post(@jakarta.annotation.Nonnull final CreateTelegramBroadcastInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = toPostRequestInformation(body, requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, TelegramBroadcastResource::createFromDiscriminatorValue);
    }
    /**
     * Create a draft Telegram broadcast
     * @param body Request body for creating a Telegram broadcast: an omitted field takes its default
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final CreateTelegramBroadcastInput body) {
        return toPostRequestInformation(body, null);
    }
    /**
     * Create a draft Telegram broadcast
     * @param body Request body for creating a Telegram broadcast: an omitted field takes its default
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final CreateTelegramBroadcastInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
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
     * @return a {@link TelegramBroadcastsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public TelegramBroadcastsRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new TelegramBroadcastsRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class PostRequestConfiguration extends BaseRequestConfiguration {
    }
}
