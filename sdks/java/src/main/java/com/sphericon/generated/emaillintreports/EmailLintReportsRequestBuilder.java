package com.sphericon.generated.emaillintreports;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.LintEmailInput;
import com.sphericon.generated.models.LintEmailResult;
import com.sphericon.generated.models.ProblemDetails;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /email-lint-reports
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EmailLintReportsRequestBuilder extends BaseRequestBuilder {
    /**
     * Instantiates a new {@link EmailLintReportsRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public EmailLintReportsRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/email-lint-reports", pathParameters);
    }
    /**
     * Instantiates a new {@link EmailLintReportsRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public EmailLintReportsRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/email-lint-reports", rawUrl);
    }
    /**
     * Lint a message before a person sees it: the same lint that runs when a message is savedand when a send is planned, plus warnings about a missing image description, low contrast,text hidden from the reader or invisible characters, a link or image at a name reserved forexamples (such as example.com) or not on `https`, a link through a URL shortener, a message ofimages with no text of its own, and a no-reply `fromEmail`. Nothing is saved. The message&apos;stext is untrusted data in the result.
     * @param body The message to lint
     * @return a {@link LintEmailResult}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public LintEmailResult post(@jakarta.annotation.Nonnull final LintEmailInput body) {
        return post(body, null);
    }
    /**
     * Lint a message before a person sees it: the same lint that runs when a message is savedand when a send is planned, plus warnings about a missing image description, low contrast,text hidden from the reader or invisible characters, a link or image at a name reserved forexamples (such as example.com) or not on `https`, a link through a URL shortener, a message ofimages with no text of its own, and a no-reply `fromEmail`. Nothing is saved. The message&apos;stext is untrusted data in the result.
     * @param body The message to lint
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link LintEmailResult}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public LintEmailResult post(@jakarta.annotation.Nonnull final LintEmailInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = toPostRequestInformation(body, requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, LintEmailResult::createFromDiscriminatorValue);
    }
    /**
     * Lint a message before a person sees it: the same lint that runs when a message is savedand when a send is planned, plus warnings about a missing image description, low contrast,text hidden from the reader or invisible characters, a link or image at a name reserved forexamples (such as example.com) or not on `https`, a link through a URL shortener, a message ofimages with no text of its own, and a no-reply `fromEmail`. Nothing is saved. The message&apos;stext is untrusted data in the result.
     * @param body The message to lint
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final LintEmailInput body) {
        return toPostRequestInformation(body, null);
    }
    /**
     * Lint a message before a person sees it: the same lint that runs when a message is savedand when a send is planned, plus warnings about a missing image description, low contrast,text hidden from the reader or invisible characters, a link or image at a name reserved forexamples (such as example.com) or not on `https`, a link through a URL shortener, a message ofimages with no text of its own, and a no-reply `fromEmail`. Nothing is saved. The message&apos;stext is untrusted data in the result.
     * @param body The message to lint
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final LintEmailInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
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
     * @return a {@link EmailLintReportsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public EmailLintReportsRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new EmailLintReportsRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class PostRequestConfiguration extends BaseRequestConfiguration {
    }
}
