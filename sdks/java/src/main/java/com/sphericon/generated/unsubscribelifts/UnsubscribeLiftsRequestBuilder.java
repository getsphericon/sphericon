package com.sphericon.generated.unsubscribelifts;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.CreateUnsubscribeInput;
import com.sphericon.generated.models.LiftUnsubscribeResult;
import com.sphericon.generated.models.ProblemDetails;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /unsubscribe-lifts
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class UnsubscribeLiftsRequestBuilder extends BaseRequestBuilder {
    /**
     * Instantiates a new {@link UnsubscribeLiftsRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public UnsubscribeLiftsRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/unsubscribe-lifts", pathParameters);
    }
    /**
     * Instantiates a new {@link UnsubscribeLiftsRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public UnsubscribeLiftsRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/unsubscribe-lifts", rawUrl);
    }
    /**
     * Lift the email opt-out you recorded (ADR 0270), for the box a person ticks again in your ownaccount page. The body names the Channel (`email` only), the address and the Sending source(`broadcasts` if omitted). The lift only applies to that source. For example, lifting`broadcasts` leaves an `everything` opt-out standing. It lifts an opt-out whose `via` is `api` only: one with another `via` is a 409`unsubscribe_not_liftable` whose `via` says how the person stopped. None standing is a successthat lifted nothing (`lifted` false), so a retry is safe. It lifts no Suppression and records noConfirmation: a Workspace that requires confirmed opt-in still needs one for an address that lefteverything. It publishes `email.resubscribed` with the `via` `api`, enrolls nobody and leaves aBroadcast&apos;s unsubscribe count as it was. The lift takes the place of the opt-out in the order ofconsent observations (ADR 0154) at the time of the call. It is not an MCP tool.
     * @param body Request body for recording an unsubscribe
     * @return a {@link LiftUnsubscribeResult}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public LiftUnsubscribeResult post(@jakarta.annotation.Nonnull final CreateUnsubscribeInput body) {
        return post(body, null);
    }
    /**
     * Lift the email opt-out you recorded (ADR 0270), for the box a person ticks again in your ownaccount page. The body names the Channel (`email` only), the address and the Sending source(`broadcasts` if omitted). The lift only applies to that source. For example, lifting`broadcasts` leaves an `everything` opt-out standing. It lifts an opt-out whose `via` is `api` only: one with another `via` is a 409`unsubscribe_not_liftable` whose `via` says how the person stopped. None standing is a successthat lifted nothing (`lifted` false), so a retry is safe. It lifts no Suppression and records noConfirmation: a Workspace that requires confirmed opt-in still needs one for an address that lefteverything. It publishes `email.resubscribed` with the `via` `api`, enrolls nobody and leaves aBroadcast&apos;s unsubscribe count as it was. The lift takes the place of the opt-out in the order ofconsent observations (ADR 0154) at the time of the call. It is not an MCP tool.
     * @param body Request body for recording an unsubscribe
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link LiftUnsubscribeResult}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public LiftUnsubscribeResult post(@jakarta.annotation.Nonnull final CreateUnsubscribeInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = toPostRequestInformation(body, requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, LiftUnsubscribeResult::createFromDiscriminatorValue);
    }
    /**
     * Lift the email opt-out you recorded (ADR 0270), for the box a person ticks again in your ownaccount page. The body names the Channel (`email` only), the address and the Sending source(`broadcasts` if omitted). The lift only applies to that source. For example, lifting`broadcasts` leaves an `everything` opt-out standing. It lifts an opt-out whose `via` is `api` only: one with another `via` is a 409`unsubscribe_not_liftable` whose `via` says how the person stopped. None standing is a successthat lifted nothing (`lifted` false), so a retry is safe. It lifts no Suppression and records noConfirmation: a Workspace that requires confirmed opt-in still needs one for an address that lefteverything. It publishes `email.resubscribed` with the `via` `api`, enrolls nobody and leaves aBroadcast&apos;s unsubscribe count as it was. The lift takes the place of the opt-out in the order ofconsent observations (ADR 0154) at the time of the call. It is not an MCP tool.
     * @param body Request body for recording an unsubscribe
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final CreateUnsubscribeInput body) {
        return toPostRequestInformation(body, null);
    }
    /**
     * Lift the email opt-out you recorded (ADR 0270), for the box a person ticks again in your ownaccount page. The body names the Channel (`email` only), the address and the Sending source(`broadcasts` if omitted). The lift only applies to that source. For example, lifting`broadcasts` leaves an `everything` opt-out standing. It lifts an opt-out whose `via` is `api` only: one with another `via` is a 409`unsubscribe_not_liftable` whose `via` says how the person stopped. None standing is a successthat lifted nothing (`lifted` false), so a retry is safe. It lifts no Suppression and records noConfirmation: a Workspace that requires confirmed opt-in still needs one for an address that lefteverything. It publishes `email.resubscribed` with the `via` `api`, enrolls nobody and leaves aBroadcast&apos;s unsubscribe count as it was. The lift takes the place of the opt-out in the order ofconsent observations (ADR 0154) at the time of the call. It is not an MCP tool.
     * @param body Request body for recording an unsubscribe
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final CreateUnsubscribeInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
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
     * @return a {@link UnsubscribeLiftsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public UnsubscribeLiftsRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new UnsubscribeLiftsRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class PostRequestConfiguration extends BaseRequestConfiguration {
    }
}
