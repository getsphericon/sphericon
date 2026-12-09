package com.sphericon.generated.workspace;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.ProblemDetails;
import com.sphericon.generated.models.WorkspaceResource;
import com.sphericon.generated.workspace.controlgroupreport.ControlGroupReportRequestBuilder;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /workspace
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class WorkspaceRequestBuilder extends BaseRequestBuilder {
    /**
     * The controlGroupReport property
     * @return a {@link ControlGroupReportRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public ControlGroupReportRequestBuilder controlGroupReport() {
        return new ControlGroupReportRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * Instantiates a new {@link WorkspaceRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public WorkspaceRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/workspace", pathParameters);
    }
    /**
     * Instantiates a new {@link WorkspaceRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public WorkspaceRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/workspace", rawUrl);
    }
    /**
     * Read the Workspace the token acts in: its name, postal address, confirmed opt-in, Engagement tracking default, Link identity token settings, time zone, Send cap and sending rules. Readthe postal address before arming marketing email: an empty one refuses it, and only a personcan set it. Read the Send cap to explain a slow send or to plan one: a send larger than whatremains of it in the last 24 hours goes out over more than a day. Read confirmed opt-in to knowwhether a Contact needs a Confirmation before email reaches it. Read the Engagement trackingdefault to know whether a Destination with no consent recorded is tracked. Read the sendingrules to explain a marketing message that waits or is skipped: a Frequency cap limits themarketing messages one Destination receives per period, and a Sending window the hours amarketing text goes out in the recipient&apos;s local time. Read-only: no operation changes the Sendcap, the postal address, confirmed opt-in, the Engagement tracking default or the sendingrules.
     * @return a {@link WorkspaceResource}
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public WorkspaceResource get() {
        return get(null);
    }
    /**
     * Read the Workspace the token acts in: its name, postal address, confirmed opt-in, Engagement tracking default, Link identity token settings, time zone, Send cap and sending rules. Readthe postal address before arming marketing email: an empty one refuses it, and only a personcan set it. Read the Send cap to explain a slow send or to plan one: a send larger than whatremains of it in the last 24 hours goes out over more than a day. Read confirmed opt-in to knowwhether a Contact needs a Confirmation before email reaches it. Read the Engagement trackingdefault to know whether a Destination with no consent recorded is tracked. Read the sendingrules to explain a marketing message that waits or is skipped: a Frequency cap limits themarketing messages one Destination receives per period, and a Sending window the hours amarketing text goes out in the recipient&apos;s local time. Read-only: no operation changes the Sendcap, the postal address, confirmed opt-in, the Engagement tracking default or the sendingrules.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link WorkspaceResource}
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public WorkspaceResource get(@jakarta.annotation.Nullable final java.util.function.Consumer<GetRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = toGetRequestInformation(requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, WorkspaceResource::createFromDiscriminatorValue);
    }
    /**
     * Read the Workspace the token acts in: its name, postal address, confirmed opt-in, Engagement tracking default, Link identity token settings, time zone, Send cap and sending rules. Readthe postal address before arming marketing email: an empty one refuses it, and only a personcan set it. Read the Send cap to explain a slow send or to plan one: a send larger than whatremains of it in the last 24 hours goes out over more than a day. Read confirmed opt-in to knowwhether a Contact needs a Confirmation before email reaches it. Read the Engagement trackingdefault to know whether a Destination with no consent recorded is tracked. Read the sendingrules to explain a marketing message that waits or is skipped: a Frequency cap limits themarketing messages one Destination receives per period, and a Sending window the hours amarketing text goes out in the recipient&apos;s local time. Read-only: no operation changes the Sendcap, the postal address, confirmed opt-in, the Engagement tracking default or the sendingrules.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toGetRequestInformation() {
        return toGetRequestInformation(null);
    }
    /**
     * Read the Workspace the token acts in: its name, postal address, confirmed opt-in, Engagement tracking default, Link identity token settings, time zone, Send cap and sending rules. Readthe postal address before arming marketing email: an empty one refuses it, and only a personcan set it. Read the Send cap to explain a slow send or to plan one: a send larger than whatremains of it in the last 24 hours goes out over more than a day. Read confirmed opt-in to knowwhether a Contact needs a Confirmation before email reaches it. Read the Engagement trackingdefault to know whether a Destination with no consent recorded is tracked. Read the sendingrules to explain a marketing message that waits or is skipped: a Frequency cap limits themarketing messages one Destination receives per period, and a Sending window the hours amarketing text goes out in the recipient&apos;s local time. Read-only: no operation changes the Sendcap, the postal address, confirmed opt-in, the Engagement tracking default or the sendingrules.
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
     * @return a {@link WorkspaceRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public WorkspaceRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new WorkspaceRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class GetRequestConfiguration extends BaseRequestConfiguration {
    }
}
