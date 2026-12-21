package com.sphericon.generated.broadcasts.item.review;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.BroadcastReview;
import com.sphericon.generated.models.ProblemDetails;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /broadcasts/{broadcastId}/review
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ReviewRequestBuilder extends BaseRequestBuilder {
    /**
     * Instantiates a new {@link ReviewRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public ReviewRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/broadcasts/{broadcastId}/review", pathParameters);
    }
    /**
     * Instantiates a new {@link ReviewRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public ReviewRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/broadcasts/{broadcastId}/review", rawUrl);
    }
    /**
     * Read what scheduling the broadcast would approve (ADR 0132, ADR 0272): every author of a change to it since it was last scheduled or sent, the revision that was read on, the `recipients` it would take now (absent while no audience is chosen) and every reason Schedule would refuse it in `refusals`, each with the code Schedule refuses with and the field at fault. A broadcast that cannot be sent is still answered with 200; only an unknown broadcast is a 404. Schedule and Send keep all their own checks. Not send-class: over MCP no mcp:send.
     * @return a {@link BroadcastReview}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public BroadcastReview get() {
        return get(null);
    }
    /**
     * Read what scheduling the broadcast would approve (ADR 0132, ADR 0272): every author of a change to it since it was last scheduled or sent, the revision that was read on, the `recipients` it would take now (absent while no audience is chosen) and every reason Schedule would refuse it in `refusals`, each with the code Schedule refuses with and the field at fault. A broadcast that cannot be sent is still answered with 200; only an unknown broadcast is a 404. Schedule and Send keep all their own checks. Not send-class: over MCP no mcp:send.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link BroadcastReview}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public BroadcastReview get(@jakarta.annotation.Nullable final java.util.function.Consumer<GetRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = toGetRequestInformation(requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, BroadcastReview::createFromDiscriminatorValue);
    }
    /**
     * Read what scheduling the broadcast would approve (ADR 0132, ADR 0272): every author of a change to it since it was last scheduled or sent, the revision that was read on, the `recipients` it would take now (absent while no audience is chosen) and every reason Schedule would refuse it in `refusals`, each with the code Schedule refuses with and the field at fault. A broadcast that cannot be sent is still answered with 200; only an unknown broadcast is a 404. Schedule and Send keep all their own checks. Not send-class: over MCP no mcp:send.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toGetRequestInformation() {
        return toGetRequestInformation(null);
    }
    /**
     * Read what scheduling the broadcast would approve (ADR 0132, ADR 0272): every author of a change to it since it was last scheduled or sent, the revision that was read on, the `recipients` it would take now (absent while no audience is chosen) and every reason Schedule would refuse it in `refusals`, each with the code Schedule refuses with and the field at fault. A broadcast that cannot be sent is still answered with 200; only an unknown broadcast is a 404. Schedule and Send keep all their own checks. Not send-class: over MCP no mcp:send.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toGetRequestInformation(@jakarta.annotation.Nullable final java.util.function.Consumer<GetRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = new RequestInformation(HttpMethod.GET, urlTemplate, pathParameters);
        requestInfo.configure(requestConfiguration, GetRequestConfiguration::new);
        requestInfo.headers.tryAdd("Accept", "application/json");
        return requestInfo;
    }
    /**
     * Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
     * @param rawUrl The raw URL to use for the request builder.
     * @return a {@link ReviewRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public ReviewRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new ReviewRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class GetRequestConfiguration extends BaseRequestConfiguration {
    }
}
