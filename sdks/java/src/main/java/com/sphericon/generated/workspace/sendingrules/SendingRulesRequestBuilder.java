package com.sphericon.generated.workspace.sendingrules;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.ProblemDetails;
import com.sphericon.generated.models.SendingRules;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /workspace/sending-rules
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SendingRulesRequestBuilder extends BaseRequestBuilder {
    /**
     * Instantiates a new {@link SendingRulesRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public SendingRulesRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/workspace/sending-rules", pathParameters);
    }
    /**
     * Instantiates a new {@link SendingRulesRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public SendingRulesRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/workspace/sending-rules", rawUrl);
    }
    /**
     * Read the Workspace&apos;s sending rules (ADR 0134, ADR 0137), to explain a marketing message thatwaits or is skipped: a Frequency cap limits the marketing messages one Destination receives perperiod, and a Sending window the hours a marketing text goes out in the recipient&apos;s local time.Read-only: only a person changes them, in the console&apos;s Workspace settings.
     * @return a {@link SendingRules}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public SendingRules get() {
        return get(null);
    }
    /**
     * Read the Workspace&apos;s sending rules (ADR 0134, ADR 0137), to explain a marketing message thatwaits or is skipped: a Frequency cap limits the marketing messages one Destination receives perperiod, and a Sending window the hours a marketing text goes out in the recipient&apos;s local time.Read-only: only a person changes them, in the console&apos;s Workspace settings.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link SendingRules}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public SendingRules get(@jakarta.annotation.Nullable final java.util.function.Consumer<GetRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = toGetRequestInformation(requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, SendingRules::createFromDiscriminatorValue);
    }
    /**
     * Read the Workspace&apos;s sending rules (ADR 0134, ADR 0137), to explain a marketing message thatwaits or is skipped: a Frequency cap limits the marketing messages one Destination receives perperiod, and a Sending window the hours a marketing text goes out in the recipient&apos;s local time.Read-only: only a person changes them, in the console&apos;s Workspace settings.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toGetRequestInformation() {
        return toGetRequestInformation(null);
    }
    /**
     * Read the Workspace&apos;s sending rules (ADR 0134, ADR 0137), to explain a marketing message thatwaits or is skipped: a Frequency cap limits the marketing messages one Destination receives perperiod, and a Sending window the hours a marketing text goes out in the recipient&apos;s local time.Read-only: only a person changes them, in the console&apos;s Workspace settings.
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
     * @return a {@link SendingRulesRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public SendingRulesRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new SendingRulesRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class GetRequestConfiguration extends BaseRequestConfiguration {
    }
}
