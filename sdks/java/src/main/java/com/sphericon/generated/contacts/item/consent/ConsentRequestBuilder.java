package com.sphericon.generated.contacts.item.consent;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.ContactConsent;
import com.sphericon.generated.models.ProblemDetails;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /contacts/{contactId}/consent
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ConsentRequestBuilder extends BaseRequestBuilder {
    /**
     * Instantiates a new {@link ConsentRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public ConsentRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/contacts/{contactId}/consent", pathParameters);
    }
    /**
     * Instantiates a new {@link ConsentRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public ConsentRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/contacts/{contactId}/consent", rawUrl);
    }
    /**
     * Read a contact&apos;s consent on every Channel it has a Destination on: its email address, itsphone, and on Telegram the chat that fares best. Per Channel: the Channel state as a Broadcastmeets it, the Confirmation (when and how the Destination consented, with the wording, sourceand brand an import or the API brought), the Suppression that stands, every opt-out thatstands (the Sending source, when, how the person stopped, and the Broadcast or Automation ofthe message whose link or button they used), and the Engagement tracking consent of eachDestination. An opt-out of one Automation is listed though the state reads `may_receive`. EachChannel also gives the Consent history of every Destination whose consent facts are kept, theones the contact no longer holds (an email address an update replaced) included, in time order;a Channel the contact has no Destination on now but had one reads `none` with its history alone.Read this before recording an opt-out, so as not to record one that already stands.
     * @return a {@link ContactConsent}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public ContactConsent get() {
        return get(null);
    }
    /**
     * Read a contact&apos;s consent on every Channel it has a Destination on: its email address, itsphone, and on Telegram the chat that fares best. Per Channel: the Channel state as a Broadcastmeets it, the Confirmation (when and how the Destination consented, with the wording, sourceand brand an import or the API brought), the Suppression that stands, every opt-out thatstands (the Sending source, when, how the person stopped, and the Broadcast or Automation ofthe message whose link or button they used), and the Engagement tracking consent of eachDestination. An opt-out of one Automation is listed though the state reads `may_receive`. EachChannel also gives the Consent history of every Destination whose consent facts are kept, theones the contact no longer holds (an email address an update replaced) included, in time order;a Channel the contact has no Destination on now but had one reads `none` with its history alone.Read this before recording an opt-out, so as not to record one that already stands.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link ContactConsent}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public ContactConsent get(@jakarta.annotation.Nullable final java.util.function.Consumer<GetRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = toGetRequestInformation(requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, ContactConsent::createFromDiscriminatorValue);
    }
    /**
     * Read a contact&apos;s consent on every Channel it has a Destination on: its email address, itsphone, and on Telegram the chat that fares best. Per Channel: the Channel state as a Broadcastmeets it, the Confirmation (when and how the Destination consented, with the wording, sourceand brand an import or the API brought), the Suppression that stands, every opt-out thatstands (the Sending source, when, how the person stopped, and the Broadcast or Automation ofthe message whose link or button they used), and the Engagement tracking consent of eachDestination. An opt-out of one Automation is listed though the state reads `may_receive`. EachChannel also gives the Consent history of every Destination whose consent facts are kept, theones the contact no longer holds (an email address an update replaced) included, in time order;a Channel the contact has no Destination on now but had one reads `none` with its history alone.Read this before recording an opt-out, so as not to record one that already stands.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toGetRequestInformation() {
        return toGetRequestInformation(null);
    }
    /**
     * Read a contact&apos;s consent on every Channel it has a Destination on: its email address, itsphone, and on Telegram the chat that fares best. Per Channel: the Channel state as a Broadcastmeets it, the Confirmation (when and how the Destination consented, with the wording, sourceand brand an import or the API brought), the Suppression that stands, every opt-out thatstands (the Sending source, when, how the person stopped, and the Broadcast or Automation ofthe message whose link or button they used), and the Engagement tracking consent of eachDestination. An opt-out of one Automation is listed though the state reads `may_receive`. EachChannel also gives the Consent history of every Destination whose consent facts are kept, theones the contact no longer holds (an email address an update replaced) included, in time order;a Channel the contact has no Destination on now but had one reads `none` with its history alone.Read this before recording an opt-out, so as not to record one that already stands.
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
     * @return a {@link ConsentRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public ConsentRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new ConsentRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class GetRequestConfiguration extends BaseRequestConfiguration {
    }
}
