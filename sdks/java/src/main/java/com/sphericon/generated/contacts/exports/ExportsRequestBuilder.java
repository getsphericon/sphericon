package com.sphericon.generated.contacts.exports;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.ContactExportDocument;
import com.sphericon.generated.models.ContactExportInput;
import com.sphericon.generated.models.ProblemDetails;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /contacts/exports
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ExportsRequestBuilder extends BaseRequestBuilder {
    /**
     * Instantiates a new {@link ExportsRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public ExportsRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/contacts/exports", pathParameters);
    }
    /**
     * Instantiates a new {@link ExportsRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public ExportsRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/contacts/exports", rawUrl);
    }
    /**
     * Export everything held about one contact as a streamed JSON download: thecontact, its custom fields, tags, visitors, all events, its opt-outs(unsubscribes, suppressions, confirmations) and delivery metadata. Renderedmessage bodies are not included. The body names the contact by exactly one of`id` or `email`: no address is ever put in a URL (ADR 0222).
     * @param body The Contact a Data export names: exactly one of `id` or `email`.
     * @return a {@link ContactExportDocument}
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public ContactExportDocument post(@jakarta.annotation.Nonnull final ContactExportInput body) {
        return post(body, null);
    }
    /**
     * Export everything held about one contact as a streamed JSON download: thecontact, its custom fields, tags, visitors, all events, its opt-outs(unsubscribes, suppressions, confirmations) and delivery metadata. Renderedmessage bodies are not included. The body names the contact by exactly one of`id` or `email`: no address is ever put in a URL (ADR 0222).
     * @param body The Contact a Data export names: exactly one of `id` or `email`.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link ContactExportDocument}
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public ContactExportDocument post(@jakarta.annotation.Nonnull final ContactExportInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = toPostRequestInformation(body, requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, ContactExportDocument::createFromDiscriminatorValue);
    }
    /**
     * Export everything held about one contact as a streamed JSON download: thecontact, its custom fields, tags, visitors, all events, its opt-outs(unsubscribes, suppressions, confirmations) and delivery metadata. Renderedmessage bodies are not included. The body names the contact by exactly one of`id` or `email`: no address is ever put in a URL (ADR 0222).
     * @param body The Contact a Data export names: exactly one of `id` or `email`.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final ContactExportInput body) {
        return toPostRequestInformation(body, null);
    }
    /**
     * Export everything held about one contact as a streamed JSON download: thecontact, its custom fields, tags, visitors, all events, its opt-outs(unsubscribes, suppressions, confirmations) and delivery metadata. Renderedmessage bodies are not included. The body names the contact by exactly one of`id` or `email`: no address is ever put in a URL (ADR 0222).
     * @param body The Contact a Data export names: exactly one of `id` or `email`.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final ContactExportInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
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
     * @return a {@link ExportsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public ExportsRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new ExportsRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class PostRequestConfiguration extends BaseRequestConfiguration {
    }
}
