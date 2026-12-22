package com.sphericon.generated.workspace.controlgroupreport;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.ControlGroupReport;
import com.sphericon.generated.models.ProblemDetails;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /workspace/control-group-report
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ControlGroupReportRequestBuilder extends BaseRequestBuilder {
    /**
     * Instantiates a new {@link ControlGroupReportRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public ControlGroupReportRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/workspace/control-group-report", pathParameters);
    }
    /**
     * Instantiates a new {@link ControlGroupReportRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public ControlGroupReportRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/workspace/control-group-report", rawUrl);
    }
    /**
     * Read the Control group report (ADR 0163): per period, the Contacts held back from everymarketing message and the rest, their net revenue per Contact, the share of them that orderedand their Orders per Contact, with each difference (the rest&apos;s minus the Control group&apos;s) andits 95% confidence interval. Use it, not credited revenue, to tell what the marketing adds: acredited Order may have come anyway. Empty while the Control group was never on; only a personturns it on, resets it or changes its share, in the console.
     * @return a {@link ControlGroupReport}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public ControlGroupReport get() {
        return get(null);
    }
    /**
     * Read the Control group report (ADR 0163): per period, the Contacts held back from everymarketing message and the rest, their net revenue per Contact, the share of them that orderedand their Orders per Contact, with each difference (the rest&apos;s minus the Control group&apos;s) andits 95% confidence interval. Use it, not credited revenue, to tell what the marketing adds: acredited Order may have come anyway. Empty while the Control group was never on; only a personturns it on, resets it or changes its share, in the console.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link ControlGroupReport}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public ControlGroupReport get(@jakarta.annotation.Nullable final java.util.function.Consumer<GetRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = toGetRequestInformation(requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, ControlGroupReport::createFromDiscriminatorValue);
    }
    /**
     * Read the Control group report (ADR 0163): per period, the Contacts held back from everymarketing message and the rest, their net revenue per Contact, the share of them that orderedand their Orders per Contact, with each difference (the rest&apos;s minus the Control group&apos;s) andits 95% confidence interval. Use it, not credited revenue, to tell what the marketing adds: acredited Order may have come anyway. Empty while the Control group was never on; only a personturns it on, resets it or changes its share, in the console.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toGetRequestInformation() {
        return toGetRequestInformation(null);
    }
    /**
     * Read the Control group report (ADR 0163): per period, the Contacts held back from everymarketing message and the rest, their net revenue per Contact, the share of them that orderedand their Orders per Contact, with each difference (the rest&apos;s minus the Control group&apos;s) andits 95% confidence interval. Use it, not credited revenue, to tell what the marketing adds: acredited Order may have come anyway. Empty while the Control group was never on; only a personturns it on, resets it or changes its share, in the console.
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
     * @return a {@link ControlGroupReportRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public ControlGroupReportRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new ControlGroupReportRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class GetRequestConfiguration extends BaseRequestConfiguration {
    }
}
