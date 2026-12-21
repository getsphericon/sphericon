package com.sphericon.generated.telegrambroadcasts.item.report;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.BroadcastReport;
import com.sphericon.generated.models.ProblemDetails;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /telegram-broadcasts/{broadcastId}/report
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ReportRequestBuilder extends BaseRequestBuilder {
    /**
     * Instantiates a new {@link ReportRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public ReportRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/telegram-broadcasts/{broadcastId}/report", pathParameters);
    }
    /**
     * Instantiates a new {@link ReportRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public ReportRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/telegram-broadcasts/{broadcastId}/report", rawUrl);
    }
    /**
     * Read the delivery report: sent, skipped, failed, opened and clicked counts, the orders and revenue credited to the broadcast and its Revenue per recipient
     * @return a {@link BroadcastReport}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public BroadcastReport get() {
        return get(null);
    }
    /**
     * Read the delivery report: sent, skipped, failed, opened and clicked counts, the orders and revenue credited to the broadcast and its Revenue per recipient
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link BroadcastReport}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public BroadcastReport get(@jakarta.annotation.Nullable final java.util.function.Consumer<GetRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = toGetRequestInformation(requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, BroadcastReport::createFromDiscriminatorValue);
    }
    /**
     * Read the delivery report: sent, skipped, failed, opened and clicked counts, the orders and revenue credited to the broadcast and its Revenue per recipient
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toGetRequestInformation() {
        return toGetRequestInformation(null);
    }
    /**
     * Read the delivery report: sent, skipped, failed, opened and clicked counts, the orders and revenue credited to the broadcast and its Revenue per recipient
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
     * @return a {@link ReportRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public ReportRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new ReportRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class GetRequestConfiguration extends BaseRequestConfiguration {
    }
}
