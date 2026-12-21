package com.sphericon.generated.privacydataexports;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.ContactExportDocument;
import com.sphericon.generated.models.PrivacyRequestInput;
import com.sphericon.generated.models.ProblemDetails;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /privacy-data-exports
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class PrivacyDataExportsRequestBuilder extends BaseRequestBuilder {
    /**
     * Instantiates a new {@link PrivacyDataExportsRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public PrivacyDataExportsRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/privacy-data-exports", pathParameters);
    }
    /**
     * Instantiates a new {@link PrivacyDataExportsRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public PrivacyDataExportsRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/privacy-data-exports", rawUrl);
    }
    /**
     * Export everything held about the contact that holds one email address (a Privacy request), as`POST /contacts/{contactId}/data-exports` does. The address travels in the body, so that nopersonal data is in a URL (ADR 0222). It answers 404 when no contact holds the address.
     * @param body The email address a Privacy request names. It travels in the body: no address is ever put in a URL (ADR 0222, ADR 0330).
     * @return a {@link ContactExportDocument}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public ContactExportDocument post(@jakarta.annotation.Nonnull final PrivacyRequestInput body) {
        return post(body, null);
    }
    /**
     * Export everything held about the contact that holds one email address (a Privacy request), as`POST /contacts/{contactId}/data-exports` does. The address travels in the body, so that nopersonal data is in a URL (ADR 0222). It answers 404 when no contact holds the address.
     * @param body The email address a Privacy request names. It travels in the body: no address is ever put in a URL (ADR 0222, ADR 0330).
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link ContactExportDocument}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public ContactExportDocument post(@jakarta.annotation.Nonnull final PrivacyRequestInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = toPostRequestInformation(body, requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, ContactExportDocument::createFromDiscriminatorValue);
    }
    /**
     * Export everything held about the contact that holds one email address (a Privacy request), as`POST /contacts/{contactId}/data-exports` does. The address travels in the body, so that nopersonal data is in a URL (ADR 0222). It answers 404 when no contact holds the address.
     * @param body The email address a Privacy request names. It travels in the body: no address is ever put in a URL (ADR 0222, ADR 0330).
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final PrivacyRequestInput body) {
        return toPostRequestInformation(body, null);
    }
    /**
     * Export everything held about the contact that holds one email address (a Privacy request), as`POST /contacts/{contactId}/data-exports` does. The address travels in the body, so that nopersonal data is in a URL (ADR 0222). It answers 404 when no contact holds the address.
     * @param body The email address a Privacy request names. It travels in the body: no address is ever put in a URL (ADR 0222, ADR 0330).
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final PrivacyRequestInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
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
     * @return a {@link PrivacyDataExportsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public PrivacyDataExportsRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new PrivacyDataExportsRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class PostRequestConfiguration extends BaseRequestConfiguration {
    }
}
